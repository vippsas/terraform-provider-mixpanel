package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/mixpanel/terraform-provider-mixpanel/internal/client"
)

var (
	_ datasource.DataSource              = (*ProjectDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*ProjectDataSource)(nil)
)

// ProjectDataSourceModel describes an existing Mixpanel project lookup.
type ProjectDataSourceModel struct {
	ID             types.Int64  `tfsdk:"id"`
	Name           types.String `tfsdk:"name"`
	OrganizationID types.String `tfsdk:"organization_id"`
}

// NewProjectDataSource constructs the mixpanel_project data source.
func NewProjectDataSource() datasource.DataSource {
	return &ProjectDataSource{}
}

type ProjectDataSource struct {
	client *client.Client
}

func (d *ProjectDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_project"
}

func (d *ProjectDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dschema.Schema{
		MarkdownDescription: "Looks up an existing Mixpanel project by its exact name. This data source never creates a project.",
		Attributes: map[string]dschema.Attribute{
			"id": dschema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "The numeric ID of the existing project.",
			},
			"name": dschema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Exact display name of the existing project.",
			},
			"organization_id": dschema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Organization ID. Defaults to the provider configuration.",
			},
		},
	}
}

func (d *ProjectDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T.", req.ProviderData),
		)
		return
	}

	d.client = c
}

func (d *ProjectDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data ProjectDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	organizationID := d.client.OrganizationID(data.OrganizationID.ValueString())
	path := strings.NewReplacer("{organization_id}", organizationID).Replace("/organizations/{organization_id}/projects/")
	respBody, err := d.client.Do(ctx, "GET", path, nil)
	if err != nil {
		resp.Diagnostics.AddError("Listing Mixpanel projects", err.Error())
		return
	}

	id, err := projectIDByExactName(respBody, data.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Looking up Mixpanel project", err.Error())
		return
	}

	data.ID = types.Int64Value(id)
	data.Name = types.StringValue(data.Name.ValueString())
	data.OrganizationID = types.StringValue(organizationID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func projectIDByExactName(respBody []byte, name string) (int64, error) {
	body, err := client.UnwrapEnvelope(respBody)
	if err != nil {
		return 0, err
	}

	var projects []map[string]any
	decoder := json.NewDecoder(strings.NewReader(string(body)))
	decoder.UseNumber()
	if err := decoder.Decode(&projects); err != nil {
		return 0, fmt.Errorf("expected a project list, got: %s", bodySnippet(body))
	}

	var foundID int64
	found := false
	for _, project := range projects {
		projectName, ok := project["name"].(string)
		if !ok || projectName != name {
			continue
		}
		if found {
			return 0, fmt.Errorf("multiple projects have the exact name %q", name)
		}

		id, err := parseProjectID(project["id"])
		if err != nil {
			return 0, fmt.Errorf("project %q has an invalid ID: %w", name, err)
		}
		foundID = id
		found = true
	}
	if !found {
		return 0, fmt.Errorf("no existing project has the exact name %q", name)
	}
	return foundID, nil
}

func parseProjectID(value any) (int64, error) {
	var raw string
	switch id := value.(type) {
	case json.Number:
		raw = string(id)
	case string:
		raw = id
	default:
		return 0, fmt.Errorf("unexpected ID type %T", value)
	}
	parsed, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("ID %q is not a 64-bit integer", raw)
	}
	return parsed, nil
}
