---
subcategory: "Dif"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_dif_stacks"
sidebar_current: "docs-oci-datasource-dif-stacks"
description: |-
  Provides the list of Stacks in Oracle Cloud Infrastructure Dif service
---

# Data Source: oci_dif_stacks
This data source provides the list of Stacks in Oracle Cloud Infrastructure Dif service.

Gets a list of Stacks.


## Example Usage

```hcl
data "oci_dif_stacks" "test_stacks" {

	#Optional Either compartment id or stack id must be provided
	compartment_id = var.compartment_id
	display_name = var.stack_display_name
	id = var.stack_id
	state = var.stack_state
}
```

## Argument Reference

The following arguments are supported. Either compartment id or stack id must be provided:

* `compartment_id` - (Optional) The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the compartment in which to list resources.
* `display_name` - (Optional) A filter to return only resources that match the given display name exactly.
* `id` - (Optional) The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the Stack.
* `state` - (Optional) A filter to return only resources that match the given lifecycle state. The state value is case-insensitive.


## Attributes Reference

The following attributes are exported:

* `stack_collection` - The list of stack_collection.

### Stack Reference

The following attributes are exported:

* `adb` - ADB details if adb is included in the services.
	* `admin_password_id` - The Oracle Cloud Infrastructure vault secret [/Content/General/Concepts/identifiers.htm]OCID for admin password.
	* `data_storage_size_in_tbs` - The size, in terabytes, of the data volume that will be created and attached to the database.
	* `db_version` - A valid Oracle Database version for Autonomous Database.
	* `db_workload` - DB Workload to be used with ADB. Accepted values are OLTP, DW.
	* `ecpu` - The compute amount (ECPUs) available to the database.
	* `instance_id` - Id for the adw instance.
	* `is_mtls_connection_required` - Specifies if the Autonomous Database requires mTLS connections.
	* `is_public` - If true then subnetId should not be provided.
	* `subnet_id` - The OCID of the subnet the Autonomous Database is associated with.
	* `tools_public_access` - This is an array of CIDR (classless inter-domain routing) notations for a subnet or VCN OCID (virtual cloud network Oracle Cloud ID). Allowed only when subnetId is provided (private ADB).
	* `external_data_lake` - Details of the bring your own ADB instance.
		* `adb_id` - OCID of the bring your own ADB instance.
* `aidataplatform` - AI Data Platform Details if aidataplatform is included in services.
	* `default_workspace_name` - A default workspace will be created with this name.
	* `instance_id` - Identifier for AIDP instance to be provisioned.
	* `alh_configuration` - Lakehouse Configuration for enabling AI features in AIDP instance.
		* `admin_password_id` - The Oracle Cloud Infrastructure vault secret [/Content/General/Concepts/identifiers.htm]OCID for Lakehouse ADMIN user password.
		* `dif_dependency` - DIF Service Dependency Details.
			* `service_instance_id` - InstanceId of service which is part of the Stack.
			* `service_type` - Supported service name.
* `compartment_id` - The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the compartment.
* `dataflow` - DATAFLOW details if dataflow is included in the services.
	* `connections` - Details for connections to other services from Dataflow.
		* `connection_details` - Details of services to create private endpoint.
			* `dif_dependencies` - List of DIF Service Dependency Details to create private endpoint.
				* `service_instance_id` - InstanceId of service which is part of the Stack.
				* `service_type` - Supported service name.
			* `domain_names` - An array of DNS zone names.
		* `subnet_id` - OCID of the private subnet
	* `driver_shape` - The VM shape for the driver. Sets the driver cores and memory.
	* `driver_shape_config` - This is used to configure the shape of the driver or executor if a flexible shape is used.
		* `memory_in_gbs` - The amount of memory used for the driver or executors.
		* `ocpus` - The total number of OCPUs used for the driver or executors. See here for details.
	* `executor_shape` - The VM shape for the executors. Sets the executor cores and memory.
	* `executor_shape_config` - This is used to configure the shape of the driver or executor if a flexible shape is used.
		* `memory_in_gbs` - The amount of memory used for the driver or executors.
		* `ocpus` - The total number of OCPUs used for the driver or executors. See here for details.
	* `instance_id` - Id for dataflow instance
	* `log_bucket_instance_id` - InstanceId of log bucket created as part of objectstorage service in stack. Used for storing application run logs.
	* `num_executors` - The number of executor VMs requested.
	* `private_endpoint_id` - OCID of the already provisioned dataflow private endpoint.
	* `spark_version` - The Spark version utilized to run the application.
	* `warehouse_bucket_instance_id` - InstanceId of warehouse bucket created as part of objectstorage service in stack. Mandatory for SQL applications.
* `defined_tags` - Defined tags for this resource. Each key is predefined and scoped to a namespace. For more information, see [Resource Tags](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/resourcetags.htm).  Example: `{"Operations.CostCenter": "42"}`
* `display_name` - A user-friendly name. Does not have to be unique, and it's changeable.
* `freeform_tags` - Free-form tags for this resource. Each tag is a simple key-value pair with no predefined name, type, or namespace. For more information, see [Resource Tags](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/resourcetags.htm).  Example: `{"Department": "Finance"}`
* `genai` - GenAI Details if genai is included in services.
	* `base_model` - Name of the base model.
	* `cluster_type` - The dedicated AI cluster type.
	* `endpoints` - List of endpoints to provision for the GENAI cluster.
		* `endpoint_name` - Identifier for each endpoint.
		* `is_content_moderation_enabled` - Helps remove toxic and biased content from responses.
	* `instance_id` - Id for the GenAi instance to be provisioned.
	* `oci_region` - Region on which the cluster end endpoint will be provisioned.
	* `unit_count` - No of replicas of base model to be used for hosting.
* `ggcs` - GGCS details if ggcs is included in the services.
	* `connections` - Connection details to be associated with the Goldengate deployment.
		* `connection_id` - OCID of pre-created Oracle GoldenGate connection.
		* `connection_name` - Name of the connection to be created.
		* `dif_dependencies` - List of Service Dependency Details for connection creation.
			* `service_instance_id` - InstanceId of service which is part of the Stack.
			* `service_type` - Supported service name.
		* `gg_admin_secret_id` - Vault secret OCID containing password that Oracle GoldenGate uses to connect the associated system of the given technology.
	* `instance_id` - Id for the GGCS instance to provision.
	* `ocpu` - The Minimum number of OCPUs to be made available for this Deployment.
	* `ogg_version` - Version of OGG.
	* `password_secret_id` - The OCID of the Secret where the deployment password is stored.
	* `public_subnet_id` - The OCID of a public subnet in the customer tenancy. Can be provided only for public GGCS deployments.
	* `subnet_id` - The OCID of the subnet of the GGCS deployment's private endpoint.
	* `deployment_type` - The type of GGCS Deployment.
* `id` - The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the Stack.
* `lifecycle_details` - A message that describes the current state of the Stack in more detail. For example, can be used to provide actionable information for a resource in the Failed state.
* `notification_email` - email id to which the stack notifications would be sent.
* `objectstorage` - Object Storage Details if object storage is included in services.
	* `auto_tiering` - It sets the auto-tiering status on the bucket.Allowed values are "DISABLED" / "INFREQUENTACCESS"
	* `instance_id` - Id for Object Storage instance to be provisioned.
	* `object_versioning` - Mentions whether the object versioning to be enabled or not,Allowed values are "ENABLED" / "DISABLED"/"SUSPENDED"
	* `storage_tier` - Mentions which storage tier to use for the bucket,Allowed values are "STANDARD" / "ARCHIVE"
	* `external_data_lake` - Details of the bring your own object-storage bucket.
		* `bucket` - Name of the bring your own object-storage bucket.
		* `bucket_id` - OCID of the bring your own object-storage bucket.
* `oke` - OKE Details if oke is included in services.
	* `cluster_id` - OCID of existing OKE cluster.
	* `instance_id` - Unique identifier for an oke instance.
	* `namespace_name` - Kubernetes namespace-name of OKE cluster.
	* `new_oke_details` - Details used to create a new Oracle Kubernetes Engine cluster. When this object is provided, clusterId must not be provided.
		* `cni_type` - CNI type for the OKE cluster.
		* `endpoint_nsg_ids` - NSG OCIDs to associate with the Kubernetes API endpoint.
		* `endpoint_subnet_id` - OCID of the subnet used for the Kubernetes API endpoint. Required when type is ENHANCED_CLUSTER.
		* `ip_families` - IP families for the OKE cluster.
		* `is_endpoint_public_ip_enabled` - Whether a public IP should be enabled for the Kubernetes API endpoint.
		* `kubernetes_version` - Kubernetes version for the OKE cluster.
		* `node_pools` - Node pools to create for the OKE cluster.
			* `boot_volume_size_in_gbs` - Boot volume size in GBs for worker nodes.
			* `image_id` - OCID of the image to use for node pool workers.
			* `initial_virtual_node_labels` - Initial labels that will be added to the Kubernetes Virtual Node object when it registers
				* `key` - Key of InitialVirtualNodeLabel
				* `value` - Value of InitialVirtualNodeLabel
			* `is_virtual_node` - Flag to determine the nodePool Type
			* `kubernetes_version` - Kubernetes version for the OKE node pool.
			* `max_pods_per_node` - Maximum number of pods allowed per worker node.
			* `memory_in_gbs` - Memory in GBs for flexible node shapes.
			* `node_metadata` - Metadata to apply to worker nodes.
			* `node_nsg_ids` - NSG OCIDs to associate with worker nodes.
			* `node_pool_name` - Name of the OKE node pool. Must not exceed 32 characters.
			* `node_shape` - Shape to use for worker nodes in the node pool.
			* `ocpus` - Number of OCPUs for flexible node shapes.
			* `placement_configs` - Placement configuration for worker nodes.
				* `availability_domain` - Availability domain where worker nodes should be placed.
				* `fault_domains` - Fault domains where worker nodes should be placed.
				* `subnet_id` - Worker subnet OCID for this placement.
			* `pod_nsg_ids` - NSG OCIDs to associate with pods.
			* `pod_shape` - Shape of the pods for Virtual Node Pools
			* `pod_subnet_ids` - Pod subnet OCIDs used when the cluster uses VCN-native pod networking.
			* `size` - Number of worker nodes in the node pool.
			* `taints` - Taints will be applied to the Virtual Nodes of this Virtual Node Pool for Kubernetes scheduling.
				* `effect` - Effect of Taint
				* `key` - Key of Taint
				* `value` - Value of Taint
		* `pods_cidr` - CIDR block used for pod IP addresses when applicable.
		* `service_lb_subnet_ids` - Subnet OCIDs used for Kubernetes service load balancers.
		* `services_cidr` - CIDR block used for Kubernetes service IP addresses.
		* `type` - OKE cluster type. If omitted, OKE service defaults may apply.
		* `vcn_id` - OCID of the VCN used for the OKE cluster endpoint, load balancer subnets, worker subnets, and pod subnets.
* `omk` - OMK Details if omk is included in services.
	* `cluster_id` - OCID of cluster assigned to OMK cluster-namespace.
	* `cluster_namespace_id` - OCID of existing OMK cluster-namespace.
	* `instance_id` - Unique identifier for an omk instance.
	* `namespace_name` - Kubernetes namespace-name of OMK cluster-namespace. Required when newOmkDetails is not provided.
	* `new_omk_details` - Details used to create a new OMK cluster namespace. When this object is provided, clusterNamespaceId, clusterId, and namespaceName are not required.
		* `cluster_namespace_profile_version_id` - OCID of the cluster namespace profile version to use for creating the OMK cluster namespace.
		* `namespace_annotations` - Namespace annotations to apply when creating the OMK cluster namespace. Annotation keys must be unique.
			* `key` - Metadata key.
			* `value` - Metadata value.
		* `namespace_labels` - Namespace labels to apply when creating the OMK cluster namespace. Label keys must be unique.
			* `key` - Metadata key.
			* `value` - Metadata value.
* `service_details` - Details of the service onboarded for the data intelligence stack.
	* `additional_details` - Additional details about the provisioned services
		* `assigned_connections` - connections assigned to Golden Gate deployment
			* `connection_id` - OCID of the connection.
			* `connection_name` - Name of the connection.
			* `requested_by` - Specifies who has made this connection.
		* `cluster_id` - OCID of cluster assigned to OMK cluster-namespace.
		* `endpoint_details` - details of all endpoints assigned to cluster
			* `endpoint_id` - OCID of the endpoint.
			* `endpoint_name` - Identifier for each endpoint.
		* `model_id` - OCID of model
		* `model_version` - version of model
		* `namespace` - Kubernetes namespace-name of omk cluster-namespace.
		* `oci_region` - region of cluster
		* `private_endpoint_id` - OCID of model
		* `config_set` - Config Set associated with a provisioned Oracle Cloud Infrastructure Cache Cluster.
			* `managed_by` - Owner of the Config Set lifecycle. Supported values are OCI_DEFAULT, ISPS, and USER.
			* `oci_cache_config_set_id` - OCID of the associated Oracle Cloud Infrastructure Cache Config Set.
		* `enterprise_ai_private_endpoint_id` - OCID of Enterprise AI private endpoint.
		* `helm_releases` - Helm releases deployed to the OKE cluster.
			* `helm_chart_version` - Version of the deployed Helm chart.
			* `release_name` - Name of the Helm release.
		* `kafka_cluster_config_id` - OCID of Cluster Config for the Kafka Cluster
		* `managed_by` - Owner of the lifecycle management.
		* `node_pools` - OKE node pools created for the cluster.
			* `node_pool_id` - OCID of the OKE node pool.
			* `node_pool_name` - Name of the OKE node pool.
			* `type` - Type of node pool created.
		* `project_id` - OCID of Enterprise AI project.
		* `users_attached` - Oracle Cloud Infrastructure Cache Users attached to the Cache Cluster.
			* `instance_id` - DIF Cache User instance identifier.
			* `oci_cache_user_id` - OCID of the attached Oracle Cloud Infrastructure Cache User.
		* `vector_store_id` - Identifier of Enterprise AI vector store. Structured vector stores use OCIDs and unstructured vector stores use vs_* identifiers.
	* `current_artifact_path` - name of the service
	* `display_name` - name of the service
	* `instance_id` - ID for the service instance.
	* `service_id` - ID for the service
	* `service_type` - name of the cloud service
	* `service_url` - url for the service
	* `status` - state of the service
* `services` - List of services to be onboarded for the stack.
* `stack_templates` - List of templates to be onboarded for the stack.
* `state` - The current state of the Stack.
* `system_tags` - System tags for this resource. Each key is predefined and scoped to a namespace.  Example: `{"orcl-cloud.free-tier-retained": "true"}`
* `time_created` - The date and time the Stack was created, in the format defined by [RFC 3339](https://tools.ietf.org/html/rfc3339).  Example: `2016-08-25T21:10:29.600Z`
* `time_updated` - The date and time the Stack was updated, in the format defined by [RFC 3339](https://tools.ietf.org/html/rfc3339).  Example: `2016-08-25T21:10:29.600Z`

* `cache` - Oracle Cloud Infrastructure Cache details if CACHE is included in services.
	* `clusters` - Oracle Cloud Infrastructure Cache Cluster definitions.
		* `cluster_mode` - Oracle Cloud Infrastructure Cache cluster topology mode.
		* `config_set_detail` - Inline Config Set parameter values. Only one of configSetId and configSetDetail can be provided.
			* `config_key` - Oracle Cloud Infrastructure Cache configuration parameter name.
			* `config_value` - Oracle Cloud Infrastructure Cache configuration parameter value.
		* `config_set_id` - Existing Oracle Cloud Infrastructure Cache Config Set OCID. Only one of configSetId and configSetDetail can be provided.
		* `dif_dependencies` - Cache users to attach to this Cluster.
			* `service_instance_id` - InstanceId of service which is part of the Stack.
			* `service_type` - Supported service name.
		* `instance_id` - Identifier for the Oracle Cloud Infrastructure Cache Cluster.
		* `node_count` - Number of nodes per shard or Cluster, depending on clusterMode.
		* `node_memory_in_gbs` - Memory in GB available to each node.
		* `nsg_ids` - Optional network security group OCIDs for the Cluster.
		* `shard_count` - Required for SHARDED Cluster mode and not allowed for NONSHARDED Cluster mode.
		* `software_version` - Oracle Cloud Infrastructure Cache software version.
		* `subnet_id` - OCID of the subnet for Oracle Cloud Infrastructure Cache Cluster nodes.
	* `users` - Stack-scoped Oracle Cloud Infrastructure Cache user definitions.
		* `acl_string` - Redis ACL rules applied to the Cache user.
		* `authentication_mode` - Oracle Cloud Infrastructure Cache user authentication details.
			* `secret_id` - OCID of the Vault secret containing the password for PASSWORD authentication.
			* `type` - Oracle Cloud Infrastructure Cache authentication type.
		* `instance_id` - Identifier for the Cache user. It is used by Cluster difDependencies and can contain up to 255 characters.
		* `status` - Oracle Cloud Infrastructure Cache user status.
* `dataintegration` - DataIntegration Details if DataIntegration is included in services.
	* `instance_id` - Id for the DataIntegration instance to be provisioned.
	* `is_private_network_enabled` - Specifies whether the private network connection is enabled or disabled.
	* `subnet_id` - The OCID of the private subnet.
* `enterpriseai` - Enterprise AI application details if enterpriseai is included in services.
	* `application` - Enterprise AI hosted application configuration.
		* `environment_variables` - Environment variables for the application runtime.
			* `name` - Name of the environment variable.
			* `type` - Type of the environment variable.
			* `value` - Value of the environment variable.
		* `inbound_auth_config` - The client-side inbound authentication configuration for the Hosted Application.
			* `audience` - Audience for IDCS.
			* `domain_url` - Domain URL for IDCS.
			* `scope` - Scope for IDCS.
		* `inbound_networking_config` - The client-side inbound networking configuration for the Hosted Application.
			* `endpoint_mode` - Inbounding from public or private endpoint.
			* `private_endpoint_id` - The OCID of Private Endpoint when endpointMode=Private.
		* `outbound_networking_config` - Outbound networking configuration. customSubnetId and nsgIds are required when networkMode is CUSTOM.
			* `custom_subnet_id` - OCID of customer subnet when networkMode=Custom.
			* `network_mode` - Outbounding to managed internet or customer network.
			* `nsg_ids` - A list of the OCIDs of the network security groups that the private endpoint's VNIC belongs to.
		* `scaling_config` - The auto scaling configuration for the Hosted Application.
			* `max_replica` - Maximum number of replicas allowed. Must be greater than or equal to minReplica.
			* `min_replica` - Minimum number of replicas to keep running. Must be less than or equal to maxReplica.
			* `scaling_type` - Scaling type for application.
			* `target_concurrency_threshold` - Number of simultaneous requests that can be processed by each replica.
			* `target_cpu_threshold` - Scale up if average CPU utilization exceeds this threshold.
			* `target_memory_threshold` - Scale up if average memory utilization exceeds this threshold.
			* `target_rps_threshold` - Requests-per-second per replica of an application.
		* `storage_configs` - Storage bindings to be injected into the application through environment variables.
			* `environment_variable_key` - The key of environment variable to store the database connection.
			* `storage_id` - The OCID of ApplicationStorage.
	* `instance_id` - Identifier for the Enterprise AI application instance to be provisioned.
	* `private_endpoint` - Private endpoint settings for the hosted application.
		* `dns_prefix` - DNS Prefix of the private endpoint FQDN.
		* `is_allow_on_demand` - Flag that allows access to on-demand models using this private endpoint.
		* `nsg_ids` - A list of the OCIDs of the network security groups (NSGs) to add the private endpoint's VNIC to.
		* `resource_type` - The resource type that Generative AI private endpoint can be used for.
		* `subnet_id` - OCID of the customer's subnet where the private endpoint VNIC will reside.
	* `project` - Configuration for Enterprise AI Project.
		* `conversation_config` - Holds configuration related to conversation retention
			* `conversations_retention_in_hours` - Retention period (in hours) for conversations.
			* `responses_retention_in_hours` - Retention period (in hours) for responses.
		* `long_term_memory_config` - Configuration settings for long-term memory behavior.
			* `embedding_model_id` - Identifier for the embedding model to use for long-term memory behavior.
			* `extraction_model_id` - Identifier for the extraction model to use for long-term memory behavior.
		* `short_term_memory_optimization_config` - Configuration settings for short-term memory optimization.
			* `condenser_config_model_id` - Identifier for the condenser model.
	* `vector_store` - Vector store configuration for Enterprise AI projects.
		* `data_source_type` - Defines the data source that the semantic model connects to.
		* `enrichment_connection_id` - Required when dataSourceType is STRUCTURED. Not allowed when dataSourceType is UNSTRUCTURED.
		* `querying_connection_id` - Required when dataSourceType is STRUCTURED. Not allowed when dataSourceType is UNSTRUCTURED.
		* `refresh_schedule` - Optional when dataSourceType is STRUCTURED. Not allowed when dataSourceType is UNSTRUCTURED.
		* `schemas` - Required when dataSourceType is STRUCTURED. Not allowed when dataSourceType is UNSTRUCTURED.
* `managedkafka` - Managed Kafka cluster details if managedkafka is included in the services.
	* `access_subnets` - Subnets where broker/coordinator VNICs will be created.
	* `broker_shape` - Broker shape definition for a Kafka cluster.
		* `node_count` - Number of Kafka broker nodes.
		* `node_shape` - Node(VM) Shape for the Kafka Cluster.
		* `ocpu_count` - Number of OCPUs per node.
		* `storage_size_in_gbs` - Storage size per node (in GB). Optional; default is 50.
	* `coordination_type` - The Kafka metadata management mode (coordinationType).
	* `instance_id` - Identifier for the Kafka cluster to be provisioned. Should be alphanumeric, ≤20 characters, unique per stack.
	* `kafka_version` - Kafka version for the cluster.
	* `super_user_secret_id` - OCID of the secret where the generated superuser password will be stored.
* `opensearch` - OpenSearch cluster details if opensearch is included in services.
	* `dashboard_node` - OpenSearch Dashboard Node configuration.
		* `opendashboard_node_count` - The number of OpenSearch Dashboard nodes to configure for the cluster.
		* `opendashboard_node_host_memory_gb` - The amount of memory in GB, to configure for the cluster's OpenSearch Dashboard nodes.
		* `opendashboard_node_host_ocpu_count` - The number of OCPUs to configure for the cluster's OpenSearch Dashboard nodes.
	* `data_node` - OpenSearch Data Node configuration.
		* `data_node_count` - The number of data nodes to configure for the cluster.
		* `data_node_host_memory_gb` - The amount of memory in GB, to configure per node for the cluster's data nodes.
		* `data_node_host_ocpu_count` - The number of OCPUs to configure for the cluster's data nodes.
		* `data_node_storage_gb` - The amount of storage in GB, to configure per node for the cluster's data nodes.
	* `instance_id` - Identifier for the OpenSearch cluster to be provisioned.
	* `master_node` - OpenSearch Master Node configuration.
		* `master_node_count` - The number of master nodes to configure for the cluster.
		* `master_node_host_memory_gb` - The amount of memory in GB, to configure per node for the cluster's master nodes.
		* `master_node_host_ocpu_count` - The number of OCPUs to configure for the cluser's master nodes.
	* `master_secret_id` - OCID of the secret containing the OpenSearch master user credentials.
	* `subnet_id` - OCID of the subnet where the OpenSearch cluster will be deployed.
	* `version` - OpenSearch version to deploy.
* `postgresql` - PostgreSql DB System details if postgresql is included in the services.
	* `config_id` - OCID of a compatible PostgreSql configuration. Oracle Cloud Infrastructure applies a compatible default configuration when omitted.
	* `credentials` - PostgreSql administrator credentials stored in Oracle Cloud Infrastructure Vault.
		* `secret_id` - OCID of the Oracle Cloud Infrastructure Vault secret containing the administrator password.
		* `secret_version` - Version of the specified Vault secret. The current secret version is used when omitted.
		* `username` - PostgreSql administrator username.
	* `db_version` - PostgreSql version supported by Oracle Cloud Infrastructure in the selected region.
	* `instance_id` - Logical identifier of the PostgreSql DB System within the stack.
	* `instance_memory_size_in_gbs` - Memory in GB allocated to each node. Required for flexible shapes and not allowed for fixed shapes.
	* `instance_ocpu_count` - Number of OCPUs allocated to each node. Required for flexible shapes and not allowed for fixed shapes.
	* `iops` - Storage performance in IOPS. Values of 375000 or greater require at least 16 OCPUs.
	* `network_details` - Network configuration for the PostgreSql DB System.
		* `is_reader_endpoint_enabled` - Enables the reader endpoint. For a single-node DB System, connections are routed to the primary node.
		* `nsg_ids` - Network Security Group OCIDs associated with the DB System.
		* `primary_db_endpoint_private_ip` - Private IPv4 address for the primary read/write endpoint. Oracle Cloud Infrastructure assigns an available address when omitted.
		* `subnet_id` - OCID of the private subnet in which the DB System is created. The subnet must not have IPv6 enabled.
	* `node_count` - Number of database nodes. One node is primary and additional nodes are read replicas.
	* `node_details` - Optional node details. When provided, the number of entries must match nodeCount.
		* `display_name` - Display name of the database node. It must be unique within the DB System.
		* `private_ip` - Private IPv4 address within the selected subnet. Oracle Cloud Infrastructure assigns an available address when omitted.
	* `shape` - Oracle Cloud Infrastructure PostgreSql shape returned by the ListShapes operation in the selected region.

