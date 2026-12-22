---
subcategory: "Network Firewall"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_network_firewall_network_firewall_policy_decryption_rules"
sidebar_current: "docs-oci-datasource-network_firewall-network_firewall_policy_decryption_rules"
description: |-
  Provides the list of Network Firewall Policy Decryption Rules in Oracle Cloud Infrastructure Network Firewall service
---

# Data Source: oci_network_firewall_network_firewall_policy_decryption_rules
This data source provides the list of Network Firewall Policy Decryption Rules in Oracle Cloud Infrastructure Network Firewall service.

Returns a list of Decryption Rule for the Network Firewall Policy.


## Example Usage

```hcl
data "oci_network_firewall_network_firewall_policy_decryption_rules" "test_network_firewall_policy_decryption_rules" {
	#Required
	network_firewall_policy_id = oci_network_firewall_network_firewall_policy.test_network_firewall_policy.id

	#Optional, only one of the following should be provided
	decryption_rule_priority_order = var.network_firewall_policy_decryption_rule_decryption_rule_priority_order
	display_name = var.network_firewall_policy_decryption_rule_display_name
}
```

## Argument Reference

The following arguments are supported:

* `decryption_rule_priority_order` - (Optional) Unique priority order for Decryption Rules in the network firewall policy.
* `display_name` - (Optional) A filter to return only resources that match the entire display name given.
* `network_firewall_policy_id` - (Required) Unique Network Firewall Policy identifier


## Attributes Reference

The following attributes are exported:

* `decryption_rule_summary_collection` - The list of decryption_rule_summary_collection.

### NetworkFirewallPolicyDecryptionRule Reference

The following attributes are exported:

* `action` - Action:
	* NO_DECRYPT - Matching traffic is not decrypted.
	* DECRYPT - Matching traffic is decrypted with the specified `secret` according to the specified `decryptionProfile`. 
* `condition` - Match criteria used in Decryption Rule used on the firewall policy rules.
	* `destination_address` - An array of address list names to be evaluated against the traffic destination address.
	* `predefined_url_category` - An array of predefined URL category names to be evaluated against the request URL.
	* `services` - An array of Service List names in the same Network Firewall Policy to be evaluated against the traffic protocol and protocol-specific parameters.
	* `source_address` - An array of address list names to be evaluated against the traffic source address.
	* `url` - An array of custom URL List names in the same Network Firewall Policy to be evaluated against the request URL. Predefined URL Lists are not supported and must be rejected during validation.
* `decryption_profile` - The name of the decryption profile to use.
* `description` - The description of the decryption rule. This field can be used to add additional info.
* `name` - Name for the decryption rule, must be unique within the policy.
* `parent_resource_id` - OCID of the Network Firewall Policy this decryption rule belongs to.
* `position` - An object which defines the position of the rule.
	* `after_rule` - Identifier for rule after which this rule lies.
	* `before_rule` - Identifier for rule before which this rule lies.
* `secret` - The name of a mapped secret. Its `type` must match that of the specified decryption profile.
* `secrets` - An array of mapped secrets.

