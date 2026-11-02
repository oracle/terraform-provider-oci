---
subcategory: "Load Balancer"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_load_balancer_load_balancer_icmp_config"
sidebar_current: "docs-oci-datasource-load_balancer-load_balancer_icmp_config"
description: |-
  Provides details about a specific Load Balancer Icmp Config in Oracle Cloud Infrastructure Load Balancer service
---

# Data Source: oci_load_balancer_load_balancer_icmp_config
This data source provides details about a specific Load Balancer Icmp Config resource in Oracle Cloud Infrastructure Load Balancer service.

Gets the ICMP ping response configuration for the specified load balancer.

## Example Usage

```hcl
data "oci_load_balancer_load_balancer_icmp_config" "test_load_balancer_icmp_config" {
	#Required
	load_balancer_id = oci_load_balancer_load_balancer.test_load_balancer.id
}
```

## Argument Reference

The following arguments are supported:

* `load_balancer_id` - (Required) The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the associated load balancer. 


## Attributes Reference

The following attributes are exported:

* `icmp_backend_set_names` - The list of backend set names that control whether the load balancer responds to ICMP echo (ping) requests. Ping requests are commonly used to verify that a network endpoint is reachable.

	Each backend set specified in this field controls whether the load balancer responds to ping requests.

	This field is present only when `icmpResponseBasedOn` is `BACKEND_SET`. When `icmpResponseBasedOn` is `VIP`, this field is omitted.

	Example: `["example_backend_set"]` 
* `icmp_response_based_on` - The source used to determine whether the load balancer responds to ICMP echo (ping) requests.
	* `VIP` - VIP refers to the load balancer's IP address. No ICMP backend set is configured, so the load balancer uses the VIP's default reachability behavior.
	* `BACKEND_SET` - The backend set in `icmpBackendSetNames` controls whether the load balancer responds to ICMP echo requests. 

