---
page_title: "mixpanel_workspace_by_name Data Source - mixpanel"
subcategory: "Administration & Access"
description: |-
  Resolves a workspace by exact name within a project.
---

# mixpanel_workspace_by_name (Data Source)

Looks up a workspace by exact, case-sensitive name. The lookup fails if the workspace is missing, if more than one workspace matches, or if the API returns an incomplete inventory. `All Project Data` is resolved only when the API marks the matching view with `is_global = true`; it never falls back to a same-named ordinary view or to a default workspace.

## Example Usage

```terraform
data "mixpanel_workspace_by_name" "all_project_data" {
  project_id = 1234567
  name       = "All Project Data"
}

output "all_project_data_workspace_id" {
  value = data.mixpanel_workspace_by_name.all_project_data.workspace_id
}
```

## Schema

### Required

- `project_id` (Number) Numeric Mixpanel project ID.
- `name` (String) Exact, case-sensitive workspace name.

### Read-Only

- `workspace_id` (Number) Numeric ID of the uniquely matching workspace.
