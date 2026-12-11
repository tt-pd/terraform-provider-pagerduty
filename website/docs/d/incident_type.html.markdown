---
layout: "pagerduty"
page_title: "PagerDuty: pagerduty_incident_type"
sidebar_current: "docs-pagerduty-datasource-incident-type"
description: |-
  Get information about an incident type in PagerDuty.
---

# pagerduty\_incident\_type

Use this data source to get information about a specific [incident type][1].

## Example Usage

```hcl
data "pagerduty_incident_type" "base" {
  display_name = "Base Incident"
}
```

## Argument Reference

The following arguments are supported:

* `display_name` - (Required) The display name to use to find an incident type in the PagerDuty API.

## Attributes Reference

* `id` - The ID of the incident type.
* `name` - The name of the incident type.
* `type` - The type of object.
* `description` - The description of the incident type.
* `parent_type` - The ID of the parent incident type, if any.
* `enabled` - Whether the incident type is enabled.

[1]: https://developer.pagerduty.com/api-reference/1981087c1914c-create-an-incident-type
