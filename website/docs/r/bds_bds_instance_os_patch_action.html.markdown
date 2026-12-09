---
subcategory: "Big Data Service"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_bds_bds_instance_os_patch_action"
sidebar_current: "docs-oci-resource-bds-bds_instance_os_patch_action"
description: |-
  Provides the Bds Instance OS Patch Action resource in Oracle Cloud Infrastructure Big Data Service service
---

# oci_bds_bds_instance_os_patch_action
This resource provides the Bds Instance OS Patch Action resource in Oracle Cloud Infrastructure Big Data Service service.

Installs the specified OS patch on cluster nodes. Use the `NODE_BASED` strategy to patch a single selected node.

Api doc link for the resource: https://docs.oracle.com/en-us/iaas/api/#/en/bigdata/20190531/BdsInstance/InstallOsPatch

Example terraform configs related to the resource : https://github.com/oracle/terraform-provider-oci/tree/master/examples/big_data_service/bds_instance_os_patch


## Example Usage

```hcl
resource "oci_bds_bds_instance_os_patch_action" "test_bds_instance_os_patch_action" {
  #Required
  bds_instance_id = oci_bds_bds_instance.test_bds_instance.id
  cluster_admin_password = var.bds_instance_os_patch_action_cluster_admin_password
  os_patch_version = var.bds_instance_os_patch_action_os_patch_version

  #Optional
  is_dry_run = var.is_dry_run
  patching_configs {
    #Required
    patching_config_strategy = "BATCHING_BASED"

    #Settings for BATCHING_BASED only
    batch_size = var.bds_instance_os_patch_action_batch_size
    wait_time_between_batch_in_seconds = var.bds_instance_os_patch_action_wait_time_between_batch_in_seconds
    tolerance_threshold_per_batch           = var.bds_instance_os_patch_action_tolerance_threshold_per_batch
  } 
}
```

### Patch a single selected node

Provide exactly one node's Compute instance OCID in `node_id`, not its hostname. The node must belong to the specified cluster, and the requested OS patch must be available for that cluster. Do not supply batch or domain settings for this strategy.

```hcl
resource "oci_bds_bds_instance_os_patch_action" "single_node" {
  bds_instance_id         = var.bds_instance_id
  cluster_admin_password = var.bds_instance_os_patch_action_cluster_admin_password
  os_patch_version       = var.bds_instance_os_patch_action_os_patch_version
  is_dry_run             = false

  patching_configs {
    patching_config_strategy = "NODE_BASED"
    node_id                 = [var.bds_node_id]
  }
}
```

This example installs the patch on the selected node. This action resource does not support import; destroying it removes its Terraform state and does not roll back the installed patch. Recreating the action submits another patch request.

## Argument Reference

The following arguments are supported:

* `bds_instance_id` - (Required) The OCID of the cluster.
* `cluster_admin_password` - (Required) Base-64 encoded password for the cluster admin user.
* `is_dry_run` - (Optional) Perform dry run for the patch and stop without actually patching the cluster.
* `patching_configs` - (Optional) Detailed configurations for defining the behavior when installing OS patches. If not provided, nodes will be patched with down time.
    * `patching_config_strategy` - (Required) Type of strategy used for detailed patching configuration. Supported values are `DOWNTIME_BASED`, `BATCHING_BASED`, `DOMAIN_BASED`, and `NODE_BASED`.
    * `node_ids` - (Required when patching_config_strategy=NODE_BASED) A list containing exactly one node's Compute instance OCID. This field is only supported with `NODE_BASED`.
    * `batch_size` - (Required when patching_config_strategy=BATCHING_BASED) How many nodes to be patched in each iteration.
    * `wait_time_between_batch_in_seconds` - (Required when patching_config_strategy=BATCHING_BASED) The wait time between batches in seconds.
    * `tolerance_threshold_per_batch` - (Required when patching_config_strategy=BATCHING_BASED) Acceptable number of failed-to-be-patched nodes in each batch. The maximum number of failed-to-patch nodes cannot exceed 20% of the number of nodes.
    * `wait_time_between_domain_in_seconds` - (Required when patching_config_strategy=DOMAIN_BASED) The wait time between AD/FD in seconds.
    * `tolerance_threshold_per_domain` - (Required when patching_config_strategy=DOMAIN_BASED) Acceptable number of failed-to-be-patched nodes in each domain. The maximum number of failed-to-patch nodes cannot exceed 20% of the number of nodes.
* `os_patch_version` - (Required) The version of the OS patch to be installed.


** IMPORTANT **
Any change to a property that does not support update will force the destruction and recreation of the resource with the new property values

## Attributes Reference

The following attributes are exported:


## Timeouts

The `timeouts` block allows you to specify [timeouts](https://registry.terraform.io/providers/oracle/oci/latest/docs/guides/changing_timeouts) for certain operations:
* `create` - (Defaults to 60 minutes), when creating the Bds Instance Patch Action
* `update` - (Defaults to 20 minutes), when updating the Bds Instance Patch Action
* `delete` - (Defaults to 20 minutes), when destroying the Bds Instance Patch Action


## Import

Import is not supported for this resource.
