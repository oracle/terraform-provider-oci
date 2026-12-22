---
subcategory: "Network Firewall"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_network_firewall_network_firewall_policy_url_lists"
sidebar_current: "docs-oci-datasource-network_firewall-network_firewall_policy_url_lists"
description: |-
  Provides the list of Network Firewall Policy Url Lists in Oracle Cloud Infrastructure Network Firewall service
---

# Data Source: oci_network_firewall_network_firewall_policy_url_lists
This data source provides the list of Network Firewall Policy Url Lists in Oracle Cloud Infrastructure Network Firewall service.

Returns a list of URL lists for the Network Firewall Policy.
Omitting urlListType is identical to CUSTOM: existing response fields, custom-list counts, filtering and pagination behavior are unchanged.
Set urlListType to PREDEFINED to return active predefined URL categories instead of customer-managed lists.
Predefined entries are read-only catalog entries, not policy-owned URL lists, and do not consume URL list quotas.
For PREDEFINED, displayName matches a category name exactly (2 to 128 characters), and sortBy supports only displayName.
Category names are dynamic and are not represented by a fixed public API enum.
PREDEFINED page tokens must be used with the same list type, filters and sort order that produced them.
This discovery mode does not change rule or profile references: predefined category names continue to use PRE_DEFINED_CATEGORY in profile actions.
Create, get-by-name, update, delete and bulk URL List operations continue to operate on custom URL lists only.


## Example Usage

```hcl
data "oci_network_firewall_network_firewall_policy_url_lists" "test_network_firewall_policy_url_lists" {
	#Required
	network_firewall_policy_id = oci_network_firewall_network_firewall_policy.test_network_firewall_policy.id

	#Optional
	display_name = var.network_firewall_policy_url_list_display_name
	url_list_type = var.network_firewall_policy_url_list_url_list_type
}
```

## Argument Reference

The following arguments are supported:

* `display_name` - (Optional) A filter to return only resources that match the entire display name given.
* `network_firewall_policy_id` - (Required) Unique Network Firewall Policy identifier
* `url_list_type` - (Optional) The type of entries to return. CUSTOM returns customer-managed URL lists in the policy. PREDEFINED returns the currently active, read-only predefined URL category catalog in the context of the policy. Omitting this parameter retains the existing custom URL list behavior.


## Attributes Reference

The following attributes are exported:

* `url_list_summary_collection` - The list of url_list_summary_collection.

### NetworkFirewallPolicyUrlList Reference

The following attributes are exported:

* `description` - The description of the Url list. This field can be used to add additional info.
* `name` - Unique name identifier for the URL list.
* `parent_resource_id` - OCID of the Network Firewall Policy this URL List belongs to.
* `total_urls` - Total count of URLs in the URL List
* `type` - Type of URL list. Individual URL list operations return CUSTOM; PREDEFINED entries are available only through ListUrlLists.
* `urls` - List of urls.
	* `pattern` - A string consisting of a concatenation of optional host component and optional path component. The host component may start with `*.` to match the case-insensitive domain and all its subdomains. The path component must start with a `/`, and may end with `*` to match all paths of which it is a case-sensitive prefix. A missing host component matches all request domains, and a missing path component matches all request paths. An empty value matches all requests. 
	* `type` - The type of pattern.
		* SIMPLE - A simple pattern with optional subdomain and/or path suffix wildcards. 

