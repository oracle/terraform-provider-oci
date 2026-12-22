---
subcategory: "Dif"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_dif_stack"
sidebar_current: "docs-oci-resource-dif-stack"
description: |-
  Provides the Stack resource in Oracle Cloud Infrastructure Dif service
---

# oci_dif_stack
This resource provides the Stack resource in Oracle Cloud Infrastructure Dif service.

Creates a Stack.


## Example Usage

```hcl
resource "oci_dif_stack" "test_stack" {
	#Required
	compartment_id = var.compartment_id
	display_name = var.stack_display_name
	services = var.stack_services
	stack_templates = var.stack_stack_templates


	cache {
		#Required
		clusters {
			#Required
			cluster_mode = var.stack_cache_clusters_cluster_mode
			instance_id = oci_core_instance.test_instance.id
			node_count = var.stack_cache_clusters_node_count
			node_memory_in_gbs = var.stack_cache_clusters_node_memory_in_gbs
			software_version = var.stack_cache_clusters_software_version
			subnet_id = oci_core_subnet.test_subnet.id

			#Optional
			config_set_detail {
				#Required
				config_key = var.stack_cache_clusters_config_set_detail_config_key
				config_value = var.stack_cache_clusters_config_set_detail_config_value
			}
			config_set_id = var.stack_cache_config_set_id
			dif_dependencies {
				#Required
				service_instance_id = oci_core_instance.test_instance.id
				service_type = var.stack_cache_clusters_dif_dependencies_service_type
			}
			nsg_ids = var.stack_cache_clusters_nsg_ids
			shard_count = var.stack_cache_clusters_shard_count
		}

		#Optional
		users {
			#Required
			acl_string = var.stack_cache_users_acl_string
			authentication_mode {
				#Required
				type = var.stack_cache_users_authentication_mode_type

				#Optional
				secret_id = oci_vault_secret.test_secret.id
			}
			instance_id = oci_core_instance.test_instance.id

			#Optional
			status = var.stack_cache_users_status
		}
	}


	dataintegration {
		#Required
		instance_id = oci_core_instance.test_instance.id
		is_private_network_enabled = var.stack_dataintegration_is_private_network_enabled

		#Optional
		subnet_id = oci_core_subnet.test_subnet.id
	}


	enterpriseai {
		#Required
		instance_id = oci_core_instance.test_instance.id

		#Optional
		application {
			#Required
			inbound_auth_config {
				#Required
				domain_url = var.stack_enterpriseai_application_inbound_auth_config_domain_url
				scope = var.stack_enterpriseai_application_inbound_auth_config_scope

				#Optional
				audience = var.stack_enterpriseai_application_inbound_auth_config_audience
			}
			inbound_networking_config {
				#Required
				endpoint_mode = var.stack_enterpriseai_application_inbound_networking_config_endpoint_mode

				#Optional
				private_endpoint_id = oci_dataflow_private_endpoint.test_private_endpoint.id
			}
			outbound_networking_config {
				#Required
				network_mode = var.stack_enterpriseai_application_outbound_networking_config_network_mode

				#Optional
				custom_subnet_id = oci_core_subnet.test_subnet.id
				nsg_ids = var.stack_enterpriseai_application_outbound_networking_config_nsg_ids
			}

			#Optional
			environment_variables {
				#Required
				name = var.stack_enterpriseai_application_environment_variables_name
				type = var.stack_enterpriseai_application_environment_variables_type
				value = var.stack_enterpriseai_application_environment_variables_value
			}
			scaling_config {

				#Optional
				max_replica = var.stack_enterpriseai_application_scaling_config_max_replica
				min_replica = var.stack_enterpriseai_application_scaling_config_min_replica
				scaling_type = var.stack_enterpriseai_application_scaling_config_scaling_type
				target_concurrency_threshold = var.stack_enterpriseai_application_scaling_config_target_concurrency_threshold
				target_cpu_threshold = var.stack_enterpriseai_application_scaling_config_target_cpu_threshold
				target_memory_threshold = var.stack_enterpriseai_application_scaling_config_target_memory_threshold
				target_rps_threshold = var.stack_enterpriseai_application_scaling_config_target_rps_threshold
			}
			storage_configs {
				#Required
				environment_variable_key = var.stack_enterpriseai_application_storage_configs_environment_variable_key
				storage_id = var.enterpriseai_storage_id
			}
		}
		private_endpoint {
			#Required
			dns_prefix = var.stack_enterpriseai_private_endpoint_dns_prefix
			subnet_id = oci_core_subnet.test_subnet.id

			#Optional
			is_allow_on_demand = var.stack_enterpriseai_private_endpoint_is_allow_on_demand
			nsg_ids = var.stack_enterpriseai_private_endpoint_nsg_ids
			resource_type = var.stack_enterpriseai_private_endpoint_resource_type
		}
		project {

			#Optional
			conversation_config {

				#Optional
				conversations_retention_in_hours = var.stack_enterpriseai_project_conversation_config_conversations_retention_in_hours
				responses_retention_in_hours = var.stack_enterpriseai_project_conversation_config_responses_retention_in_hours
			}
			long_term_memory_config {
				#Required
				embedding_model_id = oci_ai_document_model.test_model.id
				extraction_model_id = oci_ai_document_model.test_model.id
			}
			short_term_memory_optimization_config {
				#Required
				condenser_config_model_id = oci_ai_document_model.test_model.id
			}
		}
		vector_store {
			#Required
			data_source_type = var.stack_enterpriseai_vector_store_data_source_type

			#Optional
			enrichment_connection_id = oci_database_migration_connection.test_connection.id
			querying_connection_id = oci_database_migration_connection.test_connection.id
			refresh_schedule = var.stack_enterpriseai_vector_store_refresh_schedule
			schemas = var.stack_enterpriseai_vector_store_schemas
		}
	}


	managedkafka {
		#Required
		access_subnets = var.stack_managedkafka_access_subnets
		broker_shape {
			#Required
			node_count = var.stack_managedkafka_broker_shape_node_count
			ocpu_count = var.stack_managedkafka_broker_shape_ocpu_count

			#Optional
			node_shape = var.stack_managedkafka_broker_shape_node_shape
			storage_size_in_gbs = var.stack_managedkafka_broker_shape_storage_size_in_gbs
		}
		coordination_type = var.stack_managedkafka_coordination_type
		instance_id = oci_core_instance.test_instance.id
		kafka_version = var.stack_managedkafka_kafka_version
		super_user_secret_id = oci_vault_secret.test_secret.id
	}


	opensearch {
		#Required
		dashboard_node {
			#Required
			opendashboard_node_count = var.stack_opensearch_dashboard_node_opendashboard_node_count
			opendashboard_node_host_memory_gb = var.stack_opensearch_dashboard_node_opendashboard_node_host_memory_gb
			opendashboard_node_host_ocpu_count = var.stack_opensearch_dashboard_node_opendashboard_node_host_ocpu_count
		}
		data_node {
			#Required
			data_node_count = var.stack_opensearch_data_node_data_node_count
			data_node_host_memory_gb = var.stack_opensearch_data_node_data_node_host_memory_gb
			data_node_host_ocpu_count = var.stack_opensearch_data_node_data_node_host_ocpu_count
			data_node_storage_gb = var.stack_opensearch_data_node_data_node_storage_gb
		}
		instance_id = oci_core_instance.test_instance.id
		master_node {
			#Required
			master_node_count = var.stack_opensearch_master_node_master_node_count
			master_node_host_memory_gb = var.stack_opensearch_master_node_master_node_host_memory_gb
			master_node_host_ocpu_count = var.stack_opensearch_master_node_master_node_host_ocpu_count
		}
		master_secret_id = oci_vault_secret.test_secret.id
		subnet_id = oci_core_subnet.test_subnet.id
		version = var.stack_opensearch_version
	}


	postgresql {
		#Required
		credentials {
			#Required
			secret_id = oci_vault_secret.test_secret.id
			username = var.stack_postgresql_credentials_username

			#Optional
			secret_version = var.stack_postgresql_credentials_secret_version
		}
		db_version = var.stack_postgresql_db_version
		instance_id = oci_core_instance.test_instance.id
		iops = var.stack_postgresql_iops
		network_details {
			#Required
			subnet_id = oci_core_subnet.test_subnet.id

			#Optional
			is_reader_endpoint_enabled = var.stack_postgresql_network_details_is_reader_endpoint_enabled
			nsg_ids = var.stack_postgresql_network_details_nsg_ids
			primary_db_endpoint_private_ip = var.stack_postgresql_network_details_primary_db_endpoint_private_ip
		}
		shape = var.stack_postgresql_shape

		#Optional
		config_id = oci_apm_config_config.test_config.id
		instance_memory_size_in_gbs = var.stack_postgresql_instance_memory_size_in_gbs
		instance_ocpu_count = var.stack_postgresql_instance_ocpu_count
		node_count = var.stack_postgresql_node_count
		node_details {
			#Required
			display_name = var.stack_postgresql_node_details_display_name

			#Optional
			private_ip = var.stack_postgresql_node_details_private_ip
		}
	}


	#Optional
	adb {
		#Required
		admin_password_id = var.stack_admin_password_id
		data_storage_size_in_tbs = var.stack_adb_data_storage_size_in_tbs
		db_version = var.stack_adb_db_version
		db_workload = var.stack_adb_db_workload
		ecpu = var.stack_adb_ecpu
		instance_id = var.stack_adb_instance_id

		#Optional
		is_mtls_connection_required = var.stack_adb_is_mtls_connection_required
		is_public = var.stack_adb_is_public
		subnet_id = oci_core_subnet.test_subnet.id
		tools_public_access = var.stack_adb_tools_public_access

		#Deploy Artifact fields
		artifact_object_storage_path = var.stack_adb_artifact_object_storage_path
		db_credentials {
			user_name = var.stack_adb_db_credentials_user_name
			secret_id = var.stack_adb_db_credentials_secret_id
			user_type = var.stack_adb_db_credentials_user_type
		}
	}
	aidataplatform {
		#Required
		default_workspace_name = oci_dataintegration_workspace.test_workspace.name
		instance_id = oci_core_instance.test_instance.id
	}
	dataflow {
		#Required
		driver_shape = var.stack_dataflow_driver_shape
		executor_shape = var.stack_dataflow_executor_shape
		instance_id = var.stack_dataflow_instance_id
		log_bucket_instance_id = var.stack_objectstorage_instance_id
		num_executors = var.stack_dataflow_num_executors
		spark_version = var.stack_dataflow_spark_version

		#Optional
		connections {
			#Required
			connection_details {

				#Optional
				dif_dependencies {
					#Required
					service_instance_id = var.stack_dependency_instance_id
					service_type = var.stack_dataflow_connections_connection_details_dif_dependencies_service_type
				}
				domain_names = var.stack_dataflow_connections_connection_details_domain_names
			}
			subnet_id = oci_core_subnet.test_subnet.id
		}
		driver_shape_config {
			#Required
			memory_in_gbs = var.stack_dataflow_driver_shape_config_memory_in_gbs
			ocpus = var.stack_dataflow_driver_shape_config_ocpus
		}
		executor_shape_config {
			#Required
			memory_in_gbs = var.stack_dataflow_executor_shape_config_memory_in_gbs
			ocpus = var.stack_dataflow_executor_shape_config_ocpus
		}
		private_endpoint_id = oci_dataflow_private_endpoint.test_private_endpoint.id
		warehouse_bucket_instance_id = var.stack_objectstorage_instance_id

		#Deploy Artifact fields
		execute = var.stack_dataflow_execute
		archive_uri = var.stack_dataflow_archive_uri
	}
	defined_tags = {"Operations.CostCenter"= "42"}
	freeform_tags = {"Department"= "Finance"}
	genai {
		#Required
		base_model = var.stack_genai_base_model
		cluster_type = var.stack_genai_cluster_type
		instance_id = var.stack_genai_instance_id
		oci_region = var.stack_genai_oci_region
		unit_count = var.stack_genai_unit_count

		#Optional
		endpoints {
			#Required
			endpoint_name = var.stack_genai_endpoint_name
			is_content_moderation_enabled = var.stack_genai_endpoints_is_content_moderation_enabled
		}
	}
	ggcs {
		#Required
		instance_id = var.stack_ggcs_instance_id
		ocpu = var.stack_ggcs_ocpu
		password_secret_id = oci_vault_secret.test_secret.id
		subnet_id = oci_core_subnet.test_subnet.id

		#Optional
		connections {
			#Required
			connection_name = oci_golden_gate_connection.test_connection.name

			#Optional
			connection_id = oci_golden_gate_connection.test_connection.id
			dif_dependencies {
				#Required
				service_instance_id = var.stack_dependency_instance_id
				service_type = var.stack_ggcs_connections_dif_dependencies_service_type
			}
			gg_admin_secret_id = oci_vault_secret.test_secret.id
		}
		ogg_version = var.stack_ggcs_ogg_version
		public_subnet_id = oci_core_subnet.test_subnet.id

		#Deploy Artifact fields
		artifact_object_storage_path = var.stack_ggcs_artifact_object_storage_path
		users {
			user_name = var.stack_ggcs_users_user_name
			secret_id = var.stack_ggcs_users_secret_id
			user_type = var.stack_ggcs_users_user_type
			action = var.stack_ggcs_users_action
		}
		sources {
			source_id = var.stack_ggcs_sources_source_id
			action = var.stack_ggcs_sources_action
			should_start_source_operations = var.stack_ggcs_sources_should_start_source_operations
			target_uri = var.stack_ggcs_sources_target_uri
			target_connection_name = var.stack_ggcs_sources_target_connection_name
		}
		targets {
			target_id = var.stack_ggcs_target_id
			action = var.stack_ggcs_action
			should_start_target_operations = var.stack_ggcs_should_start_target_operations
			source_uri = var.stack_ggcs_source_uri
			source_connection_name = var.stack_ggcs_source_connection_name
		}
	}
	notification_email = var.stack_notification_email
	objectstorage {
		#Required
		instance_id = var.stack_objectstorage_instance_id
		object_versioning = var.stack_objectstorage_object_versioning
		storage_tier = var.stack_objectstorage_storage_tier

		#Optional
		auto_tiering = var.stack_objectstorage_auto_tiering
	}
	oke {
		#Required
		cluster_id = oci_containerengine_cluster.test_cluster.id
		instance_id = oci_core_instance.test_instance.id
		namespace_name = var.stack_oke_namespace_name

		#Deploy Artifact fields
		secrets {
			secret_name = var.stack_oke_secrets_secret_name
			template_object_storage_path = var.stack_oke_secrets_template_object_storage_path
			secret_data {
				key = var.stack_oke_secrets_secret_data_key
				secret_id = var.stack_oke_secrets_secret_data_secret_id
			}
		}
		manifest_object_storage_path = var.stack_oke_manifest_object_storage_path
		component_value_overrides {
			component_name = var.stack_oke_component_value_overrides_component_name
			value_overrides = var.stack_oke_component_value_overrides_value_overrides
		}
	}
	omk {
		#Required
		cluster_id = oci_containerengine_cluster.test_cluster.id
		cluster_namespace_id = oci_log_analytics_namespace.test_namespace.id
		instance_id = oci_core_instance.test_instance.id
		namespace_name = var.stack_omk_namespace_name

		#Deploy Artifact fields
		secrets {
			secret_name = var.stack_omk_secrets_secret_name
			template_object_storage_path = var.stack_omk_secrets_template_object_storage_path
			secret_data {
				key = var.stack_omk_secrets_secret_data_key
				secret_id = var.stack_omk_secrets_secret_data_secret_id
			}
		}
		manifest_object_storage_path = var.stack_omk_manifest_object_storage_path
		component_value_overrides {
			component_name = var.stack_omk_component_value_overrides_component_name
			value_overrides = var.stack_omk_component_value_overrides_value_overrides
		}
	}
	subnet_id = var.stack_deploy_artifacts_subnet_id
}
```

## Argument Reference

The following arguments are supported:

* `adb` - (Optional) (Updatable) ADB details if adb is included in the services.
	* `admin_password_id` - (Required) The Oracle Cloud Infrastructure vault secret [/Content/General/Concepts/identifiers.htm]OCID for admin password.
	* `data_storage_size_in_tbs` - (Required) (Updatable) The size, in terabytes, of the data volume that will be created and attached to the database.
	* `db_version` - (Required) (Updatable) A valid Oracle Database version for Autonomous Database.
	* `db_workload` - (Required) DB Workload to be used with ADB. Accepted values are OLTP, DW.
	* `ecpu` - (Required) (Updatable) The compute amount (ECPUs) available to the database.
	* `instance_id` - (Required) Id for the adw instance.
	* `is_mtls_connection_required` - (Optional) (Updatable) Specifies if the Autonomous Database requires mTLS connections.
	* `is_public` - (Optional) If true then subnetId should not be provided.
	* `subnet_id` - (Optional) The OCID of the subnet the Autonomous Database is associated with.
	* `tools_public_access` - (Optional) This is an array of CIDR (classless inter-domain routing) notations for a subnet or VCN OCID (virtual cloud network Oracle Cloud ID). Allowed only when subnetId is provided (private ADB).
    * `artifact_object_storage_path` - (Optional) Object storage path for the artifacts.
	* `db_credentials` - (Optional) DB credential details.
		* `user_name` - (Required) Username for ADB to be created or updated.
		* `secret_id` - (Required) Vault secret OCID containing the corresponding user password.
		* `user_type` - (Required) Type of the user. Allowed values are "ADMIN" or "CUSTOM" or "GGCS".
	* `external_data_lake` - (Optional) Details of the bring your own ADB instance.
		* `adb_id` - (Required) OCID of the bring your own ADB instance.
* `aidataplatform` - (Optional) AI Data Platform Details if aidataplatform is included in services.
	* `default_workspace_name` - (Required) A default workspace will be created with this name.
	* `instance_id` - (Required) Identifier for AIDP instance to be provisioned.
	* `alh_configuration` - (Optional) Lakehouse Configuration for enabling AI features in AIDP instance.
		* `admin_password_id` - (Required) The Oracle Cloud Infrastructure vault secret [/Content/General/Concepts/identifiers.htm]OCID for Lakehouse ADMIN user password.
		* `dif_dependency` - (Optional) DIF Service Dependency Details.
			* `service_instance_id` - (Required) InstanceId of service which is part of the Stack.
			* `service_type` - (Required) Supported service name.
	* `manifest_object_storage_path` - (Optional) Object Storage path to the AIDP deployment manifest.
	* `workspaces` - (Optional) Workspaces to create or update during artifact deployment.
		* `name` - (Required) name.
		* `action` - (Required) action.
		* `env_configs_object_storage_path` - (Optional) env configs object storage path.
		* `workspace_details` - (Optional) workspace details.
			* `default_catalog_name` - (Optional) default catalog name.
			* `network` - (Optional) network.
				* `subnet_id` - (Optional) subnet id.
				* `nsg_ids` - (Optional) nsg ids.
				* `scan_details` - (Optional) scan details.
					* `fqdn` - (Required) fqdn.
					* `port` - (Required) port.
	* `catalogs` - (Optional) Catalogs to configure during artifact deployment.
		* `catalog_name` - (Required) catalog name.
		* `action` - (Required) action.
		* `catalog_type` - (Optional) catalog type.
		* `source_type` - (Optional) source type.
		* `connection_details` - (Optional) connection details.
			* `connection_properties` - (Required) connection properties.
				* `db_connection_profile` - (Optional) db connection profile.
				* `db_user_name` - (Optional) db user name.
				* `db_password_secret_id` - (Optional) db password secret id. Sensitive value.
				* `private_workspace_name` - (Optional) private workspace name.
			* `dif_dependency` - (Optional) dif dependency.
				* `service_type` - (Required) service type.
				* `service_instance_id` - (Required) service instance id.

* `compartment_id` - (Required) (Updatable) The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the compartment to create the Stack in.
* `dataflow` - (Optional) (Updatable) DATAFLOW details if dataflow is included in the services.
	* `connections` - (Optional) (Updatable) Details for connections to other services from Dataflow.
		* `connection_details` - (Required) (Updatable) Details of services to create private endpoint.
			* `dif_dependencies` - (Optional) (Updatable) List of DIF Service Dependency Details to create private endpoint.
				* `service_instance_id` - (Required) (Updatable) InstanceId of service which is part of the Stack.
				* `service_type` - (Required) (Updatable) Supported service name.
			* `domain_names` - (Optional) (Updatable) An array of DNS zone names.
		* `subnet_id` - (Required) OCID of the private subnet
	* `driver_shape` - (Required) (Updatable) The VM shape for the driver. Sets the driver cores and memory.
	* `driver_shape_config` - (Optional) (Updatable) This is used to configure the shape of the driver or executor if a flexible shape is used.
		* `memory_in_gbs` - (Required) (Updatable) The amount of memory used for the driver or executors.
		* `ocpus` - (Required) (Updatable) The total number of OCPUs used for the driver or executors. See here for details.
	* `executor_shape` - (Required) (Updatable) The VM shape for the executors. Sets the executor cores and memory.
	* `executor_shape_config` - (Optional) (Updatable) This is used to configure the shape of the driver or executor if a flexible shape is used.
		* `memory_in_gbs` - (Required) (Updatable) The amount of memory used for the driver or executors.
		* `ocpus` - (Required) (Updatable) The total number of OCPUs used for the driver or executors. See here for details.
	* `instance_id` - (Required) Id for dataflow instance
	* `log_bucket_instance_id` - (Required) (Updatable) InstanceId of log bucket created as part of objectstorage service in stack. Used for storing application run logs.
	* `num_executors` - (Required) (Updatable) The number of executor VMs requested.
	* `private_endpoint_id` - (Optional) (Updatable) OCID of the already provisioned dataflow private endpoint.
	* `spark_version` - (Required) (Updatable) The Spark version utilized to run the application.
	* `warehouse_bucket_instance_id` - (Optional) (Updatable) InstanceId of warehouse bucket created as part of objectstorage service in stack. Mandatory for SQL applications.
    * `execute` - (Optional) Contains the main file (py/jar) along with parameters & configuration to be passed to the DataFlow run.
    * `archive_uri` - (Optional) Contains the archive from object storage bucket which can be added as dependency to data flow application.
* `defined_tags` - (Optional) (Updatable) Defined tags for this resource. Each key is predefined and scoped to a namespace. For more information, see [Resource Tags](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/resourcetags.htm).  Example: `{"Operations.CostCenter": "42"}`
* `display_name` - (Required) A user-friendly name. Should be unique per compartment. Avoid entering confidential information.
* `freeform_tags` - (Optional) (Updatable) Free-form tags for this resource. Each tag is a simple key-value pair with no predefined name, type, or namespace. For more information, see [Resource Tags](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/resourcetags.htm).  Example: `{"Department": "Finance"}`
* `genai` - (Optional) (Updatable) GenAi Details if genai is included in services.
	* `base_model` - (Required) Name of the base model.
	* `cluster_type` - (Required) The dedicated AI cluster type.
	* `endpoints` - (Optional) (Updatable) List of endpoints to provision for the GENAI cluster.
		* `endpoint_name` - (Required) (Updatable) Identifier for each endpoint.
		* `is_content_moderation_enabled` - (Required) (Updatable) Helps remove toxic and biased content from responses.
	* `instance_id` - (Required) (Updatable) Id for the GenAi instance to be provisioned.
	* `oci_region` - (Required) Region on which the cluster end endpoint will be provisioned.
	* `unit_count` - (Required) (Updatable) No of replicas of base model to be used for hosting.
* `ggcs` - (Optional) (Updatable) GGCS details if ggcs is included in the services.
	* `connections` - (Optional) (Updatable) Connection details to be associated with the Goldengate deployment.
		* `connection_id` - (Optional) (Updatable) OCID of pre-created Oracle GoldenGate connection.
		* `connection_name` - (Required) (Updatable) Name of the connection to be created.
		* `dif_dependencies` - (Optional) (Updatable) List of Service Dependency Details for connection creation.
			* `service_instance_id` - (Required) (Updatable) InstanceId of service which is part of the Stack.
			* `service_type` - (Required) (Updatable) Supported service name.
		* `gg_admin_secret_id` - (Optional) (Updatable) Vault secret OCID containing password that Oracle GoldenGate uses to connect the associated system of the given technology.
	* `instance_id` - (Required) Id for the GGCS instance to provision.
	* `ocpu` - (Required) (Updatable) The Minimum number of OCPUs to be made available for this Deployment.
	* `ogg_version` - (Optional) Version of OGG.
	* `password_secret_id` - (Required) The OCID of the Secret where the deployment password is stored.
	* `public_subnet_id` - (Optional) (Updatable) The OCID of a public subnet in the customer tenancy. Can be provided only for public GGCS deployments.
	* `subnet_id` - (Required) The OCID of the subnet of the GGCS deployment's private endpoint.
    * `artifact_object_storage_path` - (Optional) Object storage root path containing GGCS artifacts.
    * `users` - (Optional) Ggcs user details to be created or updated.
      * `user_name` - (Required) username for the user.
	  * `secret_id` - (Required) Vault OCID containing password for existing or new user.
	  * `user_type` - (Required) Type of GoldenGate user. Allowed values are "OPERATOR".
	  * `action` - (Required) Action to be done over the user. Allowed values are "CREATE" or "UPDATE".
    * `sources` - (Optional) Source Detail to configure existing or new datasource.
      * `source_id` - (Required) Ggcs source artifact id.
	  * `action` - (Required) Action to be done over the user. Allowed values are "CREATE" or "UPDATE".
	  * `should_start_source_operations` - (Required) Boolean value that determines source operations should start or not.
	  * `target_uri` - (Optional) Target uri for the GoldenGate deployment where distribution path needs to be configured.
      * `target_connection_name` - (Optional) Name of assigned connection for the source.
    * `targets` - (Optional) Target Detail to configure existing or new datasource.
      * `target_id` - (Required) GGCS target artifact id.
	  * `action` - (Required) Action to be done over the user. Allowed values are "CREATE" or "UPDATE".
	  * `should_start_target_operations` - (Required) Boolean value that determines target operations should start or not.
	  * `source_uri` - (Optional) Source uri for the GoldenGate deployment from where the collector path needs to be configured.
      * `source_connection_name` - (Optional) Name of assigned connection for the target.
	* `deployment_type` - (Optional) The type of GGCS Deployment.
* `notification_email` - (Optional) email id to which the stack notifications would be sent.
* `objectstorage` - (Optional) (Updatable) Object Storage Details if object storage is included in services.
	* `auto_tiering` - (Optional) (Updatable) It sets the auto-tiering status on the bucket.Allowed values are "DISABLED" / "INFREQUENTACCESS"
	* `instance_id` - (Required) (Updatable) Id for Object Storage instance to be provisioned.
	* `object_versioning` - (Required) (Updatable) Mentions whether the object versioning to be enabled or not,Allowed values are "ENABLED" / "DISABLED"/"SUSPENDED"
	* `storage_tier` - (Required) Mentions which storage tier to use for the bucket,Allowed values are "STANDARD" / "ARCHIVE"
	* `external_data_lake` - (Optional) Details of the bring your own object-storage bucket.
		* `bucket` - (Required) Name of the bring your own object-storage bucket.
		* `bucket_id` - (Required) OCID of the bring your own object-storage bucket.
* `oke` - (Optional) OKE Details if oke is included in services.
	* `cluster_id` - (Optional) OCID of existing OKE cluster. Required when new_oke_details is not provided.
	* `instance_id` - (Required) Unique identifier for an oke instance.
	* `namespace_name` - (Required) Kubernetes namespace-name of OKE cluster.
	* `secrets` - (Optional) List of kubernetes secrets to create or update in the namespace-name of the target cluster. Each entry source secret values from OCI vault.
		* `secret_name` - (Required) Name of the kubernetes secret of max length 63 and contain only lowercase alphanumeric characters or '-' and start and end with an alphabetic character.
		* `template_object_storage_path` - (Optional) Object storage path for the secret template to be used for creating secret otherwise it will be created with default template.
		* `secret_data` - (Required) List of kubernetes secret data.
			* `key` - (Required) Data key in the kubernetes secret.
			* `secret_id` - (Required) OCID of the Oci vault secret that provides the value for this key. The latest active secret version is used at deploy time unless otherwise configured.
	* `manifest_object_storage_path` - (Optional) Object storage path for the deployment manifest.
	* `component_value_overrides` - (Optional) Component overrides for stack specific parameters applied during artifact template rendering.
		* `component_name` - (Required)  Logical name of the grouping independently deployable kubernetes resource artifacts for the current deployment.
		* `value_overrides` - (Required) Free-form value overrides for the component. Each tag is a simple key-value pair with no predefined name, type, or namespace.
			Used for overriding the values in value.yaml artifact of the component.
			Example: `{"WORKER_THREADS": "8"}`
	* `new_oke_details` - (Optional) (Updatable) Details used to create a new Oracle Kubernetes Engine cluster. When this object is provided, clusterId must not be provided.
		* `cni_type` - (Optional) CNI type for the OKE cluster.
		* `endpoint_nsg_ids` - (Optional) (Updatable) NSG OCIDs to associate with the Kubernetes API endpoint.
		* `endpoint_subnet_id` - (Optional) OCID of the subnet used for the Kubernetes API endpoint. Required when type is ENHANCED_CLUSTER.
		* `ip_families` - (Optional) IP families for the OKE cluster.
		* `is_endpoint_public_ip_enabled` - (Optional) (Updatable) Whether a public IP should be enabled for the Kubernetes API endpoint.
		* `kubernetes_version` - (Required) (Updatable) Kubernetes version for the OKE cluster.
		* `node_pools` - (Optional) (Updatable) Node pools to create for the OKE cluster.
			* `boot_volume_size_in_gbs` - (Optional) (Updatable) Boot volume size in GBs for worker nodes.
			* `image_id` - (Optional) (Updatable) OCID of the image to use for node pool workers.
			* `initial_virtual_node_labels` - (Optional) (Updatable) Initial labels that will be added to the Kubernetes Virtual Node object when it registers
				* `key` - (Optional) (Updatable) Key of InitialVirtualNodeLabel
				* `value` - (Optional) (Updatable) Value of InitialVirtualNodeLabel
			* `is_virtual_node` - (Required) (Updatable) Flag to determine the nodePool Type
			* `kubernetes_version` - (Optional) (Updatable) Kubernetes version for the OKE node pool.
			* `max_pods_per_node` - (Optional) (Updatable) Maximum number of pods allowed per worker node.
			* `memory_in_gbs` - (Optional) (Updatable) Memory in GBs for flexible node shapes.
			* `node_metadata` - (Optional) (Updatable) Metadata to apply to worker nodes.
			* `node_nsg_ids` - (Optional) (Updatable) NSG OCIDs to associate with worker nodes.
			* `node_pool_name` - (Required) (Updatable) Name of the OKE node pool. Must not exceed 32 characters.
			* `node_shape` - (Optional) (Updatable) Shape to use for worker nodes in the node pool.
			* `ocpus` - (Optional) (Updatable) Number of OCPUs for flexible node shapes.
			* `placement_configs` - (Required) (Updatable) Placement configuration for worker nodes.
				* `availability_domain` - (Required) (Updatable) Availability domain where worker nodes should be placed.
				* `fault_domains` - (Optional) (Updatable) Fault domains where worker nodes should be placed.
				* `subnet_id` - (Required) (Updatable) Worker subnet OCID for this placement.
			* `pod_nsg_ids` - (Optional) (Updatable) NSG OCIDs to associate with pods.
			* `pod_shape` - (Optional) (Updatable) Shape of the pods for Virtual Node Pools
			* `pod_subnet_ids` - (Optional) (Updatable) Pod subnet OCIDs used when the cluster uses VCN-native pod networking.
			* `size` - (Required) (Updatable) Number of worker nodes in the node pool.
			* `taints` - (Optional) (Updatable) Taints will be applied to the Virtual Nodes of this Virtual Node Pool for Kubernetes scheduling.
				* `effect` - (Optional) (Updatable) Effect of Taint
				* `key` - (Optional) (Updatable) Key of Taint
				* `value` - (Optional) (Updatable) Value of Taint
		* `pods_cidr` - (Optional) CIDR block used for pod IP addresses when applicable.
		* `service_lb_subnet_ids` - (Optional) Subnet OCIDs used for Kubernetes service load balancers.
		* `services_cidr` - (Optional) CIDR block used for Kubernetes service IP addresses.
		* `type` - (Optional) OKE cluster type. If omitted, OKE service defaults may apply.
		* `vcn_id` - (Required) OCID of the VCN used for the OKE cluster endpoint, load balancer subnets, worker subnets, and pod subnets.
	* `action` - (Optional) Helm deployment action (`CREATE` or `DELETE`). Required when `helm_chart_details` is provided; omit both for a non-Helm deployment.
	* `helm_chart_details` - (Optional) Independent Helm releases. Required when `action` is provided. Release names must be unique.
		* `release_name` - (Required) Helm release name; matches `component_value_overrides.component_name` when overrides are used.
		* `image_url` - (Optional) Version-pinned OCI Registry chart reference. Required for `CREATE`, for example `oci://phx.ocir.io/namespace/repository/chart:1.0.0`.

* `omk` - (Optional) OMK Details if omk is included in services.
	* `cluster_id` - (Optional) OCID of cluster assigned to OMK cluster-namespace. Required when new_omk_details is not provided.
	* `cluster_namespace_id` - (Optional) OCID of existing OMK cluster-namespace. Required when new_omk_details is not provided.
	* `instance_id` - (Required) Unique identifier for an omk instance.
	* `namespace_name` - (Optional) Kubernetes namespace-name of OMK cluster-namespace. Required when new_omk_details is not provided.
	* `secrets` - (Optional) List of kubernetes secrets to create or update in the namespace-name of target cluster-namespace. Each entry source secret values from OCI vault.
		* `secret_name` - (Required) Name of the kubernetes secret of max length 63 and contain only lowercase alphanumeric characters or '-' and start and end with an alphabetic character.
		* `template_object_storage_path` - (Optional) Object storage path for the secret template to be used for creating secret otherwise it will be created with default template.
		* `secret_data` - (Required) List of kubernetes secret data.
			* `key` - (Required) Data key in the kubernetes secret.
			* `secret_id` - (Required) OCID of the Oci vault secret that provides the value for this key. The latest active secret version is used at deploy time unless otherwise configured.
	* `manifest_object_storage_path` - (Optional) Object storage path for the deployment manifest.
	* `component_value_overrides` - (Optional) Component overrides for stack specific parameters applied during artifact template rendering.
		* `component_name` - (Required)  Logical name of the grouping independently deployable kubernetes resource artifacts for the current deployment.
		* `value_overrides` - (Required) Free-form value overrides for the component. Each tag is a simple key-value pair with no predefined name, type, or namespace.
			Used for overriding the values in value.yaml artifact of the component.
			Example: `{"WORKER_THREADS": "8"}`
	* `new_omk_details` - (Optional) (Updatable) Details used to create a new OMK cluster namespace. When this object is provided, clusterNamespaceId, clusterId, and namespaceName are not required.
		* `cluster_namespace_profile_version_id` - (Required) (Updatable) OCID of the cluster namespace profile version to use for creating the OMK cluster namespace.
		* `namespace_annotations` - (Required) (Updatable) Namespace annotations to apply when creating the OMK cluster namespace. Annotation keys must be unique.
			* `key` - (Required) (Updatable) Metadata key.
			* `value` - (Required) (Updatable) Metadata value.
		* `namespace_labels` - (Optional) (Updatable) Namespace labels to apply when creating the OMK cluster namespace. Label keys must be unique.
			* `key` - (Required) (Updatable) Metadata key.
			* `value` - (Required) (Updatable) Metadata value.
* `services` - (Required) (Updatable) List of services to be onboarded for the stack.
* `stack_templates` - (Required) (Updatable) List of templates to be onboarded for the stack.
* `subnet_id` - (Optional) (Updatable) Subnet id for the Private Endpoint creation for artifact deployment.
* `add_service_trigger` - (Optional) (Updatable) An optional property when incremented triggers Add Service. Could be set to any integer value.
* `deploy_artifacts_trigger` - (Optional) (Updatable) An optional property when incremented triggers Deploy Artifacts. Could be set to any integer value.


** IMPORTANT **
- Any change to a property that does not support update will force the destruction and recreation of the resource with the new property values.
- Single-operation per apply: exactly one of the following is allowed in a single terraform apply:
  - Add service (increase add_service_trigger)
  - Deploy artifacts (increase deploy_artifacts_trigger)
  - Change compartment (update compartment_id)
  - Standard update (all other updatable fields such as tags, service block parameters, etc.)
  Mixing any two or more in the same plan/apply is not allowed and will result in a provider error. Split your changes across separate applies.
- Additions to services/templates or service blocks require increasing add_service_trigger. Deletions are not permitted.* `cache` - (Optional) (Updatable) Oracle Cloud Infrastructure Cache details if CACHE is included in services.
	* `clusters` - (Required) (Updatable) Oracle Cloud Infrastructure Cache Cluster definitions.
		* `cluster_mode` - (Required) Oracle Cloud Infrastructure Cache cluster topology mode.
		* `config_set_detail` - (Optional) (Updatable) Inline Config Set parameter values. Only one of configSetId and configSetDetail can be provided.
			* `config_key` - (Required) (Updatable) Oracle Cloud Infrastructure Cache configuration parameter name.
			* `config_value` - (Required) (Updatable) Oracle Cloud Infrastructure Cache configuration parameter value.
		* `config_set_id` - (Optional) (Updatable) Existing Oracle Cloud Infrastructure Cache Config Set OCID. Only one of configSetId and configSetDetail can be provided.
		* `dif_dependencies` - (Optional) (Updatable) Cache users to attach to this Cluster.
			* `service_instance_id` - (Required) (Updatable) InstanceId of service which is part of the Stack.
			* `service_type` - (Required) (Updatable) Supported service name.
		* `instance_id` - (Required) (Updatable) Identifier for the Oracle Cloud Infrastructure Cache Cluster.
		* `node_count` - (Required) (Updatable) Number of nodes per shard or Cluster, depending on clusterMode.
		* `node_memory_in_gbs` - (Required) (Updatable) Memory in GB available to each node.
		* `nsg_ids` - (Optional) (Updatable) Optional network security group OCIDs for the Cluster.
		* `shard_count` - (Optional) (Updatable) Required for SHARDED Cluster mode and not allowed for NONSHARDED Cluster mode.
		* `software_version` - (Required) (Updatable) Oracle Cloud Infrastructure Cache software version.
		* `subnet_id` - (Required) OCID of the subnet for Oracle Cloud Infrastructure Cache Cluster nodes.
	* `users` - (Optional) (Updatable) Stack-scoped Oracle Cloud Infrastructure Cache user definitions.
		* `acl_string` - (Required) (Updatable) Redis ACL rules applied to the Cache user.
		* `authentication_mode` - (Required) (Updatable) Oracle Cloud Infrastructure Cache user authentication details.
			* `secret_id` - (Optional) (Updatable) OCID of the Vault secret containing the password for PASSWORD authentication.
			* `type` - (Required) (Updatable) Oracle Cloud Infrastructure Cache authentication type.
		* `instance_id` - (Required) (Updatable) Identifier for the Cache user. It is used by Cluster difDependencies and can contain up to 255 characters.
		* `status` - (Optional) (Updatable) Oracle Cloud Infrastructure Cache user status.
* `dataintegration` - (Optional) DataIntegration Details if DataIntegration is included in services.
	* `instance_id` - (Required) Id for the DataIntegration instance to be provisioned. Keep this identifier unchanged for an existing instance.
	* `is_private_network_enabled` - (Required) Specifies whether the private network connection is enabled or disabled.
	* `subnet_id` - (Optional) The OCID of the private subnet.
	* `import_request` - (Optional) Data Integration applications or projects to import.
		* `identifier` - (Required) identifier.
		* `object_type` - (Required) object type.
		* `bucket_name` - (Required) bucket name.
		* `file_name` - (Required) file name.
		* `import_conflict_resolution` - (Optional) import conflict resolution.
			* `import_conflict_resolution_type` - (Required) import conflict resolution type.
			* `duplicate_prefix` - (Optional) duplicate prefix.
			* `duplicate_suffix` - (Optional) duplicate suffix.
		* `are_data_asset_references_included` - (Optional) are data asset references included.
		* `backup_bucket_id` - (Optional) backup bucket id.
	* `update_task_schedules` - (Optional) Schedule updates for imported applications.
		* `identifier` - (Required) identifier.
		* `task_schedule_identifier` - (Required) task schedule identifier.
		* `params` - (Required) params.
			* `param_name` - (Required) param name.
			* `param_value` - (Optional) param value.
			* `dif_dependency` - (Optional) dif dependency.
				* `service_type` - (Required) service type.
				* `service_instance_id` - (Required) service instance id.
	* `data_assets` - (Optional) Data assets and their connections to configure.
		* `adb` - (Optional) adb.
			* `identifier` - (Optional) identifier.
			* `type` - (Optional) type.
			* `wallet_id` - (Optional) wallet id.
			* `wallet_password_id` - (Optional) wallet password id. Sensitive value.
			* `default_connection` - (Optional) default connection.
			* `connections` - (Optional) connections.
				* `connection_identifier` - (Optional) connection identifier.
				* `username` - (Optional) username.
				* `password_id` - (Optional) password id. Sensitive value.
				* `tns_alias` - (Optional) tns alias.
			* `dif_dependencies` - (Optional) dif dependencies.
				* `service_type` - (Required) service type.
				* `service_instance_id` - (Optional) service instance id.
				* `service_id` - (Optional) service id.
		* `objectstorage` - (Optional) objectstorage.
			* `identifier` - (Optional) identifier.
			* `connection_identifier` - (Optional) connection identifier.

* `enterpriseai` - (Optional) (Updatable) Enterprise AI details if enterpriseai is included in services.
	* `application` - (Optional) (Updatable) Enterprise AI hosted application configuration.
		* `environment_variables` - (Optional) (Updatable) Environment variables for the application runtime.
			* `name` - (Required) (Updatable) Name of the environment variable.
			* `type` - (Required) (Updatable) Type of the environment variable.
			* `value` - (Required) (Updatable) Value of the environment variable.
		* `inbound_auth_config` - (Required) (Updatable) The client-side inbound authentication configuration for the Hosted Application.
			* `audience` - (Optional) (Updatable) Audience for IDCS.
			* `domain_url` - (Required) (Updatable) Domain URL for IDCS.
			* `scope` - (Required) (Updatable) Scope for IDCS.
		* `inbound_networking_config` - (Required) (Updatable) The client-side inbound networking configuration for the Hosted Application.
			* `endpoint_mode` - (Required) (Updatable) Inbounding from public or private endpoint.
			* `private_endpoint_id` - (Optional) (Updatable) The OCID of Private Endpoint when endpointMode=Private.
		* `outbound_networking_config` - (Required) (Updatable) Outbound networking configuration. customSubnetId and nsgIds are required when networkMode is CUSTOM.
			* `custom_subnet_id` - (Optional) (Updatable) OCID of customer subnet when networkMode=Custom.
			* `network_mode` - (Required) (Updatable) Outbounding to managed internet or customer network.
			* `nsg_ids` - (Optional) (Updatable) A list of the OCIDs of the network security groups that the private endpoint's VNIC belongs to.
		* `scaling_config` - (Optional) (Updatable) The auto scaling configuration for the Hosted Application.
			* `max_replica` - (Optional) (Updatable) Maximum number of replicas allowed. Must be greater than or equal to minReplica.
			* `min_replica` - (Optional) (Updatable) Minimum number of replicas to keep running. Must be less than or equal to maxReplica.
			* `scaling_type` - (Optional) (Updatable) Scaling type for application.
			* `target_concurrency_threshold` - (Optional) (Updatable) Number of simultaneous requests that can be processed by each replica.
			* `target_cpu_threshold` - (Optional) (Updatable) Scale up if average CPU utilization exceeds this threshold.
			* `target_memory_threshold` - (Optional) (Updatable) Scale up if average memory utilization exceeds this threshold.
			* `target_rps_threshold` - (Optional) (Updatable) Requests-per-second per replica of an application.
		* `storage_configs` - (Optional) (Updatable) Storage bindings to be injected into the application through environment variables.
			* `environment_variable_key` - (Required) (Updatable) The key of environment variable to store the database connection.
			* `storage_id` - (Required) (Updatable) The OCID of ApplicationStorage.
	* `instance_id` - (Required) Identifier for the Enterprise AI application instance to be provisioned. Keep this identifier unchanged for an existing instance.
	* `private_endpoint` - (Optional) (Updatable) Private endpoint settings for the hosted application.
		* `dns_prefix` - (Required) (Updatable) DNS Prefix of the private endpoint FQDN.
		* `is_allow_on_demand` - (Optional) (Updatable) Flag that allows access to on-demand models using this private endpoint.
		* `nsg_ids` - (Optional) (Updatable) A list of the OCIDs of the network security groups (NSGs) to add the private endpoint's VNIC to.
		* `resource_type` - (Optional) The resource type for the Generative AI private endpoint. Immutable after the private endpoint exists.
		* `subnet_id` - (Required) OCID of the customer's subnet where the private endpoint VNIC resides. Immutable after the private endpoint exists.
	* `project` - (Optional) (Updatable) Configuration for Enterprise AI Project.
		* `conversation_config` - (Optional) (Updatable) Holds configuration related to conversation retention
			* `conversations_retention_in_hours` - (Optional) (Updatable) Retention period (in hours) for conversations.
			* `responses_retention_in_hours` - (Optional) (Updatable) Retention period (in hours) for responses.
		* `long_term_memory_config` - (Optional) (Updatable) Configuration settings for long-term memory behavior.
			* `embedding_model_id` - (Required) (Updatable) Identifier for the embedding model to use for long-term memory behavior.
			* `extraction_model_id` - (Required) (Updatable) Identifier for the extraction model to use for long-term memory behavior.
		* `short_term_memory_optimization_config` - (Optional) (Updatable) Configuration settings for short-term memory optimization.
			* `condenser_config_model_id` - (Required) (Updatable) Identifier for the condenser model.
	* `vector_store` - (Optional) (Updatable) Vector store configuration for Enterprise AI projects.
		* `data_source_type` - (Required) (Updatable) Defines the data source that the semantic model connects to.
		* `enrichment_connection_id` - (Optional) (Updatable) Required when dataSourceType is STRUCTURED. Not allowed when dataSourceType is UNSTRUCTURED.
		* `querying_connection_id` - (Optional) (Updatable) Required when dataSourceType is STRUCTURED. Not allowed when dataSourceType is UNSTRUCTURED.
		* `refresh_schedule` - (Optional) (Updatable) Optional when dataSourceType is STRUCTURED. Not allowed when dataSourceType is UNSTRUCTURED.
		* `schemas` - (Optional) (Updatable) Required when dataSourceType is STRUCTURED. Not allowed when dataSourceType is UNSTRUCTURED.
	* `artifact_application` - (Optional) Container image and tag for deploying an existing Enterprise AI application.
		* `container_uri` - (Required) container uri.
		* `tag` - (Required) tag.

* `managedkafka` - (Optional) (Updatable) Managed Kafka cluster details if managedkafka is included in the services.
	* `access_subnets` - (Required) (Updatable) Subnets where broker/coordinator VNICs will be created.
	* `broker_shape` - (Required) (Updatable) Broker shape definition for a Kafka cluster.
		* `node_count` - (Required) (Updatable) Number of Kafka broker nodes.
		* `node_shape` - (Optional) (Updatable) Node(VM) Shape for the Kafka Cluster.
		* `ocpu_count` - (Required) (Updatable) Number of OCPUs per node.
		* `storage_size_in_gbs` - (Optional) (Updatable) Storage size per node (in GB). Optional; default is 50.
	* `coordination_type` - (Required) (Updatable) The Kafka metadata management mode (coordinationType).
	* `instance_id` - (Required) Identifier for the Kafka cluster to be provisioned. Should be alphanumeric, ≤20 characters, unique per stack. Keep this identifier unchanged for an existing instance.
	* `kafka_version` - (Required) Kafka version for the cluster.
	* `super_user_secret_id` - (Required) (Updatable) OCID of the secret where the generated superuser password will be stored.
	* `artifact_object_storage_path` - (Optional) Object Storage ZIP path containing Kafka artifact definitions.

* `opensearch` - (Optional) (Updatable) OpenSearch details if opensearch is included in services.
	* `dashboard_node` - (Required) (Updatable) OpenSearch Dashboard Node configuration.
		* `opendashboard_node_count` - (Required) (Updatable) The number of OpenSearch Dashboard nodes to configure for the cluster.
		* `opendashboard_node_host_memory_gb` - (Required) (Updatable) The amount of memory in GB, to configure for the cluster's OpenSearch Dashboard nodes.
		* `opendashboard_node_host_ocpu_count` - (Required) (Updatable) The number of OCPUs to configure for the cluster's OpenSearch Dashboard nodes.
	* `data_node` - (Required) (Updatable) OpenSearch Data Node configuration.
		* `data_node_count` - (Required) (Updatable) The number of data nodes to configure for the cluster.
		* `data_node_host_memory_gb` - (Required) (Updatable) The amount of memory in GB, to configure per node for the cluster's data nodes.
		* `data_node_host_ocpu_count` - (Required) (Updatable) The number of OCPUs to configure for the cluster's data nodes.
		* `data_node_storage_gb` - (Required) (Updatable) The amount of storage in GB, to configure per node for the cluster's data nodes.
	* `instance_id` - (Required) Identifier for the OpenSearch cluster to be provisioned. Keep this identifier unchanged for an existing instance.
	* `master_node` - (Required) (Updatable) OpenSearch Master Node configuration.
		* `master_node_count` - (Required) (Updatable) The number of master nodes to configure for the cluster.
		* `master_node_host_memory_gb` - (Required) (Updatable) The amount of memory in GB, to configure per node for the cluster's master nodes.
		* `master_node_host_ocpu_count` - (Required) (Updatable) The number of OCPUs to configure for the cluser's master nodes.
	* `master_secret_id` - (Required) (Updatable) OCID of the secret containing the OpenSearch master user credentials.
	* `subnet_id` - (Required) OCID of the subnet where the OpenSearch cluster will be deployed.
	* `version` - (Required) (Updatable) OpenSearch version to deploy.
* `postgresql` - (Optional) (Updatable) PostgreSql DB System details if postgresql is included in the services.
	* `config_id` - (Optional) OCID of a compatible PostgreSql configuration. Oracle Cloud Infrastructure applies a compatible default configuration when omitted.
	* `credentials` - (Required) PostgreSql administrator credentials stored in Oracle Cloud Infrastructure Vault.
		* `secret_id` - (Required) OCID of the Oracle Cloud Infrastructure Vault secret containing the administrator password.
		* `secret_version` - (Optional) Version of the specified Vault secret. The current secret version is used when omitted.
		* `username` - (Required) PostgreSql administrator username.
	* `db_version` - (Required) PostgreSql version supported by Oracle Cloud Infrastructure in the selected region.
	* `instance_id` - (Required) Logical identifier of the PostgreSql DB System within the stack. Keep this identifier unchanged for an existing instance.
	* `instance_memory_size_in_gbs` - (Optional) (Updatable) Memory in GB allocated to each node. Required for flexible shapes and not allowed for fixed shapes.
	* `instance_ocpu_count` - (Optional) (Updatable) Number of OCPUs allocated to each node. Required for flexible shapes and not allowed for fixed shapes.
	* `iops` - (Required) (Updatable) Storage performance in IOPS. Values of 375000 or greater require at least 16 OCPUs.
	* `network_details` - (Required) (Updatable) Network configuration for the PostgreSql DB System.
		* `is_reader_endpoint_enabled` - (Optional) (Updatable) Enables the reader endpoint. For a single-node DB System, connections are routed to the primary node.
		* `nsg_ids` - (Optional) (Updatable) Network Security Group OCIDs associated with the DB System.
		* `primary_db_endpoint_private_ip` - (Optional) Private IPv4 address for the primary read/write endpoint. Oracle Cloud Infrastructure assigns an available address when omitted.
		* `subnet_id` - (Required) OCID of the private subnet in which the DB System is created. The subnet must not have IPv6 enabled.
	* `node_count` - (Optional) Number of database nodes. One node is primary and additional nodes are read replicas.
	* `node_details` - (Optional) Optional node details. When provided, the number of entries must match nodeCount.
		* `display_name` - (Required) Display name of the database node. It must be unique within the DB System.
		* `private_ip` - (Optional) Private IPv4 address within the selected subnet. Oracle Cloud Infrastructure assigns an available address when omitted.
	* `shape` - (Required) (Updatable) Oracle Cloud Infrastructure PostgreSql shape returned by the ListShapes operation in the selected region.
	* `artifact_object_storage_path` - (Optional) Object Storage ZIP path for PostgreSQL artifacts.
	* `db_credentials` - (Optional) Vault-backed PostgreSQL credentials for artifact execution.
		* `user_name` - (Required) Database username referenced by the artifact.
		* `secret_id` - (Required) Vault secret OCID containing the password. Sensitive value.
		* `user_type` - (Required) Credential type, such as `ADMIN` or `CUSTOM`, matching the artifact context.

* `retry_trigger` - (Optional) (Updatable) An optional property when incremented triggers Retry. Could be set to any integer value.


** IMPORTANT **
- Any change to a property that does not support update will force the destruction and recreation of the resource with the new property values.
- Single-operation per apply: exactly one of the following is allowed in a single terraform apply:
  - Add service (increase add_service_trigger)
  - Deploy artifacts (increase deploy_artifacts_trigger)
  - Change compartment (update compartment_id)
  - Standard update (all other updatable fields such as tags, service block parameters, etc.)
  Mixing any two or more in the same plan/apply is not allowed and will result in a provider error. Split your changes across separate applies.
- Additions to services/templates or service blocks require increasing add_service_trigger. Deletions are not permitted.
* `archive_bucket_instance_id` - (Optional) DIF Object Storage bucket instance identifier for archiving AIDP artifacts.

Artifact fields are submitted when `deploy_artifacts_trigger` increases. Keep existing create configuration in the same service block. Services without artifact fields are excluded from that deployment request. Cache and OpenSearch do not expose artifact deployment models in this SDK.

## Attributes Reference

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

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://registry.terraform.io/providers/oracle/oci/latest/docs/guides/changing_timeouts) for certain operations:
	* `create` - (Defaults to 12 hours), when creating the Stack
	* `update` - (Defaults to 12 hours), when updating the Stack
	* `delete` - (Defaults to 12 hours), when destroying the Stack
