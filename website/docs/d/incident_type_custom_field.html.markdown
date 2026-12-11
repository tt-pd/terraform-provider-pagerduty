---
layout: "pagerduty"
page_title: "PagerDuty: pagerduty_incident_type_custom_field"
sidebar_current: "docs-pagerduty-datasource-incident-type-custom-field"
description: |-
  Get information about a custom field for an incident type in PagerDuty.
---

# pagerduty\_incident\_type\_custom\_field

Use this data source to get information about a specific [incident type custom field][1].

## Example Usage

```hcl
data "pagerduty_incident_type" "example" {
  display_name = "Base Incident"
}

data "pagerduty_incident_type_custom_field" "example" {
  incident_type = data.pagerduty_incident_type.example.id
  display_name  = "Environment"
}
```

## Argument Reference

The following arguments are supported:

* `incident_type` - (Required) The ID of the incident type that owns the custom field.
* `display_name` - (Required) The display name to use to find the custom field in the PagerDuty API.

## Attributes Reference

* `id` - The ID of the custom field.
* `name` - The name of the custom field.
* `type` - The type of object.
* `data_type` - The data type of the custom field.
* `field_type` - The field type of the custom field.
* `description` - The description of the custom field.
* `default_value` - The default value as a JSON-encoded string.
* `enabled` - Whether the custom field is enabled.
* `self` - The API URL of the custom field.
* `summary` - A short description of the custom field.
* `field_options` - The options for a fixed-value custom field. Each object contains `id`, `type`, and `data`.

[1]: https://developer.pagerduty.com/api-reference/423b6701f3f1b-create-a-custom-field-for-an-incident-type
