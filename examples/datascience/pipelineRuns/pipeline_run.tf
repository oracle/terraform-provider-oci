// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "compartment_id" {}
variable "pipeline_run_configuration_override_details_command_line_arguments" {
  default = "commandLineArguments"
}

variable "pipeline_run_configuration_override_details_environment_variables" {
  default = "environmentVariables"
}

variable "pipeline_run_configuration_override_details_maximum_runtime_in_minutes" {
  default = 10
}

variable "pipeline_run_configuration_override_details_type" {
  default = "DEFAULT"
}

variable "pipeline_run_created_by" {
  default = "createdBy"
}

variable "pipeline_run_defined_tags_value" {
  default = "value"
}

variable "pipeline_run_display_name" {
  default = "displayName"
}

variable "pipeline_run_freeform_tags" {
  default = { "Department" = "Finance" }
}

variable "pipeline_run_id" {
  default = "id"
}

variable "pipeline_run_infrastructure_configuration_override_details_block_storage_size_in_gbs" {
  default = 10
}

variable "pipeline_run_infrastructure_configuration_override_details_block_storage_size_in_gbs_parameterized" {
  default = "blockStorageSizeInGBsParameterized"
}

variable "pipeline_run_infrastructure_configuration_override_details_shape_config_details_cpu_baseline" {
  default = "BASELINE_1_8"
}

variable "pipeline_run_infrastructure_configuration_override_details_shape_config_details_memory_in_gbs" {
  default = 1.0
}

variable "pipeline_run_infrastructure_configuration_override_details_shape_config_details_memory_in_gbs_parameterized" {
  default = "memoryInGBsParameterized"
}

variable "pipeline_run_infrastructure_configuration_override_details_shape_config_details_ocpus" {
  default = 1.0
}

variable "pipeline_run_infrastructure_configuration_override_details_shape_config_details_ocpus_parameterized" {
  default = "ocpusParameterized"
}

variable "pipeline_run_log_configuration_override_details_enable_auto_log_creation" {
  default = false
}

variable "pipeline_run_log_configuration_override_details_enable_logging" {
  default = false
}

variable "pipeline_run_opc_parent_rpt_url" {
  default = "opcParentRptUrl"
}

variable "pipeline_run_parameters_override" {
  default = "parametersOverride"
}

variable "pipeline_run_pipeline_run_retention_period_in_days_override" {
  default = 10
}

variable "pipeline_run_state" {
  default = "AVAILABLE"
}

variable "pipeline_run_step_override_details_step_configuration_details_command_line_arguments" {
  default = "commandLineArguments"
}

variable "pipeline_run_step_override_details_step_configuration_details_environment_variables" {
  default = "environmentVariables"
}

variable "pipeline_run_step_override_details_step_configuration_details_maximum_runtime_in_minutes" {
  default = 10
}

variable "pipeline_run_step_override_details_step_container_configuration_details_cmd" {
  default = []
}

variable "pipeline_run_step_override_details_step_container_configuration_details_container_type" {
  default = "OCIR_CONTAINER"
}

variable "pipeline_run_step_override_details_step_container_configuration_details_entrypoint" {
  default = []
}

variable "pipeline_run_step_override_details_step_container_configuration_details_image" {
  default = "image"
}

variable "pipeline_run_step_override_details_step_container_configuration_details_image_digest" {
  default = "imageDigest"
}

variable "pipeline_run_step_override_details_step_dataflow_configuration_details_configuration" {
  default = "{\"dummyKey\": \"dummyValue\"}"
}

variable "pipeline_run_step_override_details_step_dataflow_configuration_details_driver_shape" {
  default = "driverShape"
}

variable "pipeline_run_step_override_details_step_dataflow_configuration_details_driver_shape_config_details_memory_in_gbs" {
  default = 1.0
}

variable "pipeline_run_step_override_details_step_dataflow_configuration_details_driver_shape_config_details_memory_in_gbs_parameterized" {
  default = "memoryInGBsParameterized"
}

variable "pipeline_run_step_override_details_step_dataflow_configuration_details_driver_shape_config_details_ocpus" {
  default = 1.0
}

variable "pipeline_run_step_override_details_step_dataflow_configuration_details_driver_shape_config_details_ocpus_parameterized" {
  default = "ocpusParameterized"
}

variable "pipeline_run_step_override_details_step_dataflow_configuration_details_executor_shape" {
  default = "executorShape"
}

variable "pipeline_run_step_override_details_step_dataflow_configuration_details_executor_shape_config_details_memory_in_gbs" {
  default = 1.0
}

variable "pipeline_run_step_override_details_step_dataflow_configuration_details_executor_shape_config_details_memory_in_gbs_parameterized" {
  default = "memoryInGBsParameterized"
}

variable "pipeline_run_step_override_details_step_dataflow_configuration_details_executor_shape_config_details_ocpus" {
  default = 1.0
}

variable "pipeline_run_step_override_details_step_dataflow_configuration_details_executor_shape_config_details_ocpus_parameterized" {
  default = "ocpusParameterized"
}

variable "pipeline_run_step_override_details_step_dataflow_configuration_details_logs_bucket_uri" {
  default = "logsBucketUri"
}

variable "pipeline_run_step_override_details_step_dataflow_configuration_details_num_executors" {
  default = 10
}

variable "pipeline_run_step_override_details_step_dataflow_configuration_details_warehouse_bucket_uri" {
  default = "warehouseBucketUri"
}

variable "pipeline_run_step_override_details_step_infrastructure_configuration_details_block_storage_size_in_gbs" {
  default = 10
}

variable "pipeline_run_step_override_details_step_infrastructure_configuration_details_block_storage_size_in_gbs_parameterized" {
  default = "blockStorageSizeInGBsParameterized"
}

variable "pipeline_run_step_override_details_step_infrastructure_configuration_details_shape_config_details_cpu_baseline" {
  default = "BASELINE_1_8"
}

variable "pipeline_run_step_override_details_step_infrastructure_configuration_details_shape_config_details_memory_in_gbs" {
  default = 1.0
}

variable "pipeline_run_step_override_details_step_infrastructure_configuration_details_shape_config_details_memory_in_gbs_parameterized" {
  default = "memoryInGBsParameterized"
}

variable "pipeline_run_step_override_details_step_infrastructure_configuration_details_shape_config_details_ocpus" {
  default = 1.0
}

variable "pipeline_run_step_override_details_step_infrastructure_configuration_details_shape_config_details_ocpus_parameterized" {
  default = "ocpusParameterized"
}

variable "pipeline_run_step_override_details_step_name" {
  default = "stepName"
}

variable "pipeline_run_step_override_details_step_storage_mount_configuration_details_list_bucket" {
  default = "bucket"
}

variable "pipeline_run_step_override_details_step_storage_mount_configuration_details_list_destination_directory_name" {
  default = "destinationDirectoryName"
}

variable "pipeline_run_step_override_details_step_storage_mount_configuration_details_list_destination_path" {
  default = "destinationPath"
}

variable "pipeline_run_step_override_details_step_storage_mount_configuration_details_list_namespace" {
  default = "namespace"
}

variable "pipeline_run_step_override_details_step_storage_mount_configuration_details_list_prefix" {
  default = "prefix"
}

variable "pipeline_run_step_override_details_step_storage_mount_configuration_details_list_storage_type" {
  default = "FILE_STORAGE"
}

variable "pipeline_run_storage_mount_configuration_override_details_list_bucket" {
  default = "bucket"
}

variable "pipeline_run_storage_mount_configuration_override_details_list_destination_directory_name" {
  default = "destinationDirectoryName"
}

variable "pipeline_run_storage_mount_configuration_override_details_list_destination_path" {
  default = "destinationPath"
}

variable "pipeline_run_storage_mount_configuration_override_details_list_namespace" {
  default = "namespace"
}

variable "pipeline_run_storage_mount_configuration_override_details_list_prefix" {
  default = "prefix"
}

variable "pipeline_run_storage_mount_configuration_override_details_list_storage_type" {
  default = "FILE_STORAGE"
}

variable "pipeline_run_system_tags" {
  default = "value"
}



provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

resource "oci_datascience_pipeline_run" "test_pipeline_run" {
  #Required
  compartment_id = var.compartment_id
  pipeline_id    = oci_datascience_pipeline.test_pipeline.id

  #Optional
  configuration_override_details {
    #Required
    type = var.pipeline_run_configuration_override_details_type

    #Optional
    command_line_arguments     = var.pipeline_run_configuration_override_details_command_line_arguments
    environment_variables      = var.pipeline_run_configuration_override_details_environment_variables
    maximum_runtime_in_minutes = var.pipeline_run_configuration_override_details_maximum_runtime_in_minutes
  }
  defined_tags  = tomap({ oci_identity_tag_namespace.tag-namespace1.name.oci_identity_tag.tag1.name = var.pipeline_run_defined_tags_value })
  display_name  = var.pipeline_run_display_name
  freeform_tags = var.pipeline_run_freeform_tags
  infrastructure_configuration_override_details {
    #Required
    block_storage_size_in_gbs = var.pipeline_run_infrastructure_configuration_override_details_block_storage_size_in_gbs
    shape_name                = oci_core_shape.test_shape.name

    #Optional
    block_storage_size_in_gbs_parameterized = var.pipeline_run_infrastructure_configuration_override_details_block_storage_size_in_gbs_parameterized
    shape_config_details {

      #Optional
      cpu_baseline                = var.pipeline_run_infrastructure_configuration_override_details_shape_config_details_cpu_baseline
      memory_in_gbs               = var.pipeline_run_infrastructure_configuration_override_details_shape_config_details_memory_in_gbs
      memory_in_gbs_parameterized = var.pipeline_run_infrastructure_configuration_override_details_shape_config_details_memory_in_gbs_parameterized
      ocpus                       = var.pipeline_run_infrastructure_configuration_override_details_shape_config_details_ocpus
      ocpus_parameterized         = var.pipeline_run_infrastructure_configuration_override_details_shape_config_details_ocpus_parameterized
    }
    subnet_id = oci_core_subnet.test_subnet.id
  }
  log_configuration_override_details {

    #Optional
    enable_auto_log_creation = var.pipeline_run_log_configuration_override_details_enable_auto_log_creation
    enable_logging           = var.pipeline_run_log_configuration_override_details_enable_logging
    log_group_id             = oci_logging_log_group.test_log_group.id
    log_id                   = oci_apm_traces_log.test_log.id
  }
  opc_parent_rpt_url                             = var.pipeline_run_opc_parent_rpt_url
  parameters_override                            = var.pipeline_run_parameters_override
  pipeline_run_retention_period_in_days_override = var.pipeline_run_pipeline_run_retention_period_in_days_override
  project_id                                     = oci_datascience_project.test_project.id
  step_override_details {
    #Required
    step_configuration_details {

      #Optional
      command_line_arguments     = var.pipeline_run_step_override_details_step_configuration_details_command_line_arguments
      environment_variables      = var.pipeline_run_step_override_details_step_configuration_details_environment_variables
      maximum_runtime_in_minutes = var.pipeline_run_step_override_details_step_configuration_details_maximum_runtime_in_minutes
    }
    step_name = var.pipeline_run_step_override_details_step_name

    #Optional
    step_container_configuration_details {
      #Required
      container_type = var.pipeline_run_step_override_details_step_container_configuration_details_container_type
      image          = var.pipeline_run_step_override_details_step_container_configuration_details_image

      #Optional
      cmd                = var.pipeline_run_step_override_details_step_container_configuration_details_cmd
      entrypoint         = var.pipeline_run_step_override_details_step_container_configuration_details_entrypoint
      image_digest       = var.pipeline_run_step_override_details_step_container_configuration_details_image_digest
      image_signature_id = oci_datascience_image_signature.test_image_signature.id
    }
    step_dataflow_configuration_details {

      #Optional
      configuration = var.pipeline_run_step_override_details_step_dataflow_configuration_details_configuration
      driver_shape  = var.pipeline_run_step_override_details_step_dataflow_configuration_details_driver_shape
      driver_shape_config_details {

        #Optional
        memory_in_gbs               = var.pipeline_run_step_override_details_step_dataflow_configuration_details_driver_shape_config_details_memory_in_gbs
        memory_in_gbs_parameterized = var.pipeline_run_step_override_details_step_dataflow_configuration_details_driver_shape_config_details_memory_in_gbs_parameterized
        ocpus                       = var.pipeline_run_step_override_details_step_dataflow_configuration_details_driver_shape_config_details_ocpus
        ocpus_parameterized         = var.pipeline_run_step_override_details_step_dataflow_configuration_details_driver_shape_config_details_ocpus_parameterized
      }
      executor_shape = var.pipeline_run_step_override_details_step_dataflow_configuration_details_executor_shape
      executor_shape_config_details {

        #Optional
        memory_in_gbs               = var.pipeline_run_step_override_details_step_dataflow_configuration_details_executor_shape_config_details_memory_in_gbs
        memory_in_gbs_parameterized = var.pipeline_run_step_override_details_step_dataflow_configuration_details_executor_shape_config_details_memory_in_gbs_parameterized
        ocpus                       = var.pipeline_run_step_override_details_step_dataflow_configuration_details_executor_shape_config_details_ocpus
        ocpus_parameterized         = var.pipeline_run_step_override_details_step_dataflow_configuration_details_executor_shape_config_details_ocpus_parameterized
      }
      logs_bucket_uri      = var.pipeline_run_step_override_details_step_dataflow_configuration_details_logs_bucket_uri
      num_executors        = var.pipeline_run_step_override_details_step_dataflow_configuration_details_num_executors
      warehouse_bucket_uri = var.pipeline_run_step_override_details_step_dataflow_configuration_details_warehouse_bucket_uri
    }
    step_infrastructure_configuration_details {
      #Required
      block_storage_size_in_gbs = var.pipeline_run_step_override_details_step_infrastructure_configuration_details_block_storage_size_in_gbs
      shape_name                = oci_core_shape.test_shape.name

      #Optional
      block_storage_size_in_gbs_parameterized = var.pipeline_run_step_override_details_step_infrastructure_configuration_details_block_storage_size_in_gbs_parameterized
      shape_config_details {

        #Optional
        cpu_baseline                = var.pipeline_run_step_override_details_step_infrastructure_configuration_details_shape_config_details_cpu_baseline
        memory_in_gbs               = var.pipeline_run_step_override_details_step_infrastructure_configuration_details_shape_config_details_memory_in_gbs
        memory_in_gbs_parameterized = var.pipeline_run_step_override_details_step_infrastructure_configuration_details_shape_config_details_memory_in_gbs_parameterized
        ocpus                       = var.pipeline_run_step_override_details_step_infrastructure_configuration_details_shape_config_details_ocpus
        ocpus_parameterized         = var.pipeline_run_step_override_details_step_infrastructure_configuration_details_shape_config_details_ocpus_parameterized
      }
      subnet_id = oci_core_subnet.test_subnet.id
    }
    step_storage_mount_configuration_details_list {
      #Required
      destination_directory_name = var.pipeline_run_step_override_details_step_storage_mount_configuration_details_list_destination_directory_name
      storage_type               = var.pipeline_run_step_override_details_step_storage_mount_configuration_details_list_storage_type

      #Optional
      bucket           = var.pipeline_run_step_override_details_step_storage_mount_configuration_details_list_bucket
      destination_path = var.pipeline_run_step_override_details_step_storage_mount_configuration_details_list_destination_path
      export_id        = oci_file_storage_export.test_export.id
      mount_target_id  = oci_file_storage_mount_target.test_mount_target.id
      namespace        = var.pipeline_run_step_override_details_step_storage_mount_configuration_details_list_namespace
      prefix           = var.pipeline_run_step_override_details_step_storage_mount_configuration_details_list_prefix
    }
  }
  storage_mount_configuration_override_details_list {
    #Required
    destination_directory_name = var.pipeline_run_storage_mount_configuration_override_details_list_destination_directory_name
    storage_type               = var.pipeline_run_storage_mount_configuration_override_details_list_storage_type

    #Optional
    bucket           = var.pipeline_run_storage_mount_configuration_override_details_list_bucket
    destination_path = var.pipeline_run_storage_mount_configuration_override_details_list_destination_path
    export_id        = oci_file_storage_export.test_export.id
    mount_target_id  = oci_file_storage_mount_target.test_mount_target.id
    namespace        = var.pipeline_run_storage_mount_configuration_override_details_list_namespace
    prefix           = var.pipeline_run_storage_mount_configuration_override_details_list_prefix
  }
  system_tags = var.pipeline_run_system_tags
}

data "oci_datascience_pipeline_runs" "test_pipeline_runs" {
  #Required
  compartment_id = var.compartment_id

  #Optional
  created_by   = var.pipeline_run_created_by
  display_name = var.pipeline_run_display_name
  id           = var.pipeline_run_id
  pipeline_id  = oci_datascience_pipeline.test_pipeline.id
  state        = var.pipeline_run_state
}

