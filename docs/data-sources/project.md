---
page_title: "mixpanel_project Data Source - mixpanel"
subcategory: "Administration & Access"
description: |-
  Looks up an existing Mixpanel project by its exact name.
---

# mixpanel_project (Data Source)

Looks up an existing Mixpanel project by its exact name. The data source performs a read-only organization project-list request and never creates or modifies a project. A missing or ambiguous exact name is an error.

## Example Usage

```terraform
data "mixpanel_project" "vipps_prod" {
  organization_id = "1234567"
  name            = "VippsMobilepay - Prod"
}

output "vipps_prod_project_id" {
  value = data.mixpanel_project.vipps_prod.id
}
```

## Argument Reference

- `name` (Required) Exact display name of the existing project.
- `organization_id` (Optional) Organization ID. Defaults to the provider configuration.

## Attribute Reference

- `id` The numeric ID of the existing project.

## Import

Data sources are read from the remote API and do not support import.
