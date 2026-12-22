---
subcategory: "Network Firewall"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_network_firewall_network_firewall_policy_profile_url_filterings"
sidebar_current: "docs-oci-datasource-network_firewall-network_firewall_policy_profile_url_filterings"
description: |-
  Provides the list of Network Firewall Policy Url Filtering Profiles in Oracle Cloud Infrastructure Network Firewall service
---

# Data Source: oci_network_firewall_network_firewall_policy_profile_url_filterings
This data source provides the list of Network Firewall Policy Url Filtering Profiles in Oracle Cloud Infrastructure Network Firewall service.

Returns a list of URL filtering profile summaries for the Network Firewall Policy.

## Example Usage

```hcl
data "oci_network_firewall_network_firewall_policy_profile_url_filterings" "test_network_firewall_policy_profile_url_filterings" {
	#Required
	network_firewall_policy_id = oci_network_firewall_network_firewall_policy.test_network_firewall_policy.id

	#Optional
	display_name = var.network_firewall_policy_profile_url_filtering_display_name
}
```

## Argument Reference

The following arguments are supported:

* `display_name` - (Optional) A filter to return only resources that match the entire display name given.
* `network_firewall_policy_id` - (Required) Unique Network Firewall Policy identifier


## Attributes Reference

The following attributes are exported:

* `url_filtering_profile_summary_collection` - The list of url_filtering_profile_summary_collection.

### UrlFilteringProfileSummary Reference

The following attributes are exported:

* `description` - The description of the URL filtering profile. This field can be used to add additional information.
* `name` - Unique name identifier for the URL filtering profile within the Network Firewall Policy.
* `parent_resource_id` - OCID of the Network Firewall Policy this URL filtering profile belongs to.
