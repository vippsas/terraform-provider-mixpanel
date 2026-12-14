package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestProjectIDByExactName(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		wantID  int64
		wantErr string
	}{
		{
			name:   "VippsMobilepay - Prod",
			body:   `{"status":"ok","results":[{"id":4042347,"name":"VippsMobilepay - Prod"},{"id":123,"name":"other"}]}`,
			wantID: 4042347,
		},
		{
			name:    "new project",
			body:    `{"status":"ok","results":[{"id":1,"name":"existing"}]}`,
			wantErr: `no existing project has the exact name "new project"`,
		},
		{
			name:    "duplicate",
			body:    `{"status":"ok","results":[{"id":1,"name":"duplicate"},{"id":2,"name":"duplicate"}]}`,
			wantErr: `multiple projects have the exact name "duplicate"`,
		},
		{
			name:    "bad ID",
			body:    `{"status":"ok","results":[{"id":1.5,"name":"bad ID"}]}`,
			wantErr: `project "bad ID" has an invalid ID: ID "1.5" is not a 64-bit integer`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := projectIDByExactName([]byte(tt.body), tt.name)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("projectIDByExactName() error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("projectIDByExactName() error = %v", err)
			}
			if got != tt.wantID {
				t.Fatalf("projectIDByExactName() = %d, want %d", got, tt.wantID)
			}
		})
	}
}

func TestProjectDataSource_ReadOnlyLookup(t *testing.T) {
	m, srv := newProjectMockServer(t)
	m.store["4042347"] = map[string]any{"id": float64(4042347), "name": "VippsMobilepay - Prod"}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6,
		Steps: []resource.TestStep{
			{
				Config: providerConfig(srv.URL, `
data "mixpanel_project" "prod" {
  organization_id = "1234567"
  name            = "VippsMobilepay - Prod"
}`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.mixpanel_project.prod", "id", "4042347"),
					resource.TestCheckResourceAttr("data.mixpanel_project.prod", "name", "VippsMobilepay - Prod"),
				),
			},
		},
	})

	if writes := m.requests(""); len(writes) != 0 {
		t.Fatalf("project data source issued body-bearing requests: %#v", writes)
	}
}
