package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/mixpanel/terraform-provider-mixpanel/internal/client"
)

var (
	_ datasource.DataSource              = (*WorkspaceByNameDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*WorkspaceByNameDataSource)(nil)
)

// WorkspaceByNameDataSource resolves a Mixpanel workspace by exact name.
// The built-in All Project Data view is identified only by is_global=true.
type WorkspaceByNameDataSource struct {
	client *client.Client
}

type workspaceByNameModel struct {
	ProjectID   types.Int64  `tfsdk:"project_id"`
	Name        types.String `tfsdk:"name"`
	WorkspaceID types.Int64  `tfsdk:"workspace_id"`
}

func NewWorkspaceByNameDataSource() datasource.DataSource {
	return &WorkspaceByNameDataSource{}
}

func (d *WorkspaceByNameDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_workspace_by_name"
}

func (d *WorkspaceByNameDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dschema.Schema{
		MarkdownDescription: "Looks up a workspace by exact, case-sensitive name within a project. `All Project Data` resolves only to the workspace marked `is_global`; other names resolve only to an exact non-global workspace. Missing, ambiguous, or malformed inventories are errors.",
		Attributes: map[string]dschema.Attribute{
			"project_id":   dschema.Int64Attribute{Required: true, MarkdownDescription: "Numeric Mixpanel project ID."},
			"name":         dschema.StringAttribute{Required: true, MarkdownDescription: "Exact, case-sensitive workspace name. Use `All Project Data` for the built-in global view."},
			"workspace_id": dschema.Int64Attribute{Computed: true, MarkdownDescription: "Numeric ID of the uniquely matching workspace."},
		},
	}
}

func (d *WorkspaceByNameDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", fmt.Sprintf("Expected *client.Client, got %T.", req.ProviderData))
		return
	}
	d.client = c
}

func (d *WorkspaceByNameDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var cfg workspaceByNameModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if cfg.ProjectID.ValueInt64() <= 0 {
		resp.Diagnostics.AddError("Invalid project_id", "project_id must be a positive integer")
		return
	}
	name := cfg.Name.ValueString()
	if strings.TrimSpace(name) == "" {
		resp.Diagnostics.AddError("Invalid workspace name", "name must not be empty")
		return
	}
	projectID := strconv.FormatInt(cfg.ProjectID.ValueInt64(), 10)
	path := fmt.Sprintf("/api/app/projects/%s/workspaces", d.client.ProjectID(projectID))
	body, err := d.client.Do(ctx, "GET", path, nil)
	if err != nil {
		resp.Diagnostics.AddError("Listing project workspaces", "request to Mixpanel failed")
		return
	}
	workspaceID, err := resolveWorkspaceByName(body, name)
	if err != nil {
		resp.Diagnostics.AddError("Resolving project workspace", err.Error())
		return
	}
	state := workspaceByNameModel{ProjectID: cfg.ProjectID, Name: cfg.Name, WorkspaceID: types.Int64Value(workspaceID)}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// resolveWorkspaceByName validates the complete inventory before selecting a
// workspace. In particular, it never guesses from default/first entries.
func resolveWorkspaceByName(body []byte, requestedName string) (int64, error) {
	inner, err := client.UnwrapEnvelope(body)
	if err != nil {
		return 0, fmt.Errorf("Mixpanel returned an invalid workspace inventory envelope")
	}
	var outer map[string]json.RawMessage
	if trimmed := strings.TrimSpace(string(body)); strings.HasPrefix(trimmed, "{") && json.Unmarshal(body, &outer) == nil {
		for _, key := range []string{"next", "next_page", "nextPage", "next_cursor", "nextCursor", "has_more", "hasMore", "cursor", "page", "page_size", "pageSize", "limit", "offset", "total", "total_count", "totalCount", "pagination"} {
			if _, exists := outer[key]; exists {
				return 0, fmt.Errorf("workspace inventory includes pagination metadata (%s); refusing an incomplete lookup", key)
			}
		}
	}
	dec := json.NewDecoder(strings.NewReader(string(inner)))
	dec.UseNumber()
	var rows []map[string]any
	if err := dec.Decode(&rows); err != nil || rows == nil {
		return 0, fmt.Errorf("workspace inventory must be a complete JSON array")
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return 0, fmt.Errorf("workspace inventory contains trailing data")
	}
	seenIDs := make(map[int64]struct{}, len(rows))
	matches := make([]int64, 0, 1)
	var globalCount int
	for i, row := range rows {
		if row == nil {
			return 0, fmt.Errorf("workspace inventory item %d is not an object", i)
		}
		name, nameOK := row["name"].(string)
		number, idOK := row["id"].(json.Number)
		isGlobal, globalOK := row["is_global"].(bool)
		if !nameOK || name == "" || !idOK || !globalOK {
			return 0, fmt.Errorf("workspace inventory item %d is missing a valid name, numeric id, or is_global flag", i)
		}
		id, err := strconv.ParseInt(number.String(), 10, 64)
		if err != nil || id <= 0 {
			return 0, fmt.Errorf("workspace inventory item %d has an invalid numeric id", i)
		}
		if _, exists := seenIDs[id]; exists {
			return 0, fmt.Errorf("workspace inventory contains duplicate id %d", id)
		}
		seenIDs[id] = struct{}{}
		if isGlobal {
			globalCount++
		}
		if name == requestedName && isGlobal == (requestedName == "All Project Data") {
			matches = append(matches, id)
		}
	}
	if globalCount > 1 {
		return 0, fmt.Errorf("workspace inventory contains multiple global views; refusing an ambiguous lookup")
	}
	if len(matches) == 0 {
		return 0, fmt.Errorf("no workspace exactly matching %q was found", requestedName)
	}
	if len(matches) != 1 {
		return 0, fmt.Errorf("found %d workspaces matching %q; refusing an ambiguous lookup", len(matches), requestedName)
	}
	return matches[0], nil
}
