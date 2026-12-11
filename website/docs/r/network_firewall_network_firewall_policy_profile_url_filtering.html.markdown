---
subcategory: "Network Firewall"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_network_firewall_network_firewall_policy_profile_url_filtering"
sidebar_current: "docs-oci-resource-network_firewall-network_firewall_policy_profile_url_filtering"
description: |-
  Provides the Network Firewall Policy Url Filtering Profile resource in Oracle Cloud Infrastructure Network Firewall service
---

# oci_network_firewall_network_firewall_policy_profile_url_filtering
This resource provides the Network Firewall Policy Url Filtering Profile resource in Oracle Cloud Infrastructure Network Firewall service.
Api doc link for the resource: https://docs.oracle.com/iaas/api/#/en/network-firewall/latest/UrlFiltering

Example terraform configs related to the resource : https://github.com/oracle/terraform-provider-oci/tree/master/examples/network_firewall

Creates a URL filtering profile for the Network Firewall Policy.

## Example Usage

```hcl
resource "oci_network_firewall_network_firewall_policy_profile_url_filtering" "test_network_firewall_policy_profile_url_filtering" {
	#Required
	actions {
		#Required
		action = var.network_firewall_policy_profile_url_filtering_actions_action
		name = var.network_firewall_policy_profile_url_filtering_actions_name
		type = var.network_firewall_policy_profile_url_filtering_actions_type
	}
	name = var.network_firewall_policy_profile_url_filtering_name
	network_firewall_policy_id = oci_network_firewall_network_firewall_policy.test_network_firewall_policy.id

	#Optional
	description = var.network_firewall_policy_profile_url_filtering_description
	is_log_container_page_only = var.network_firewall_policy_profile_url_filtering_is_log_container_page_only
	log_http_headers = var.network_firewall_policy_profile_url_filtering_log_http_headers
	safe_search_enabled = var.network_firewall_policy_profile_url_filtering_safe_search_enabled
}
```

## Argument Reference

The following arguments are supported:

* `actions` - (Required) (Updatable) URL category actions configured in this profile. A profile can contain at most 25 distinct URL_LIST entries and entries for all supported predefined URL categories. Duplicate `(type, name)` pairs are rejected. When URL_LIST and PRE_DEFINED_CATEGORY entries match the same URL, the URL_LIST entry takes precedence.
	* `action` - (Required) (Updatable) Action to take for matching traffic.
	* `name` - (Required) (Updatable) Name of the URL list or predefined URL category to match. When `type` is URL_LIST, this references a URL list in the same Network Firewall Policy. When `type` is PRE_DEFINED_CATEGORY, this references a category returned by `ListUrlLists` with `urlListType` set to `PREDEFINED`.
	* `type` - (Required) (Updatable) Type of URL category referenced by the action.
* `description` - (Optional) (Updatable) The description of the URL filtering profile. This field can be used to add additional information.
* `is_log_container_page_only` - (Optional) (Updatable) Indicates whether to log only the container page. Defaults to true when omitted.
* `log_http_headers` - (Optional) (Updatable) HTTP request headers to log. When supplied, specify one or more unique supported headers.
* `name` - (Required) Unique name to identify the URL filtering profile within the Network Firewall Policy.
* `network_firewall_policy_id` - (Required) Unique Network Firewall Policy identifier
* `safe_search_enabled` - (Optional) (Updatable) Many search engines have a safe search setting that filters out adult images and videos in search query return traffic. When you select the setting to Enable Safe Search Enforcement, the firewall blocks search results if the end user is not using the strictest safe search settings in the search query. The firewall can enforce safe search for the following search providers: Google, Yahoo, Bing, Yandex, and YouTube. This is a best-effort setting and is not guaranteed by the search providers to work with every website.


** IMPORTANT **
Any change to a property that does not support update will force the destruction and recreation of the resource with the new property values

An existing nonempty `log_http_headers` list cannot be cleared by the API. Setting it to `[]`, `null`, or omitting it after configuring headers is rejected during update. A nonempty replacement list is supported. To remove all headers, explicitly replace the profile. Creating a profile without headers is supported.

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

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://registry.terraform.io/providers/oracle/oci/latest/docs/guides/changing_timeouts) for certain operations:
	* `create` - (Defaults to 20 minutes), when creating the Network Firewall Policy Url Filtering Profile
	* `update` - (Defaults to 20 minutes), when updating the Network Firewall Policy Url Filtering Profile
	* `delete` - (Defaults to 20 minutes), when destroying the Network Firewall Policy Url Filtering Profile


## Import

NetworkFirewallPolicyProfileUrlFilterings can be imported using the `id`, e.g.

```
$ terraform import oci_network_firewall_network_firewall_policy_profile_url_filtering.test_network_firewall_policy_profile_url_filtering "networkFirewallPolicies/{networkFirewallPolicyId}/profiles/urlFiltering/{urlFilteringProfileName}"
```
