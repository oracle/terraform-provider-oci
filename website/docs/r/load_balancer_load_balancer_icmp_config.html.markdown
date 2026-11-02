---
subcategory: "Load Balancer"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_load_balancer_load_balancer_icmp_config"
sidebar_current: "docs-oci-resource-load_balancer-load_balancer_icmp_config"
description: |-
  Provides the Load Balancer Icmp Config resource in Oracle Cloud Infrastructure Load Balancer service
---

# oci_load_balancer_load_balancer_icmp_config
This resource provides the Load Balancer Icmp Config resource in Oracle Cloud Infrastructure Load Balancer service.
Api doc link for the resource: https://docs.oracle.com/iaas/api/#/en/loadbalancer/latest/IcmpConfig

Example terraform configs related to the resource : https://github.com/oracle/terraform-provider-oci/tree/master/examples/load_balancer

Updates the backend set selection used to control whether the load balancer responds to ICMP echo (ping) requests.

## Example Usage

```hcl
resource "oci_load_balancer_load_balancer_icmp_config" "test_load_balancer_icmp_config" {
	#Required
	load_balancer_id = oci_load_balancer_load_balancer.test_load_balancer.id

	#Optional
	icmp_backend_set_names = var.load_balancer_icmp_config_icmp_backend_set_names
}
```

## Argument Reference

The following arguments are supported:

* `icmp_backend_set_names` - (Optional) (Updatable) The list of backend set names that control whether the load balancer responds to ICMP echo (ping) requests. Ping requests are commonly used to verify that a network endpoint is reachable. The current API supports specifying at most one backend set name.

	A non-empty list configures or replaces the backend set used to control ping response behavior. The backend set must exist on the load balancer and be reachable through the effective data path of at least one listener. The effective data path includes a listener's default backend set, path route set, or routing policy.

	If this field is omitted or null, the existing ICMP backend set configuration is preserved. Specify an empty list (`[]`) to clear the configuration. After the configuration is cleared, the load balancer uses its default ping response behavior.

	Clearing the configuration does not require backend set existence or listener reachability validation.

	After the configuration is accepted, the Load Balancer service evaluates backend health at runtime to determine whether to respond to ping requests.

	Example: `["example_backend_set"]` 
* `load_balancer_id` - (Required) The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the associated load balancer. 


** IMPORTANT **
Any change to a property that does not support update will force the destruction and recreation of the resource with the new property values

## Attributes Reference

The following attributes are exported:

* `icmp_backend_set_names` - The list of backend set names that control whether the load balancer responds to ICMP echo (ping) requests. Ping requests are commonly used to verify that a network endpoint is reachable.

	Each backend set specified in this field controls whether the load balancer responds to ping requests.

	This field is present only when `icmpResponseBasedOn` is `BACKEND_SET`. When `icmpResponseBasedOn` is `VIP`, this field is omitted.

	Example: `["example_backend_set"]` 
* `icmp_response_based_on` - The source used to determine whether the load balancer responds to ICMP echo (ping) requests.
	* `VIP` - VIP refers to the load balancer's IP address. No ICMP backend set is configured, so the load balancer uses the VIP's default reachability behavior.
	* `BACKEND_SET` - The backend set in `icmpBackendSetNames` controls whether the load balancer responds to ICMP echo requests. 

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://registry.terraform.io/providers/oracle/oci/latest/docs/guides/changing_timeouts) for certain operations:
	* `create` - (Defaults to 20 minutes), when creating the Load Balancer Icmp Config
	* `update` - (Defaults to 20 minutes), when updating the Load Balancer Icmp Config
	* `delete` - (Defaults to 20 minutes), when destroying the Load Balancer Icmp Config


## Import

LoadBalancerIcmpConfigs can be imported using the `id`, e.g.

```
$ terraform import oci_load_balancer_load_balancer_icmp_config.test_load_balancer_icmp_config "loadBalancers/{loadBalancerId}/icmpConfig" 
```

