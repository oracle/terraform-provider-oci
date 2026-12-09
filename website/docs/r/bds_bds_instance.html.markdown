---
subcategory: "Big Data Service"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_bds_bds_instance"
sidebar_current: "docs-oci-resource-bds-bds_instance"
description: |-
  Provides the Bds Instance resource in Oracle Cloud Infrastructure Big Data Service service
---

# oci_bds_bds_instance
This resource provides the Bds Instance resource in Oracle Cloud Infrastructure Big Data Service service.
Api doc link for the resource: https://docs.oracle.com/iaas/api/#/en/bigdata/latest/BdsInstance

Example terraform configs related to the resource : https://github.com/oracle/terraform-provider-oci/tree/master/examples/big_data_service

Creates a new BDS instance.


## Example Usage

```hcl
resource "oci_bds_bds_instance" "test_bds_instance" {
	#Required
	cluster_admin_password = var.bds_instance_cluster_admin_password
	cluster_public_key = var.bds_instance_cluster_public_key
	cluster_version = var.bds_instance_cluster_version
	compartment_id = var.compartment_id
	display_name = var.bds_instance_display_name
	is_high_availability = var.bds_instance_is_high_availability
	is_secure = var.bds_instance_is_secure
	master_node {
		#Required
		shape = var.bds_instance_nodes_shape
		subnet_id = oci_core_subnet.test_subnet.id
		number_of_nodes = var.bds_instance_number_of_nodes
		#Optional
        block_volume_size_in_gbs = var.bds_instance_nodes_block_volume_size_in_gbs
		shape_config {

			#Optional
			memory_in_gbs = var.bds_instance_nodes_shape_config_memory_in_gbs
            nvmes = var.bds_instance_nodes_shape_config_nvmes
			ocpus = var.bds_instance_nodes_shape_config_ocpus
		}
	}
	util_node {
		#Required
		shape = var.bds_instance_nodes_shape
		subnet_id = oci_core_subnet.test_subnet.id
		number_of_nodes = var.bds_instance_number_of_nodes
		#Optional
        block_volume_size_in_gbs = var.bds_instance_nodes_block_volume_size_in_gbs
		shape_config {

			#Optional
			memory_in_gbs = var.bds_instance_nodes_shape_config_memory_in_gbs
            nvmes = var.bds_instance_nodes_shape_config_nvmes
			ocpus = var.bds_instance_nodes_shape_config_ocpus
		}
	}
	worker_node {
		#Required
		shape = var.bds_instance_nodes_shape
		subnet_id = oci_core_subnet.test_subnet.id
		number_of_nodes = var.bds_instance_number_of_nodes
		#Optional
        block_volume_size_in_gbs = var.bds_instance_nodes_block_volume_size_in_gbs
		shape_config {

			#Optional
			memory_in_gbs = var.bds_instance_nodes_shape_config_memory_in_gbs
            nvmes = var.bds_instance_nodes_shape_config_nvmes
			ocpus = var.bds_instance_nodes_shape_config_ocpus
		}
	}

	compute_only_worker_node {
		#Required
		shape = var.bds_instance_nodes_shape
		subnet_id = oci_core_subnet.test_subnet.id
		number_of_nodes = var.bds_instance_number_of_nodes
		#Optional
        block_volume_size_in_gbs = var.bds_instance_nodes_block_volume_size_in_gbs
		shape_config {

			#Optional
			memory_in_gbs = var.bds_instance_nodes_shape_config_memory_in_gbs
			nvmes = var.bds_instance_nodes_shape_config_nvmes
			ocpus = var.bds_instance_nodes_shape_config_ocpus
		}
	}
    edge_node {
    	#Required
    	shape = var.bds_instance_nodes_shape
    	subnet_id = oci_core_subnet.test_subnet.id
    	number_of_nodes = var.bds_instance_number_of_nodes
    	#Optional
        block_volume_size_in_gbs = var.bds_instance_nodes_block_volume_size_in_gbs
    	shape_config {
    
    		#Optional
    		memory_in_gbs = var.bds_instance_nodes_shape_config_memory_in_gbs
    		nvmes = var.bds_instance_nodes_shape_config_nvmes
    		ocpus = var.bds_instance_nodes_shape_config_ocpus
    	}
    }
	kafka_broker_node {
		#Required
		shape = var.bds_instance_nodes_shape
		subnet_id = oci_core_subnet.test_subnet.id
		number_of_nodes = var.bds_instance_number_of_nodes
		#Optional
		block_volume_size_in_gbs = var.bds_instance_nodes_block_volume_size_in_gbs
		shape_config {

			#Optional
			memory_in_gbs = var.bds_instance_nodes_shape_config_memory_in_gbs
			nvmes = var.bds_instance_nodes_shape_config_nvmes
			ocpus = var.bds_instance_nodes_shape_config_ocpus
		}
	}

	#Optional
	bds_capacity_reservation_configurations {
		#Required
		bds_capacity_reservation_id = oci_bds_bds_capacity_reservation.test_bds_capacity_reservation.id
		display_name = var.bds_instance_bds_capacity_reservation_configurations_display_name
	}

	bds_cluster_version_summary {
		#Optional
		bds_version = var.bds_instance_bds_cluster_version_summary_bds_version
		odh_version = var.bds_instance_bds_cluster_version_summary_odh_version
	}

	#Optional
	# Leave these counters at zero until a capacity move is requested.
	move_instances_into_capacity_reservation_trigger = 0
	move_instances_out_of_capacity_reservation_trigger = 0
	bootstrap_script_url = var.bds_instance_bootstrap_script_url
	cluster_profile = var.bds_instance_cluster_profile
	defined_tags = var.bds_instance_defined_tags
	freeform_tags = var.bds_instance_freeform_tags
	is_secret_reused = var.bds_instance_is_secret_reused
	kerberos_realm_name = var.bds_instance_kerberos_realm_name
	kms_key_id = var.bds_instance_kms_key_id
	ignore_existing_nodes_shape = var.ignore_existing_nodes_shape
	network_config {

		#Optional
		cidr_block = var.bds_instance_network_config_cidr_block
		is_nat_gateway_required = var.bds_instance_network_config_is_nat_gateway_required
	}
	# Use secret_id instead of cluster_admin_password when the admin password is stored in Vault.
	# secret_id = oci_vault_secret.test_secret.id
}
```

## Moving existing instances into or out of capacity reservations

To move all existing Compute instances in a BDS cluster into the Compute capacity reservations referenced by its current active BDS capacity reservation configuration, increment `move_instances_into_capacity_reservation_trigger` in the existing cluster resource. An active configuration must already be associated with the cluster.

For example, change the counters from their initial values of zero to:

```hcl
move_instances_into_capacity_reservation_trigger = 1
move_instances_out_of_capacity_reservation_trigger = 0
```

To move all existing Compute instances out of their capacity reservations and into on-demand capacity, increment `move_instances_out_of_capacity_reservation_trigger` instead. Keep the other counter unchanged. Each subsequent invocation requires a value greater than that counter's previous value; do not reset or decrease a counter. A positive counter supplied during cluster creation also runs the corresponding action after the cluster is created.

These actions apply to all existing Compute instances in the cluster, not to an individually selected node. Associating a capacity reservation configuration and moving existing instances are separate operations. The service validates reservation capacity and operation eligibility.

## Argument Reference

The following arguments are supported:

* `bds_capacity_reservation_configurations` - (Optional) Optional BDS capacity reservation configurations to associate with the cluster during creation.
	* `bds_capacity_reservation_id` - (Required) The OCID of the BDS capacity reservation to associate with the BDS cluster.
	* `display_name` - (Required) A user-friendly name for the BDS capacity reservation configuration.
* `bds_cluster_version_summary` - (Optional) Cluster version details including BDS and ODH version information. When this block is specified, provide at least one of `bds_version` or `odh_version`; if both values are null, the service rejects the request.
	* `bds_version` - (Optional) BDS version to be used for cluster creation.
	* `odh_version` - (Optional) ODH version to be used for cluster creation.
* `bootstrap_script_url` - (Optional) (Updatable) Pre-authenticated URL of the script in Object Store that is downloaded and executed.
* `cluster_admin_password` - (Optional) (Updatable) Base-64 encoded password for the cluster (and Cloudera Manager) admin user. Not required if the secretId is specified.
* `cluster_profile` - (Optional) Profile of the Big Data Service cluster.
* `cluster_public_key` - (Required) The SSH public key used to authenticate the cluster connection.
* `cluster_version` - (Required) Version of the Hadoop distribution. The SDK supports `ODH3_0` for ODH 3 clusters, as well as `ODH2_0`, `ODH1`, `ODH0_9`, and `CDH`. Select a distribution and compatible `bds_cluster_version_summary` values supported by the service.
* `compartment_id` - (Required) (Updatable) The OCID of the compartment
* `display_name` - (Required) (Updatable) Name of the BDS instance
* `is_cloud_sql_configured` -(Optional) (Updatable) Boolean flag specifying whether we configure Cloud SQL or not
* `cloud_sql_details` -(Optional) The information about added Cloud SQL capability
    * `block_volume_size_in_gbs` - (Required) The size of block volume in GB that needs to be attached to a given node. All the necessary details needed for attachment are managed by service itself. 
    * `shape` - (Required) Shape of the node
* `defined_tags` - (Optional) (Updatable) Defined tags for this resource. Each key is predefined and scoped to a namespace. Example: `{"foo-namespace.bar-key": "value"}` 
* `freeform_tags` - (Optional) (Updatable) Simple key-value pair that is applied without any predefined name, type or scope. Exists for cross-compatibility only. Example: `{"bar-key": "value"}` 
* `is_high_availability` - (Required) Boolean flag specifying whether or not the cluster is HA
* `is_secure` - (Required) Boolean flag specifying whether or not the cluster should be setup as secure.
* `kerberos_realm_name` - (Optional) The user-defined kerberos realm name.
* `kms_key_id` - (Optional) (Updatable) The OCID of the Key Management master encryption key.
* `network_config` - (Optional) Additional configuration of the user's network.
	* `cidr_block` - (Optional) The CIDR IP address block of the VCN.
	* `is_nat_gateway_required` - (Optional) A boolean flag whether to configure a NAT gateway.
* `state` - (Optional) (Updatable) The target state for the Bds Instance. Could be set to `ACTIVE` or `INACTIVE`. 
* `move_instances_into_capacity_reservation_trigger` - (Optional) (Updatable) Increment this integer counter to move all existing Compute instances in the cluster into the Compute capacity reservations referenced by the cluster's current active BDS capacity reservation configuration. Each update must increase the previous value.
* `move_instances_out_of_capacity_reservation_trigger` - (Optional) (Updatable) Increment this integer counter to move all existing Compute instances in the cluster out of their Compute capacity reservations and into on-demand capacity. Each update must increase the previous value.
* `secret_id` - (Optional) (Updatable) The secretId for the clusterAdminPassword.
* `remove_node` - (Optional) (Updatable) An optional property when used triggers Remove Node from an Active Cluster. Takes the node ocid as input
* `remove_nodes` - (Optional) (Updatable) A list of node OCIDs to remove from an active cluster.
* `is_force_stop_jobs` - (Optional) (Updatable) When setting state as `INACTIVE` for stopping a cluster, setting this flag to true forcefully stops the bds instance.
* `is_kafka_configured` - (Optional) Boolean flag specifying whether or not Kafka should be configured.
* `is_secret_reused` - (Optional) (Updatable) Whether to persist the provided secret OCID and reuse it for future operations.
* `os_patch_version` - (Optional) (Updatable) The version of the patch to be updated. To patch a selected node, use [`oci_bds_bds_instance_os_patch_action`](bds_bds_instance_os_patch_action.html) with the `NODE_BASED` strategy and `node_ids`.
* `ignore_existing_nodes_shape` - Tag to ignore changing the shape of existing worker, master, utility, compute_only_worker, edge, kafka_broker nodes, in a list format, when new nodes are added with a different shape.
* `master_node` - (Required) The master node in the BDS instance
	* `block_volume_size_in_gbs` - (Optional) The size of block volume in GB that needs to be attached to a given node. All the necessary details needed for attachment are managed by service itself.
	* `number_of_nodes` - (Required) The amount of master nodes should be created.
	* `shape` - (Required) Shape of the node
	* `subnet_id` - (Required) The OCID of the subnet in which the node should be created
	* `shape_config` - (Optional) The shape configuration requested for the node.
		* `memory_in_gbs` - (Optional) The total amount of memory available to the node, in gigabytes
		* `ocpus` - (Optional) The total number of OCPUs available to the node.
* `util_node` - (Required) The utility node in the BDS instance
	* `block_volume_size_in_gbs` - (Optional) The size of block volume in GB that needs to be attached to a given node. All the necessary details needed for attachment are managed by service itself.
	* `number_of_nodes` - (Required) The amount of utility nodes should be created.
	* `shape` - (Required) Shape of the node
	* `subnet_id` - (Required) The OCID of the subnet in which the node should be created
	* `shape_config` - (Optional) The shape configuration requested for the node.
		* `memory_in_gbs` - (Optional) The total amount of memory available to the node, in gigabytes
		* `ocpus` - (Optional) The total number of OCPUs available to the node.
* `worker_node` - (Required) The worker node in the BDS instance
	* `block_volume_size_in_gbs` - (Optional) The size of block volume in GB that needs to be attached to a given node. All the necessary details needed for attachment are managed by service itself.
	* `number_of_nodes` - (Required) The amount of worker nodes should be created, at least be 3.
	* `shape` - (Required) Shape of the node
	* `subnet_id` - (Required) The OCID of the subnet in which the node should be created
	* `shape_config` - (Optional) The shape configuration requested for the node.
		* `memory_in_gbs` - (Optional) The total amount of memory available to the node, in gigabytes
		* `ocpus` - (Optional) The total number of OCPUs available to the node.
* `compute_only_worker_node` - (Optional) The compute-only worker node in the BDS instance
	* `block_volume_size_in_gbs` - (Optional) The size of block volume in GB that needs to be attached to a given node. All the necessary details needed for attachment are managed by service itself.
	* `number_of_nodes` - (Required) The amount of worker nodes should be created
	* `shape` - (Required) Shape of the node
	* `subnet_id` - (Required) The OCID of the subnet in which the node should be created
	* `shape_config` - (Optional) The shape configuration requested for the node.
		* `memory_in_gbs` - (Optional) The total amount of memory available to the node, in gigabytes
		* `ocpus` - (Optional) The total number of OCPUs available to the node.
* `kafka_broker_node` - (Optional) The kafka broker node in the BDS instance
	* `block_volume_size_in_gbs` - (Optional) The size of block volume in GB that needs to be attached to a given node. All the necessary details needed for attachment are managed by service itself.
	* `number_of_nodes` - (Required) The amount of worker nodes should be created
	* `shape` - (Required) Shape of the node
	* `subnet_id` - (Required) The OCID of the subnet in which the node should be created
	* `shape_config` - (Optional) The shape configuration requested for the node.
		* `memory_in_gbs` - (Optional) The total amount of memory available to the node, in gigabytes
		* `ocpus` - (Optional) The total number of OCPUs available to the node.
** IMPORTANT **
Any change to a property that does not support update will force the destruction and recreation of the resource with the new property values

## Attributes Reference

The following attributes are exported:

* `bds_capacity_reservation_configurations` - The list of BDS capacity reservation configurations associated with the cluster.
	* `bds_capacity_reservation_id` - The OCID of the BDS capacity reservation associated with the BDS cluster.
	* `bds_instance_id` - The OCID of the BDS cluster associated with the BDS capacity reservation.
	* `display_name` - The display name of the BDS capacity reservation configuration.
	* `id` - The OCID of the BDS capacity reservation configuration.
	* `state` - The lifecycle state of the BDS capacity reservation configuration.
	* `time_created` - The time the BDS capacity reservation configuration was created, shown as an RFC 3339 formatted datetime string.
	* `time_updated` - The time the BDS capacity reservation configuration was updated, shown as an RFC 3339 formatted datetime string.
* `bds_cluster_version_summary` - Cluster version details including BDS and ODH version information.
	* `bds_version` - BDS version to be used for cluster creation.
	* `odh_version` - ODH version to be used for cluster creation.
* `bootstrap_script_url` - pre-authenticated URL of the bootstrap script in Object Store that can be downloaded and executed.
* `cloud_sql_details` - The information about added Cloud SQL capability
	* `block_volume_size_in_gbs` - The size of block volume in GB that needs to be attached to a given node. All the necessary details needed for attachment are managed by service itself. 
	* `ip_address` - IP address of the Cloud SQL node
	* `is_kerberos_mapped_to_database_users` - Boolean flag specifying whether or not are Kerberos principals mapped to database users. 
	* `kerberos_details` - Details about Kerberos principals
		* `keytab_file` - Location of the keytab file
		* `principal_name` - Name of the Kerberos principal
	* `kms_key_id` - The OCID of the Key Management master encryption key
	* `shape` - Shape of the node
* `cluster_details` - Specific info about a Hadoop cluster
	* `ambari_url` - The URL of Ambari
	* `bd_cell_version` - Cloud SQL cell version.
	* `bda_version` - BDA version installed in the cluster
	* `bdm_version` - Big Data Manager version installed in the cluster.
	* `bds_version` - Big Data Service version installed in the cluster.
	* `big_data_manager_url` - The URL of Big Data Manager.
	* `cloudera_manager_url` - The URL of Cloudera Manager
	* `csql_cell_version` - Big Data SQL version.
	* `db_version` - Cloud SQL query server database version.
	* `hue_server_url` - The URL of the Hue server.
	* `jupyter_hub_url` - The URL of the Jupyterhub.
	* `odh_version` - Version of the ODH (Oracle Distribution including Apache Hadoop) installed on the cluster.
	* `os_version` - Oracle Linux version installed in the cluster.
	* `time_created` - The time the cluster was created, shown as an RFC 3339 formatted datetime string.
	* `time_refreshed` - The time the cluster was automatically or manually refreshed, shown as an RFC 3339 formatted datetime string. 
* `cluster_profile` - Profile of the Big Data Service cluster.
* `cluster_version` - Version of the Hadoop distribution.
* `compartment_id` - The OCID of the compartment.
* `created_by` - The user who created the cluster.
* `defined_tags` - Defined tags for this resource. Each key is predefined and scoped to a namespace. For example, `{"foo-namespace": {"bar-key": "value"}}` 
* `display_name` - The name of the cluster.
* `freeform_tags` - Simple key-value pair that is applied without any predefined name, type, or scope. Exists for cross-compatibility only. For example, `{"bar-key": "value"}` 
* `id` - The OCID of the Big Data Service resource.
* `is_cloud_sql_configured` - Boolean flag specifying whether or not Cloud SQL should be configured.
* `is_high_availability` - Boolean flag specifying whether or not the cluster is highly available (HA)
* `is_kafka_configured` - Boolean flag specifying whether or not Kafka should be configured.
* `is_secret_reused` - Boolean flag specifying whether or not to persist the provided secret OCID and reuse it for future operations.
* `is_secure` - Boolean flag specifying whether or not the cluster should be set up as secure.
* `kms_key_id` - The OCID of the Key Management master encryption key.
* `network_config` - Additional configuration of the user's network.
	* `cidr_block` - The CIDR IP address block of the VCN.
	* `is_nat_gateway_required` - A boolean flag whether to configure a NAT gateway.
* `nodes` - The list of nodes in the cluster.
	* `attached_block_volumes` - The list of block volumes attached to a given node.
		* `volume_attachment_id` - The OCID of the volume attachment.
		* `volume_size_in_gbs` - The size of the volume in GBs.
	* `availability_domain` - The name of the availability domain in which the node is running.
	* `certificate_configuration_id` - ID of the certificate configuration which is used to generate the certificate for the node.
	* `compute_capacity_reservation_id` - The OCID of the Compute capacity reservation used by this node.
	* `display_name` - The name of the node.
	* `fault_domain` - The name of the fault domain in which the node is running.
	* `hostname` - The fully-qualified hostname (FQDN) of the node.
	* `image_id` - The OCID of the image from which the node was created.
	* `instance_id` - The OCID of the underlying Oracle Cloud Infrastructure Compute instance.
	* `ip_address` - IP address of the node.
	* `is_reboot_required` - Indicates if the node requires a reboot to either reflect the latest os kernel or take actions for maintenance reboot.
	* `local_disks_total_size_in_gbs` - The aggregate size of all local disks, in gigabytes. If the instance does not have any local disks, this field is null.
	* `memory_in_gbs` - The total amount of memory available to the node, in gigabytes.
	* `node_type` - Cluster node type.
	* `nvmes` - The number of NVMe drives to be used for storage. A single drive has 6.8 TB available.
	* `ocpus` - The total number of OCPUs available to the node.
	* `odh_version` - Version of the ODH (Oracle Distribution including Apache Hadoop) for the node.
	* `os_version` - BDS-assigned Operating System version for the node.
	* `shape` - Shape of the node.
	* `ssh_fingerprint` - The fingerprint of the SSH key used for node access.
	* `state` - The state of the node.
	* `subnet_id` - The OCID of the subnet in which the node is to be created.
	* `time_created` - The time the node was created, shown as an RFC 3339 formatted datetime string.
	* `time_maintenance_reboot_due` - The date and time the instance is expected to be stopped / started, in the format defined by RFC3339.
	* `time_updated` - The time the cluster was updated, shown as an RFC 3339 formatted datetime string.
* `number_of_nodes` - The number of nodes that form the cluster.
* `number_of_nodes_requiring_maintenance_reboot` - Number of nodes that require a maintenance reboot
* `secret_id` - The secretId for the clusterAdminPassword.
* `state` - The state of the cluster.
* `time_created` - The time the cluster was created, shown as an RFC 3339 formatted datetime string.
* `time_earliest_certificate_expiration` - The earliest time of certificate expiration date across the certificates of all current nodes under this cluster.
* `time_updated` - The time the cluster was updated, shown as an RFC 3339 formatted datetime string.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://registry.terraform.io/providers/oracle/oci/latest/docs/guides/changing_timeouts) for certain operations:
	* `create` - (Defaults to 12 hours), when creating the Bds Instance
	* `update` - (Defaults to 12 hours), when updating the Bds Instance
	* `delete` - (Defaults to 12 hours), when destroying the Bds Instance


## Import

BdsInstances can be imported using the `id`, e.g.

```
$ terraform import oci_bds_bds_instance.test_bds_instance "id"
```
