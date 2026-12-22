---
subcategory: "Network Firewall"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_network_firewall_network_firewall_policy_decryption_rule"
sidebar_current: "docs-oci-resource-network_firewall-network_firewall_policy_decryption_rule"
description: |-
  Provides the Network Firewall Policy Decryption Rule resource in Oracle Cloud Infrastructure Network Firewall service
---

# oci_network_firewall_network_firewall_policy_decryption_rule
This resource provides the Network Firewall Policy Decryption Rule resource in Oracle Cloud Infrastructure Network Firewall service.
Api doc link for the resource: https://docs.oracle.com/iaas/api/#/en/network-firewall/latest/NetworkFirewallPolicyDecryptionRule

Example terraform configs related to the resource : https://github.com/oracle/terraform-provider-oci/tree/master/examples/network_firewall

Creates a new Decryption Rule for the Network Firewall Policy.


## Example Usage

```hcl
resource "oci_network_firewall_network_firewall_policy_decryption_rule" "test_network_firewall_policy_decryption_rule" {
	lifecycle = {
		ignore_changes = [position]
	}
	#Required
	name = var.network_firewall_policy_decryption_rule_name
	action = var.network_firewall_policy_decryption_rule_action
	condition {
		destination_address = var.network_firewall_policy_decryption_rule_condition_destination_address
		predefined_url_category = var.network_firewall_policy_decryption_rule_condition_predefined_url_category
		services = var.network_firewall_policy_decryption_rule_condition_services
		source_address = var.network_firewall_policy_decryption_rule_condition_source_address
		url = var.network_firewall_policy_decryption_rule_condition_url
	}
	network_firewall_policy_id = oci_network_firewall_network_firewall_policy.test_network_firewall_policy.id
	#Optional
	description = var.network_firewall_policy_decryption_rule_description
	decryption_profile = var.network_firewall_policy_decryption_rule_decryption_profile
	secret = var.network_firewall_policy_decryption_rule_secret
	position {
		#Optional
		after_rule = var.network_firewall_policy_decryption_rule_position_after_rule
		before_rule = var.network_firewall_policy_decryption_rule_position_before_rule
	}
	secrets = var.network_firewall_policy_decryption_rule_secrets
}
```

## Argument Reference

The following arguments are supported:

* `action` - (Required) (Updatable) Action:
	* NO_DECRYPT - Matching traffic is not decrypted.
	* DECRYPT - Matching traffic is decrypted with the specified `secret` according to the specified `decryptionProfile`.
* `condition` - (Required) (Updatable) Match criteria used in Decryption Rule used on the firewall policy rules.
	* `destination_address` - (Optional) (Updatable) An array of IP address list names to be evaluated against the traffic destination address.
	* `predefined_url_category` - (Optional) (Updatable) An array of predefined URL category names to be evaluated against the request URL.
	* `services` - (Optional) (Updatable) An array of Service List names in the same Network Firewall Policy to be evaluated against the traffic protocol and protocol-specific parameters.
	* `source_address` - (Optional) (Updatable) An array of IP address list names to be evaluated against the traffic source address.
	* `url` - (Optional) (Updatable) An array of custom URL List names in the same Network Firewall Policy to be evaluated against the request URL. Predefined URL Lists are not supported and must be rejected during validation.
* `decryption_profile` - (Required only when action is `DECRYPT`) (Updatable) The name of the decryption profile to use.
* `secret` - (Required only when action is `DECRYPT`) (Updatable) The name of a mapped secret. Its `type` must match that of the specified decryption profile.
* `secrets` - (Required only when action is `DECRYPT`) (Updatable) An array of mapped secrets. Its `type` must match that of the specified decryption profile.
* `description` - (Optional) (Updatable) The description of the decryption rule. This field can be used to add additional info.
* `name` - (Required) Name for the decryption rule, must be unique within the policy.
* `network_firewall_policy_id` - (Required) Unique Network Firewall Policy identifier
* `position` - (Optional) (Updatable) An object which defines the position of the rule. Only one of `after_rule` or `before_rule` should be provided.
	* `after_rule` - (Optional) (Updatable) Identifier for rule after which this rule lies.
	* `before_rule` - (Optional) (Updatable) Identifier for rule before which this rule lies.


** IMPORTANT **
Any change to a property that does not support update will force the destruction and recreation of the resource with the new property values

To clear `condition.predefined_url_category`, `condition.url`, or `condition.services`, set the corresponding list to `[]`. The provider sends a JSON null for an empty criterion, as required by the API. Omitting one of these optional computed criteria preserves its existing value in Terraform state.

## Attributes Reference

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
* `secret` - The name of a mapped secret. Its `type` must match that of the specified decryption profile.
* `secrets` - An array of mapped secrets.
* `name` - Name for the decryption rule, must be unique within the policy.
* `parent_resource_id` - OCID of the Network Firewall Policy this decryption rule belongs to.
* `position` - An object which defines the position of the rule.
	* `after_rule` - Identifier for rule after which this rule lies.
	* `before_rule` - Identifier for rule before which this rule lies.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://registry.terraform.io/providers/oracle/oci/latest/docs/guides/changing_timeouts) for certain operations:
	* `create` - (Defaults to 20 minutes), when creating the Network Firewall Policy Decryption Rule
	* `update` - (Defaults to 20 minutes), when updating the Network Firewall Policy Decryption Rule
	* `delete` - (Defaults to 20 minutes), when destroying the Network Firewall Policy Decryption Rule


## Import

NetworkFirewallPolicyDecryptionRules can be imported using the `name`, e.g.

```
$ terraform import oci_network_firewall_network_firewall_policy_decryption_rule.test_network_firewall_policy_decryption_rule "networkFirewallPolicies/{networkFirewallPolicyId}/decryptionRules/{decryptionRuleName}" 
```

