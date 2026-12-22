---
subcategory: "Network Firewall"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_network_firewall_network_firewall_policy_profile_url_filtering"
sidebar_current: "docs-oci-datasource-network_firewall-network_firewall_policy_profile_url_filtering"
description: |-
  Provides details about a specific Network Firewall Policy Url Filtering Profile in Oracle Cloud Infrastructure Network Firewall service
---

# Data Source: oci_network_firewall_network_firewall_policy_profile_url_filtering
This data source provides details about a specific Network Firewall Policy Url Filtering Profile resource in Oracle Cloud Infrastructure Network Firewall service.

Gets a URL filtering profile by name in the context of a Network Firewall Policy.

## Example Usage

```hcl
data "oci_network_firewall_network_firewall_policy_profile_url_filtering" "test_network_firewall_policy_profile_url_filtering" {
	#Required
	name = var.network_firewall_policy_profile_url_filtering_name
	network_firewall_policy_id = oci_network_firewall_network_firewall_policy.test_network_firewall_policy.id
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Required) Unique name identifier for URL filtering profiles in the scope of a Network Firewall Policy.
* `network_firewall_policy_id` - (Required) Unique Network Firewall Policy identifier


Names exactly `.` or `..` are rejected before requests because they cannot be routed safely. Name encoding is preserved subject to service name validation. Import IDs must URL-encode the policy ID and profile name as separate path segments.

## Attributes Reference

The following attributes are exported:

* `actions` - URL category actions configured in this profile. A profile can contain at most 25 distinct URL_LIST entries and entries for all supported predefined URL categories. Duplicate `(type, name)` pairs are rejected. When URL_LIST and PRE_DEFINED_CATEGORY entries match the same URL, the URL_LIST entry takes precedence.
	* `action` - Action to take for matching traffic.
	* `name` - Name of the URL list or predefined URL category to match. When `type` is URL_LIST, this references a URL list in the same Network Firewall Policy. When `type` is PRE_DEFINED_CATEGORY, this references a category returned by `ListUrlLists` with `urlListType` set to `PREDEFINED`.
	* `type` - Type of URL category referenced by the action.
* `description` - The description of the URL filtering profile. This field can be used to add additional information.
* `is_log_container_page_only` - Indicates whether to log only the container page. Defaults to true when omitted.
* `log_http_headers` - HTTP request headers to log. When supplied, specify one or more unique supported headers.
* `name` - Unique name identifier for the URL filtering profile within the Network Firewall Policy.
* `parent_resource_id` - OCID of the Network Firewall Policy this URL filtering profile belongs to.
* `safe_search_enabled` - Many search engines have a safe search setting that filters out adult images and videos in search query return traffic. When you select the setting to Enable Safe Search Enforcement, the firewall blocks search results if the end user is not using the strictest safe search settings in the search query. The firewall can enforce safe search for the following search providers: Google, Yahoo, Bing, Yandex, and YouTube. This is a best-effort setting and is not guaranteed by the search providers to work with every website.
