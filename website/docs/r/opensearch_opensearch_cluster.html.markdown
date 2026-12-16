---
subcategory: "Opensearch"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_opensearch_opensearch_cluster"
sidebar_current: "docs-oci-resource-opensearch-opensearch_cluster"
description: |-
  Provides the Opensearch Cluster resource in Oracle Cloud Infrastructure Opensearch service
---

# oci_opensearch_opensearch_cluster
This resource provides the Opensearch Cluster resource in Oracle Cloud Infrastructure Opensearch service.
Api doc link for the resource: https://docs.oracle.com/iaas/api/#/en/opensearch/latest/OpensearchCluster

Example terraform configs related to the resource : https://github.com/oracle/terraform-provider-oci/tree/master/examples/opensearch

Creates a new OpensearchCluster.

## Prerequisites
The below policies must be created in compartment before creating OpensearchCluster

##### {Compartment-Name} - Name of  your compartment
```
Allow service opensearch to manage vnics in compartment {Compartment-Name}
Allow service opensearch to use subnets in compartment {Compartment-Name}
Allow service opensearch to use network-security-groups in compartment {Compartment-Name}
Allow service opensearch to manage vcns in compartment {Compartment-Name}
```

For latest documentation on OpenSearch use please refer to https://docs.oracle.com/en-us/iaas/Content/search-opensearch/home.htm  
Required permissions: https://docs.oracle.com/en-us/iaas/Content/search-opensearch/Concepts/ocisearchpermissions.htm

## Example Usage

```hcl
resource "oci_opensearch_opensearch_cluster" "test_opensearch_cluster" {
	#Required
	compartment_id = var.compartment_id
	data_node_count = var.opensearch_cluster_data_node_count
	data_node_host_memory_gb = var.opensearch_cluster_data_node_host_memory_gb
	data_node_host_ocpu_count = var.opensearch_cluster_data_node_host_ocpu_count
	data_node_host_type = var.opensearch_cluster_data_node_host_type
	data_node_storage_gb = var.opensearch_cluster_data_node_storage_gb
	display_name = var.opensearch_cluster_display_name
	master_node_count = var.opensearch_cluster_master_node_count
	master_node_host_memory_gb = var.opensearch_cluster_master_node_host_memory_gb
	master_node_host_ocpu_count = var.opensearch_cluster_master_node_host_ocpu_count
	master_node_host_type = var.opensearch_cluster_master_node_host_type
	opendashboard_node_count = var.opensearch_cluster_opendashboard_node_count
	opendashboard_node_host_memory_gb = var.opensearch_cluster_opendashboard_node_host_memory_gb
	opendashboard_node_host_ocpu_count = var.opensearch_cluster_opendashboard_node_host_ocpu_count
	software_version = var.opensearch_cluster_software_version
	subnet_compartment_id = oci_identity_compartment.test_compartment.id
	subnet_id = oci_core_subnet.test_subnet.id
	vcn_compartment_id = oci_identity_compartment.test_compartment.id
	vcn_id = oci_core_vcn.test_vcn.id

	#Optional
	certificate_config {

		#Optional
		cluster_certificate_mode = var.opensearch_cluster_certificate_config_cluster_certificate_mode
		dashboard_certificate_mode = var.opensearch_cluster_certificate_config_dashboard_certificate_mode
		open_search_api_certificate_id = oci_apigateway_certificate.test_certificate.id
		open_search_dashboard_certificate_id = oci_apigateway_certificate.test_certificate.id
	}
	coordinator_node_count = var.opensearch_cluster_coordinator_node_count
	coordinator_node_host_memory_gb = var.opensearch_cluster_coordinator_node_host_memory_gb
	coordinator_node_host_ocpu_count = var.opensearch_cluster_coordinator_node_host_ocpu_count
	coordinator_node_host_shape = var.opensearch_cluster_coordinator_node_host_shape
	coordinator_node_host_type = var.opensearch_cluster_coordinator_node_host_type
	data_node_host_bare_metal_shape = var.opensearch_cluster_data_node_host_bare_metal_shape
	data_node_host_shape = var.opensearch_cluster_data_node_host_shape
	defined_tags = {"foo-namespace.bar-key"= "value"}
	freeform_tags = {"bar-key"= "value"}
	inbound_cluster_ids = var.opensearch_cluster_inbound_cluster_ids
	load_balancer_config {
		#Required
		load_balancer_service_type = var.opensearch_cluster_load_balancer_config_load_balancer_service_type

		#Optional
		load_balancer_max_bandwidth_in_mbps = var.opensearch_cluster_load_balancer_config_load_balancer_max_bandwidth_in_mbps
		load_balancer_min_bandwidth_in_mbps = var.opensearch_cluster_load_balancer_config_load_balancer_min_bandwidth_in_mbps
	}
	logging_config {

		#Optional
		open_search_logging_config {
			#Required
			log_retention_days = var.opensearch_cluster_logging_config_open_search_logging_config_log_retention_days
		}
	}
	maintenance_details {

		#Optional
		notification_email_ids = var.opensearch_cluster_maintenance_details_notification_email_ids
	}
	master_node_host_bare_metal_shape = var.opensearch_cluster_master_node_host_bare_metal_shape
	master_node_host_shape = var.opensearch_cluster_master_node_host_shape
	ml_node_count = var.opensearch_cluster_ml_node_count
	ml_node_host_memory_gb = var.opensearch_cluster_ml_node_host_memory_gb
	ml_node_host_ocpu_count = var.opensearch_cluster_ml_node_host_ocpu_count
	ml_node_host_shape = var.opensearch_cluster_ml_node_host_shape
	ml_node_host_type = var.opensearch_cluster_ml_node_host_type
	ml_node_storage_gb = var.opensearch_cluster_ml_node_storage_gb
	nsg_id = oci_opensearch_nsg.test_nsg.id
	opendashboard_node_host_shape = var.opensearch_cluster_opendashboard_node_host_shape
	outbound_cluster_config {
		#Required
		is_enabled = var.opensearch_cluster_outbound_cluster_config_is_enabled
		outbound_clusters {
			#Required
			display_name = var.opensearch_cluster_outbound_cluster_config_outbound_clusters_display_name
			seed_cluster_id = oci_opensearch_opensearch_cluster.test_opensearch_cluster.id

			#Optional
			is_skip_unavailable = var.opensearch_cluster_outbound_cluster_config_outbound_clusters_is_skip_unavailable
			mode = var.opensearch_cluster_outbound_cluster_config_outbound_clusters_mode
			ping_schedule = var.opensearch_cluster_outbound_cluster_config_outbound_clusters_ping_schedule
		}
	}
	remote_reindex_trust_config {
		#Required
		remote_sources {
			#Required
			endpoint = var.opensearch_cluster_remote_reindex_trust_config_remote_sources_endpoint
			# Specify exactly one of ca_bundle_id or the deprecated certificate_id.
			ca_bundle_id = oci_certificates_management_ca_bundle.test_ca_bundle.id

			#Optional
			endpoint_resolution_ip = var.opensearch_cluster_remote_reindex_trust_config_remote_sources_endpoint_resolution_ip
		}
	}
	reverse_connection_endpoint_customer_ips = var.opensearch_cluster_reverse_connection_endpoint_customer_ips
	search_node_count = var.opensearch_cluster_search_node_count
	search_node_host_memory_gb = var.opensearch_cluster_search_node_host_memory_gb
	search_node_host_ocpu_count = var.opensearch_cluster_search_node_host_ocpu_count
	search_node_host_shape = var.opensearch_cluster_search_node_host_shape
	search_node_host_type = var.opensearch_cluster_search_node_host_type
	search_node_storage_gb = var.opensearch_cluster_search_node_storage_gb
	security_attributes = var.opensearch_cluster_security_attributes
	security_master_user_auth_details {
		#Required
		user_details {
			#Required
			password_details {
				#Required
				source_type = var.opensearch_cluster_security_master_user_auth_details_user_details_password_details_source_type

				#Optional
				plain_password = var.opensearch_cluster_security_master_user_auth_details_user_details_password_details_plain_password
				vault_secret_id = oci_vault_secret.test_secret.id
			}
			username = var.opensearch_cluster_security_master_user_auth_details_user_details_username
		}
	}
	security_master_user_name = oci_identity_user.test_user.name
	security_master_user_password_hash = var.opensearch_cluster_security_master_user_password_hash
	security_mode = var.opensearch_cluster_security_mode
	system_tags = var.opensearch_cluster_system_tags
}
```

## Argument Reference

The following arguments are supported:

* `certificate_config` - (Optional) (Updatable) Custom certificate config for customer provided certs.
	* `cluster_certificate_mode` - (Optional) (Updatable) Specifies whether the certificate to be used in cluster is managed by OpenSearch or Oracle Cloud Infrastructure Certificates service.
	* `dashboard_certificate_mode` - (Optional) (Updatable) Specifies whether the certificate to be used in dashboard is managed by OpenSearch or Oracle Cloud Infrastructure Certificates service.
	* `open_search_api_certificate_id` - (Optional) (Updatable) certificate to be used for OpenSearch cluster api communication
	* `open_search_dashboard_certificate_id` - (Optional) (Updatable) certificate to be used for OpenSearch dashboard api communication
* `compartment_id` - (Required) The OCID of the compartment to create the cluster in.
* `coordinator_node_count` - (Optional) (Updatable) The number of coordinator nodes configured for the cluster.
* `coordinator_node_host_memory_gb` - (Optional) (Updatable) The amount of memory in GB, for the cluster's coordinator nodes.
* `coordinator_node_host_ocpu_count` - (Optional) (Updatable) The number of OCPUs configured for the cluster's coordinator nodes.
* `coordinator_node_host_shape` - (Optional) (Updatable) The node shape for the cluster's coordinator nodes.
* `coordinator_node_host_type` - (Optional) The instance type for the cluster's coordinator nodes.
* `data_node_count` - (Required) (Updatable) The number of data nodes to configure for the cluster.
* `data_node_host_bare_metal_shape` - (Optional) The bare metal shape for the cluster's data nodes.
* `data_node_host_memory_gb` - (Required) (Updatable) The amount of memory in GB, to configure per node for the cluster's data nodes.
* `data_node_host_ocpu_count` - (Required) (Updatable) The number of OCPUs to configure for the cluster's data nodes.
* `data_node_host_shape` - (Optional) (Updatable) The node shape for the cluster's data nodes.
* `data_node_host_type` - (Required) TThe instance type for the cluster's data nodes.
* `data_node_storage_gb` - (Required) (Updatable) The amount of storage in GB, to configure per node for the cluster's data nodes.
* `defined_tags` - (Optional) (Updatable) Defined tags for this resource. Each key is predefined and scoped to a namespace. Example: `{"foo-namespace.bar-key": "value"}`
* `display_name` - (Required) (Updatable) The name of the cluster. Avoid entering confidential information.
* `freeform_tags` - (Optional) (Updatable) Simple key-value pair that is applied without any predefined name, type or scope. Exists for cross-compatibility only. Example: `{"bar-key": "value"}` 
* `inbound_cluster_ids` - (Optional) List of inbound clusters that will be queried using cross cluster search
* `load_balancer_config` - (Optional) (Updatable) This config is used to choose the load balancer service and bandwidth for OpenSearch and OpenDashboard load balancers. 
	* `load_balancer_max_bandwidth_in_mbps` - (Optional) (Updatable) Maximum bandwidth (Mbps) of OpenSearch load balancer. Not applicable for network load balancer service.
	* `load_balancer_min_bandwidth_in_mbps` - (Optional) (Updatable) Minimum bandwidth (Mbps) of OpenSearch load balancer. Not applicable for network load balancer service.
	* `load_balancer_service_type` - (Required) (Updatable) Load balancer service for OpenSearch and OpenDashboard load balancer. Default value is LOAD_BALANCER.
* `logging_config` - (Optional) (Updatable) Specifies logging configuration for the given cluster or pipeline
	* `open_search_logging_config` - (Optional) (Updatable) Specifies configured sink clusters for logs
		* `log_retention_days` - (Required) (Updatable) the age of an index after which the index will get deleted by ISM policy
* `maintenance_details` - (Optional) (Updatable) Details for creation of maintenance details
	* `notification_email_ids` - (Optional) (Updatable) The Email IDs given by the customer to get notified about maintenance activities
* `master_node_count` - (Required) (Updatable) The number of master nodes to configure for the cluster.
* `master_node_host_bare_metal_shape` - (Optional) The bare metal shape for the cluster's master nodes.
* `master_node_host_memory_gb` - (Required) (Updatable) The amount of memory in GB, to configure per node for the cluster's master nodes.
* `master_node_host_ocpu_count` - (Required) (Updatable) The number of OCPUs to configure for the cluser's master nodes.
* `master_node_host_shape` - (Optional) (Updatable) The node shape for the cluster's master nodes.
* `master_node_host_type` - (Required) The instance type for the cluster's master nodes.
* `ml_node_count` - (Optional) (Updatable) The number of ML nodes configured for the cluster.
* `ml_node_host_memory_gb` - (Optional) (Updatable) The amount of memory in GB, for the cluster's ML nodes.
* `ml_node_host_ocpu_count` - (Optional) (Updatable) The number of OCPUs configured for the cluster's ML nodes.
* `ml_node_host_shape` - (Optional) (Updatable) The node shape for the cluster's ML nodes.
* `ml_node_host_type` - (Optional) The instance type for the cluster's ML nodes.
* `ml_node_storage_gb` - (Optional) (Updatable) The amount of storage in GB, to configure per node for the cluster's ML nodes.
* `nsg_id` - (Optional) (Updatable) The OCID of the NSG where the private endpoint vnic will be attached. Set this value to an empty string to detach the cluster from the NSG. Set this value to `null` to leave the existing NSG unchanged.
* `opendashboard_node_count` - (Required) (Updatable) The number of OpenSearch Dashboard nodes to configure for the cluster.
* `opendashboard_node_host_memory_gb` - (Required) (Updatable) The amount of memory in GB, to configure for the cluster's OpenSearch Dashboard nodes.
* `opendashboard_node_host_ocpu_count` - (Required) (Updatable) The number of OCPUs to configure for the cluster's OpenSearch Dashboard nodes.
* `opendashboard_node_host_shape` - (Optional) (Updatable) The node shape for the cluster's OpenSearch Dashboard nodes.
* `outbound_cluster_config` - (Optional) (Updatable) This configuration is used for passing request details to connect outbound cluster(s) to the inbound cluster (coordinating cluster) 
	* `is_enabled` - (Required) (Updatable) Flag to indicate whether outbound cluster configuration is enabled
	* `outbound_clusters` - (Required) (Updatable) List of outbound clusters to be connected to the inbound cluster
		* `display_name` - (Required) (Updatable) Name of the Outbound cluster. Avoid entering confidential information.
		* `is_skip_unavailable` - (Optional) (Updatable) Flag to indicate whether to skip the Outbound cluster during cross cluster search, if it is unavailable
		* `mode` - (Optional) (Updatable) Mode for the cross cluster connection
		* `ping_schedule` - (Optional) (Updatable) Sets the time interval between regular application-level ping messages that are sent to try and keep outbound cluster connections alive. If set to -1, application-level ping messages to this outbound cluster are not sent. If unset, application-level ping messages are sent according to the global transport.ping_schedule setting, which defaults to -1 meaning that pings are not sent.
		* `seed_cluster_id` - (Required) (Updatable) OCID of the Outbound cluster
* `remote_reindex_trust_config` - (Optional) (Updatable) Configuration that allows this OpenSearch cluster to trust a remote cluster for reindexing.
	* `remote_sources` - (Required) (Updatable) Remote sources trusted for reindexing. When creating a cluster with this configuration, provide at least one source. When updating a cluster, this list replaces the existing sources. Specify an empty list to remove all remote-reindex trust configuration. Each source must specify exactly one non-empty `ca_bundle_id` or `certificate_id`, not both.
		* `certificate_id` - (Optional) (Updatable) **Deprecated** Alias for `ca_bundle_id`; use `ca_bundle_id` instead. The value must be an OCI Certificates service CA bundle OCID, not a certificate OCID. Existing configurations remain supported during the deprecation period; removal requires a major provider release.
		* `ca_bundle_id` - (Optional) (Updatable) OCID of the Oracle Cloud Infrastructure Certificates service CA bundle containing the trusted CA certificates used to verify the remote cluster's HTTPS certificate. Required when `certificate_id` is not specified.
		* `endpoint` - (Required) (Updatable) HTTPS endpoint of the remote Elasticsearch or OpenSearch cluster. The hostname and port are used to allow remote reindexing. Use a DNS hostname, rather than an IP address, when endpointResolutionIp is specified.
		* `endpoint_resolution_ip` - (Optional) (Updatable) Optional IP address to which the endpoint hostname is resolved from within the OpenSearch cluster. The original hostname remains in the connection URL and is used for TLS verification.
* `reverse_connection_endpoint_customer_ips` - (Optional) (Updatable) The customer IP addresses of the endpoint in customer VCN
* `search_node_count` - (Optional) (Updatable) The number of search nodes configured for the cluster.
* `search_node_host_memory_gb` - (Optional) (Updatable) The amount of memory in GB, for the cluster's search nodes.
* `search_node_host_ocpu_count` - (Optional) (Updatable) The number of OCPUs configured for the cluster's search nodes.
* `search_node_host_shape` - (Optional) (Updatable) The node shape for the cluster's search nodes.
* `search_node_host_type` - (Optional) The instance type for the cluster's search nodes.
* `search_node_storage_gb` - (Optional) (Updatable) The amount of storage in GB, to configure per node for the cluster's search nodes.
* `security_attributes` - (Optional) (Updatable) Security attributes for this resource. Each key is predefined and scoped to a namespace. For more information, see [Resource Tags](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/resourcetags.htm).  Example: `{"Oracle-ZPR": {"MaxEgressCount": {"value": "42", "mode": "enforce"}}}` 
* `security_master_user_auth_details` - (Optional) (Updatable) Details for authenticating the OpenSearch security master user. This object cannot be used with securityMasterUserName or securityMasterUserPasswordHash.
	* `user_details` - (Required) (Updatable) The username and password source details for the security master user.
		* `password_details` - (Required) (Updatable) Base password-source details for the OpenSearch security master user.
			* `plain_password` - (Required when source_type=PLAIN_PASSWORD) (Updatable) The plaintext password for the master user.
			* `source_type` - (Required) (Updatable) The source of the master-user plaintext password.
			* `vault_secret_id` - (Required when source_type=OCI_VAULT_SECRET) (Updatable) The OCID of a Vault secret containing the plaintext master-user password.
		* `username` - (Required) (Updatable) The name of the master user that is used to manage security config.
* `security_master_user_name` - (Optional) (Updatable) The name of the master user that are used to manage security config
* `security_master_user_password_hash` - (Optional) (Updatable) The password hash of the master user that are used to manage security config
* `security_mode` - (Optional) (Updatable) The security mode of the cluster.
* `software_version` - (Required) (Updatable) The version of the software the cluster is running.
* `subnet_compartment_id` - (Required) The OCID for the compartment where the cluster's subnet is located.
* `subnet_id` - (Required) The OCID of the cluster's subnet.
* `system_tags` - (Optional) Usage of system tag keys. These predefined keys are scoped to namespaces. Example: `{"orcl-cloud.free-tier-retained": "true"}`
* `vcn_compartment_id` - (Required) The OCID for the compartment where the cluster's VCN is located.
* `vcn_id` - (Required) The OCID of the cluster's VCN.
* `configure_outbound_cluster_trigger` - (Optional) (Updatable) An optional property when incremented triggers Configure Outbound Cluster. Could be set to any integer value.
* `upgrade_major_version_trigger` - (Optional) An optional property to upgrade the major version of the cluster. This workflow upgrades the cluster without creating a clone. If you want to create a clone and upgrade the clone for testing please use SDK or CLI.


** IMPORTANT **
Any change to a property that does not support update will force the destruction and recreation of the resource with the new property values

## Attributes Reference

The following attributes are exported:

* `availability_domains` - The availability domains to distribute the cluser nodes across.
* `certificate_config` - Custom certificate config for customer provided certs.
	* `cluster_certificate_mode` - Specifies whether the certificate to be used in cluster is managed by OpenSearch or Oracle Cloud Infrastructure Certificates service.
	* `dashboard_certificate_mode` - Specifies whether the certificate to be used in dashboard is managed by OpenSearch or Oracle Cloud Infrastructure Certificates service.
	* `open_search_api_certificate_id` - certificate to be used for OpenSearch cluster api communication
	* `open_search_dashboard_certificate_id` - certificate to be used for OpenSearch dashboard api communication
* `compartment_id` - The OCID of the compartment where the cluster is located.
* `coordinator_node_count` - The number of coordinator nodes configured for the cluster.
* `coordinator_node_host_memory_gb` - The amount of memory in GB, for the cluster's coordinator nodes.
* `coordinator_node_host_ocpu_count` - The number of OCPUs configured for the cluster's coordinator nodes.
* `coordinator_node_host_shape` - The node shape for the cluster's coordinator nodes.
* `coordinator_node_host_type` - The instance type for the cluster's coordinator nodes.
* `data_node_count` - The number of data nodes configured for the cluster.
* `data_node_host_bare_metal_shape` - The bare metal shape for the cluster's data nodes.
* `data_node_host_memory_gb` - The amount of memory in GB, for the cluster's data nodes.
* `data_node_host_ocpu_count` - The number of OCPUs configured for the cluster's data nodes.
* `data_node_host_shape` - The node shape for the cluster's data nodes.
* `data_node_host_type` - The instance type for the cluster's data nodes.
* `data_node_storage_gb` - The amount of storage in GB, to configure per node for the cluster's data nodes.
* `defined_tags` - Defined tags for this resource. Each key is predefined and scoped to a namespace. Example: `{"foo-namespace.bar-key": "value"}`
* `display_name` - The name of the cluster. Avoid entering confidential information.
* `fqdn` - The fully qualified domain name (FQDN) for the cluster's API endpoint.
* `freeform_tags` - Simple key-value pair that is applied without any predefined name, type or scope. Exists for cross-compatibility only. Example: `{"bar-key": "value"}`
* `id` - The OCID of the cluster.
* `inbound_cluster_ids` - List of inbound clusters for which this cluster is an outbound cluster
* `lifecycle_details` - Additional information about the current lifecycle state of the cluster.
* `load_balancer_config` - This config is used to choose the load balancer service and bandwidth for OpenSearch and OpenDashboard load balancers. 
	* `load_balancer_max_bandwidth_in_mbps` - Maximum bandwidth (Mbps) of OpenSearch load balancer. Not applicable for network load balancer service.
	* `load_balancer_min_bandwidth_in_mbps` - Minimum bandwidth (Mbps) of OpenSearch load balancer. Not applicable for network load balancer service.
	* `load_balancer_service_type` - Load balancer service for OpenSearch and OpenDashboard load balancer. Default value is LOAD_BALANCER.
* `logging_config` - Specifies logging configuration for the given cluster or pipeline
	* `open_search_logging_config` - Specifies configured sink clusters for logs
		* `log_retention_days` - the age of an index after which the index will get deleted by ISM policy
* `maintenance_details` - Details for the maintenance activity.
    * `end_time` - End time of the maintenance activity
    * `notification_email_ids` - The Email Ids given the by customer to get notified about maintenance activities
    * `start_time` - Start time of the maintenance activity
    * `state` - State of the maintenance activity
* `master_node_count` - The number of master nodes configured for the cluster.
* `master_node_host_bare_metal_shape` - The bare metal shape for the cluster's master nodes.
* `master_node_host_memory_gb` - The amount of memory in GB, for the cluster's master nodes.
* `master_node_host_ocpu_count` - The number of OCPUs configured for cluster's master nodes.
* `master_node_host_shape` - The node shape for the cluster's master nodes.
* `master_node_host_type` - The instance type for the cluster's master nodes.
* `ml_node_count` - The number of ML nodes configured for the cluster.
* `ml_node_host_memory_gb` - The amount of memory in GB, for the cluster's ML nodes.
* `ml_node_host_ocpu_count` - The number of OCPUs configured for the cluster's ML nodes.
* `ml_node_host_shape` - The node shape for the cluster's ML nodes.
* `ml_node_host_type` - The instance type for the cluster's ML nodes.
* `ml_node_storage_gb` - The amount of storage in GB, to configure per node for the cluster's ML nodes.
* `nsg_id` - The OCID of the NSG where the private endpoint vnic will be attached.
* `opendashboard_fqdn` - The fully qualified domain name (FQDN) for the cluster's OpenSearch Dashboard API endpoint.
* `opendashboard_node_count` - The number of OpenSearch Dashboard nodes configured for the cluster.
* `opendashboard_node_host_memory_gb` - The amount of memory in GB, for the cluster's OpenSearch Dashboard nodes.
* `opendashboard_node_host_ocpu_count` - The amount of memory in GB, for the cluster's OpenSearch Dashboard nodes.
* `opendashboard_node_host_shape` - The node shape for the cluster's OpenSearch Dashboard nodes.
* `opendashboard_private_ip` - The private IP address for the cluster's OpenSearch Dashboard.
* `opensearch_fqdn` - The fully qualified domain name (FQDN) for the cluster's API endpoint.
* `opensearch_private_ip` - The cluster's private IP address.
* `outbound_cluster_config` - This configuration is used for passing request details to connect outbound cluster(s) to the inbound cluster (coordinating cluster) 
    * `is_enabled` - Flag to indicate whether outbound cluster configuration is enabled
    * `outbound_clusters` - List of outbound clusters to be connected to the inbound cluster
        * `display_name` - Name of the Outbound cluster. Avoid entering confidential information.
        * `is_skip_unavailable` - Flag to indicate whether to skip the Outbound cluster during cross cluster search, if it is unavailable
        * `mode` - Mode for the cross cluster connection
        * `ping_schedule` - Sets the time interval between regular application-level ping messages that are sent to try and keep outbound cluster connections alive. If set to -1, application-level ping messages to this outbound cluster are not sent. If unset, application-level ping messages are sent according to the global transport.ping_schedule setting, which defaults to -1 meaning that pings are not sent.
        * `seed_cluster_id` - OCID of the Outbound cluster
* `remote_reindex_trust_config` - Configuration that allows this OpenSearch cluster to trust a remote cluster for reindexing.
    * `remote_sources` - Remote sources trusted for reindexing. When creating a cluster with this configuration, provide at least one source. When updating a cluster, this list replaces the existing sources. Specify an empty list to remove all remote-reindex trust configuration.
        * `certificate_id` - **Deprecated** CA bundle OCID, populated when the resource is configured with this legacy name. Use `ca_bundle_id` instead.
        * `ca_bundle_id` - OCI Certificates service CA bundle OCID, populated when configured with this name or when importing a resource without an existing alias selection.
        * `endpoint` - HTTPS endpoint of the remote Elasticsearch or OpenSearch cluster. The hostname and port are used to allow remote reindexing. Use a DNS hostname, rather than an IP address, when endpointResolutionIp is specified.
        * `endpoint_resolution_ip` - Optional IP address to which the endpoint hostname is resolved from within the OpenSearch cluster. The original hostname remains in the connection URL and is used for TLS verification.
* `reverse_connection_endpoint_customer_ips` - The customer IP addresses of the endpoint in customer VCN
* `reverse_connection_endpoints` - The list of reverse connection endpoints.
    * `customer_ip` - The IP addresses of the endpoint in customer VCN
    * `nat_ip` - The NAT IP addresses of the endpoint in service VCN
* `search_node_count` - The number of search nodes configured for the cluster.
* `search_node_host_memory_gb` - The amount of memory in GB, for the cluster's search nodes.
* `search_node_host_ocpu_count` - The number of OCPUs configured for the cluster's search nodes.
* `search_node_host_shape` - The node shape for the cluster's search nodes.
* `search_node_host_type` - The instance type for the cluster's search nodes.
* `search_node_storage_gb` - The amount of storage in GB, to configure per node for the cluster's search nodes.
* `security_attributes` - Security attributes for this resource. Each key is predefined and scoped to a namespace. For more information, see [Resource Tags](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/resourcetags.htm).  Example: `{"Oracle-ZPR": {"MaxEgressCount": {"value": "42", "mode": "enforce"}}}` 
* `security_master_user_name` - The name of the master user that are used to manage security config
* `security_master_user_password_hash` - The password hash of the master user that are used to manage security config
* `security_saml_config` - SAML policy is optionally used for Opensearch cluster to config SAML authentication
    * `is_enabled` - A flag determine whether SAML is enabled
    * `idp_metadata_content` - The content of identity provider metadata
    * `idp_entity_id` - The unique name for a identity provider entity
    * `opendashboard_url` - The endpoint of opendashboard
    * `admin_backend_role` - The backend role of admins who have all permissions like local master user
    * `subject_key` - The subject key is used to get username from SAML assertion. By default, it is NameID
    * `roles_key` - The roles key is sued to get backend roles from SAML assertion
* `security_mode` - The security mode of the cluster.
* `software_version` - The software version the cluster is running.
* `state` - The current state of the cluster.
* `subnet_compartment_id` - The OCID for the compartment where the cluster's subnet is located.
* `subnet_id` - The OCID of the cluster's subnet.
* `system_tags` - Usage of system tag keys. These predefined keys are scoped to namespaces. Example: `{"orcl-cloud.free-tier-retained": "true"}`
* `time_created` - The amount of time in milliseconds since the cluster was created.
* `time_deleted` - The amount of time in milliseconds since the cluster was updated.
* `time_updated` - The amount of time in milliseconds since the cluster was updated.
* `total_storage_gb` - The size in GB of the cluster's total storage.
* `vcn_compartment_id` - The OCID for the compartment where the cluster's VCN is located.
* `vcn_id` - The OCID of the cluster's VCN.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://registry.terraform.io/providers/oracle/oci/latest/docs/guides/changing_timeouts) for certain operations:
* `create` - (Defaults to 45 minutes), when creating the Opensearch Cluster
* `update` - (Defaults to 45 minutes), when updating the Opensearch Cluster
* `delete` - (Defaults to 45 minutes), when destroying the Opensearch Cluster


## Import

OpensearchClusters can be imported using the `id`, e.g.

```
$ terraform import oci_opensearch_opensearch_cluster.test_opensearch_cluster "id"
```
