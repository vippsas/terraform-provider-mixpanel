package provider

import (
	"strings"
	"testing"
)

func TestResolveWorkspaceByName(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		lookup  string
		want    int64
		wantErr string
	}{
		{
			name:   "All Project Data requires the global flag",
			body:   `{"status":"ok","results":[{"id":1,"name":"All Project Data","is_global":false},{"id":2,"name":"Subset","is_global":false},{"id":3,"name":"All Project Data","is_global":true}]}`,
			lookup: "All Project Data",
			want:   3,
		},
		{
			name:   "custom view matches exact name and excludes global",
			body:   `{"status":"ok","results":[{"id":1,"name":"View","is_global":true},{"id":2,"name":"My View","is_global":false},{"id":3,"name":"my view","is_global":false}]}`,
			lookup: "My View",
			want:   2,
		},
		{
			name:    "missing global does not fall back by name",
			body:    `{"status":"ok","results":[{"id":1,"name":"All Project Data","is_global":false}]}`,
			lookup:  "All Project Data",
			wantErr: "no workspace exactly matching",
		},
		{
			name:    "missing custom view fails",
			body:    `{"status":"ok","results":[{"id":1,"name":"Other","is_global":false}]}`,
			lookup:  "Missing",
			wantErr: "no workspace exactly matching",
		},
		{
			name:    "duplicate exact custom name fails",
			body:    `{"status":"ok","results":[{"id":1,"name":"View","is_global":false},{"id":2,"name":"View","is_global":false}]}`,
			lookup:  "View",
			wantErr: "ambiguous lookup",
		},
		{
			name:    "duplicate global fails",
			body:    `{"status":"ok","results":[{"id":1,"name":"All Project Data","is_global":true},{"id":2,"name":"Also global","is_global":true}]}`,
			lookup:  "All Project Data",
			wantErr: "ambiguous lookup",
		},
		{
			name:    "malformed unrelated inventory item fails closed",
			body:    `{"status":"ok","results":[{"id":1,"name":"View","is_global":false},{"name":"unrelated"}]}`,
			lookup:  "View",
			wantErr: "missing a valid name, numeric id, or is_global",
		},
		{
			name:    "pagination metadata fails closed",
			body:    `{"status":"ok","results":[{"id":1,"name":"View","is_global":false}],"has_more":false}`,
			lookup:  "View",
			wantErr: "pagination metadata",
		},
		{
			name:    "invalid envelope fails closed",
			body:    `{"status":"error","error":"private detail"}`,
			lookup:  "View",
			wantErr: "invalid workspace inventory envelope",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolveWorkspaceByName([]byte(tt.body), tt.lookup)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("resolveWorkspaceByName() error = %v, want containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("resolveWorkspaceByName() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("workspace id = %d, want %d", got, tt.want)
			}
		})
	}
}
