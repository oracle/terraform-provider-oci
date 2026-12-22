// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "compartment_id" {}
variable "pipeline_configuration_details_command_line_arguments" {
  default = "commandLineArguments"
}

variable "pipeline_configuration_details_environment_variables" {
  default = "environmentVariables"
}

variable "pipeline_configuration_details_maximum_runtime_in_minutes" {
  default = 10
}

variable "pipeline_configuration_details_type" {
  default = "DEFAULT"
}

variable "pipeline_created_by" {
  default = "createdBy"
}

variable "pipeline_defined_tags_value" {
  default = "value"
}

variable "pipeline_description" {
  default = "description"
}

variable "pipeline_display_name" {
  default = "displayName"
}

variable "pipeline_freeform_tags" {
  default = { "Department" = "Finance" }
}

variable "pipeline_id" {
  default = "id"
}

variable "pipeline_infrastructure_configuration_details_block_storage_size_in_gbs" {
  default = 10
}

variable "pipeline_infrastructure_configuration_details_block_storage_size_in_gbs_parameterized" {
  default = "blockStorageSizeInGBsParameterized"
}

variable "pipeline_infrastructure_configuration_details_shape_config_details_cpu_baseline" {
  default = "BASELINE_1_8"
}

variable "pipeline_infrastructure_configuration_details_shape_config_details_memory_in_gbs" {
  default = 1.0
}

variable "pipeline_infrastructure_configuration_details_shape_config_details_memory_in_gbs_parameterized" {
  default = "memoryInGBsParameterized"
}

variable "pipeline_infrastructure_configuration_details_shape_config_details_ocpus" {
  default = 1.0
}

variable "pipeline_infrastructure_configuration_details_shape_config_details_ocpus_parameterized" {
  default = "ocpusParameterized"
}

variable "pipeline_log_configuration_details_enable_auto_log_creation" {
  default = false
}

variable "pipeline_log_configuration_details_enable_logging" {
  default = false
}

variable "pipeline_parameters" {
  default = "parameters"
}

variable "pipeline_pipeline_run_retention_period_in_days" {
  default = 10
}

variable "pipeline_state" {
  default = "AVAILABLE"
}

variable "pipeline_step_details_depends_on" {
  default = []
}

variable "pipeline_step_details_description" {
  default = "description"
}

variable "pipeline_step_details_is_artifact_uploaded" {
  default = false
}

variable "pipeline_step_details_step_configuration_details_command_line_arguments" {
  default = "commandLineArguments"
}

variable "pipeline_step_details_step_configuration_details_environment_variables" {
  default = "environmentVariables"
}

variable "pipeline_step_details_step_configuration_details_maximum_runtime_in_minutes" {
  default = 10
}

variable "pipeline_step_details_step_container_configuration_details_cmd" {
  default = []
}

variable "pipeline_step_details_step_container_configuration_details_container_type" {
  default = "OCIR_CONTAINER"
}

variable "pipeline_step_details_step_container_configuration_details_entrypoint" {
  default = []
}

variable "pipeline_step_details_step_container_configuration_details_image" {
  default = "image"
}

variable "pipeline_step_details_step_container_configuration_details_image_digest" {
  default = "imageDigest"
}

variable "pipeline_step_details_step_dataflow_configuration_details_configuration" {
  default = "{\"dummyKey\": \"dummyValue\"}"
}

variable "pipeline_step_details_step_dataflow_configuration_details_driver_shape" {
  default = "driverShape"
}

variable "pipeline_step_details_step_dataflow_configuration_details_driver_shape_config_details_memory_in_gbs" {
  default = 1.0
}

variable "pipeline_step_details_step_dataflow_configuration_details_driver_shape_config_details_memory_in_gbs_parameterized" {
  default = "memoryInGBsParameterized"
}

variable "pipeline_step_details_step_dataflow_configuration_details_driver_shape_config_details_ocpus" {
  default = 1.0
}

variable "pipeline_step_details_step_dataflow_configuration_details_driver_shape_config_details_ocpus_parameterized" {
  default = "ocpusParameterized"
}

variable "pipeline_step_details_step_dataflow_configuration_details_executor_shape" {
  default = "executorShape"
}

variable "pipeline_step_details_step_dataflow_configuration_details_executor_shape_config_details_memory_in_gbs" {
  default = 1.0
}

variable "pipeline_step_details_step_dataflow_configuration_details_executor_shape_config_details_memory_in_gbs_parameterized" {
  default = "memoryInGBsParameterized"
}

variable "pipeline_step_details_step_dataflow_configuration_details_executor_shape_config_details_ocpus" {
  default = 1.0
}

variable "pipeline_step_details_step_dataflow_configuration_details_executor_shape_config_details_ocpus_parameterized" {
  default = "ocpusParameterized"
}

variable "pipeline_step_details_step_dataflow_configuration_details_logs_bucket_uri" {
  default = "logsBucketUri"
}

variable "pipeline_step_details_step_dataflow_configuration_details_num_executors" {
  default = 10
}

variable "pipeline_step_details_step_dataflow_configuration_details_warehouse_bucket_uri" {
  default = "warehouseBucketUri"
}

variable "pipeline_step_details_step_infrastructure_configuration_details_block_storage_size_in_gbs" {
  default = 10
}

variable "pipeline_step_details_step_infrastructure_configuration_details_block_storage_size_in_gbs_parameterized" {
  default = "blockStorageSizeInGBsParameterized"
}

variable "pipeline_step_details_step_infrastructure_configuration_details_shape_config_details_cpu_baseline" {
  default = "BASELINE_1_8"
}

variable "pipeline_step_details_step_infrastructure_configuration_details_shape_config_details_memory_in_gbs" {
  default = 1.0
}

variable "pipeline_step_details_step_infrastructure_configuration_details_shape_config_details_memory_in_gbs_parameterized" {
  default = "memoryInGBsParameterized"
}

variable "pipeline_step_details_step_infrastructure_configuration_details_shape_config_details_ocpus" {
  default = 1.0
}

variable "pipeline_step_details_step_infrastructure_configuration_details_shape_config_details_ocpus_parameterized" {
  default = "ocpusParameterized"
}

variable "pipeline_step_details_step_name" {
  default = "stepName"
}

variable "pipeline_step_details_step_parameters_output_output_file" {
  default = "outputFile"
}

variable "pipeline_step_details_step_parameters_output_output_parameter_type" {
  default = "JSON"
}

variable "pipeline_step_details_step_parameters_output_parameter_names" {
  default = []
}

variable "pipeline_step_details_step_parameters_parameter_type" {
  default = "DEFAULT"
}

variable "pipeline_step_details_step_run_name" {
  default = "stepRunName"
}

variable "pipeline_step_details_step_storage_mount_configuration_details_list_bucket" {
  default = "bucket"
}

variable "pipeline_step_details_step_storage_mount_configuration_details_list_destination_directory_name" {
  default = "destinationDirectoryName"
}

variable "pipeline_step_details_step_storage_mount_configuration_details_list_destination_path" {
  default = "destinationPath"
}

variable "pipeline_step_details_step_storage_mount_configuration_details_list_namespace" {
  default = "namespace"
}

variable "pipeline_step_details_step_storage_mount_configuration_details_list_prefix" {
  default = "prefix"
}

variable "pipeline_step_details_step_storage_mount_configuration_details_list_storage_type" {
  default = "FILE_STORAGE"
}

variable "pipeline_step_details_step_type" {
  default = "ML_JOB"
}

variable "pipeline_storage_mount_configuration_details_list_bucket" {
  default = "bucket"
}

variable "pipeline_storage_mount_configuration_details_list_destination_directory_name" {
  default = "destinationDirectoryName"
}

variable "pipeline_storage_mount_configuration_details_list_destination_path" {
  default = "destinationPath"
}

variable "pipeline_storage_mount_configuration_details_list_namespace" {
  default = "namespace"
}

variable "pipeline_storage_mount_configuration_details_list_prefix" {
  default = "prefix"
}

variable "pipeline_storage_mount_configuration_details_list_storage_type" {
  default = "FILE_STORAGE"
}



provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

resource "oci_datascience_pipeline" "test_pipeline" {
  #Required
  compartment_id = var.compartment_id
  project_id     = oci_datascience_project.test_project.id
  step_details {
    #Required
    step_name = var.pipeline_step_details_step_name
    step_type = var.pipeline_step_details_step_type

    #Optional
    application_id       = oci_dataflow_application.test_application.id
    depends_on           = var.pipeline_step_details_depends_on
    description          = var.pipeline_step_details_description
    is_artifact_uploaded = var.pipeline_step_details_is_artifact_uploaded
    job_id               = oci_datascience_job.test_job.id
    step_configuration_details {

      #Optional
      command_line_arguments     = var.pipeline_step_details_step_configuration_details_command_line_arguments
      environment_variables      = var.pipeline_step_details_step_configuration_details_environment_variables
      maximum_runtime_in_minutes = var.pipeline_step_details_step_configuration_details_maximum_runtime_in_minutes
    }
    step_container_configuration_details {
      #Required
      container_type = var.pipeline_step_details_step_container_configuration_details_container_type
      image          = var.pipeline_step_details_step_container_configuration_details_image

      #Optional
      cmd                = var.pipeline_step_details_step_container_configuration_details_cmd
      entrypoint         = var.pipeline_step_details_step_container_configuration_details_entrypoint
      image_digest       = var.pipeline_step_details_step_container_configuration_details_image_digest
      image_signature_id = oci_datascience_image_signature.test_image_signature.id
    }
    step_dataflow_configuration_details {

      #Optional
      configuration = var.pipeline_step_details_step_dataflow_configuration_details_configuration
      driver_shape  = var.pipeline_step_details_step_dataflow_configuration_details_driver_shape
      driver_shape_config_details {

        #Optional
        memory_in_gbs               = var.pipeline_step_details_step_dataflow_configuration_details_driver_shape_config_details_memory_in_gbs
        memory_in_gbs_parameterized = var.pipeline_step_details_step_dataflow_configuration_details_driver_shape_config_details_memory_in_gbs_parameterized
        ocpus                       = var.pipeline_step_details_step_dataflow_configuration_details_driver_shape_config_details_ocpus
        ocpus_parameterized         = var.pipeline_step_details_step_dataflow_configuration_details_driver_shape_config_details_ocpus_parameterized
      }
      executor_shape = var.pipeline_step_details_step_dataflow_configuration_details_executor_shape
      executor_shape_config_details {

        #Optional
        memory_in_gbs               = var.pipeline_step_details_step_dataflow_configuration_details_executor_shape_config_details_memory_in_gbs
        memory_in_gbs_parameterized = var.pipeline_step_details_step_dataflow_configuration_details_executor_shape_config_details_memory_in_gbs_parameterized
        ocpus                       = var.pipeline_step_details_step_dataflow_configuration_details_executor_shape_config_details_ocpus
        ocpus_parameterized         = var.pipeline_step_details_step_dataflow_configuration_details_executor_shape_config_details_ocpus_parameterized
      }
      logs_bucket_uri      = var.pipeline_step_details_step_dataflow_configuration_details_logs_bucket_uri
      num_executors        = var.pipeline_step_details_step_dataflow_configuration_details_num_executors
      warehouse_bucket_uri = var.pipeline_step_details_step_dataflow_configuration_details_warehouse_bucket_uri
    }
    step_infrastructure_configuration_details {

      #Optional
      block_storage_size_in_gbs               = var.pipeline_step_details_step_infrastructure_configuration_details_block_storage_size_in_gbs
      block_storage_size_in_gbs_parameterized = var.pipeline_step_details_step_infrastructure_configuration_details_block_storage_size_in_gbs_parameterized
      shape_config_details {

        #Optional
        cpu_baseline                = var.pipeline_step_details_step_infrastructure_configuration_details_shape_config_details_cpu_baseline
        memory_in_gbs               = var.pipeline_step_details_step_infrastructure_configuration_details_shape_config_details_memory_in_gbs
        memory_in_gbs_parameterized = var.pipeline_step_details_step_infrastructure_configuration_details_shape_config_details_memory_in_gbs_parameterized
        ocpus                       = var.pipeline_step_details_step_infrastructure_configuration_details_shape_config_details_ocpus
        ocpus_parameterized         = var.pipeline_step_details_step_infrastructure_configuration_details_shape_config_details_ocpus_parameterized
      }
      shape_name = oci_core_shape.test_shape.name
      subnet_id  = oci_core_subnet.test_subnet.id
    }
    step_parameters {
      #Required
      output {
        #Required
        output_file           = var.pipeline_step_details_step_parameters_output_output_file
        output_parameter_type = var.pipeline_step_details_step_parameters_output_output_parameter_type
        parameter_names       = var.pipeline_step_details_step_parameters_output_parameter_names
      }
      parameter_type = var.pipeline_step_details_step_parameters_parameter_type
    }
    step_run_name = var.pipeline_step_details_step_run_name
    step_storage_mount_configuration_details_list {
      #Required
      destination_directory_name = var.pipeline_step_details_step_storage_mount_configuration_details_list_destination_directory_name
      storage_type               = var.pipeline_step_details_step_storage_mount_configuration_details_list_storage_type

      #Optional
      bucket           = var.pipeline_step_details_step_storage_mount_configuration_details_list_bucket
      destination_path = var.pipeline_step_details_step_storage_mount_configuration_details_list_destination_path
      export_id        = oci_file_storage_export.test_export.id
      mount_target_id  = oci_file_storage_mount_target.test_mount_target.id
      namespace        = var.pipeline_step_details_step_storage_mount_configuration_details_list_namespace
      prefix           = var.pipeline_step_details_step_storage_mount_configuration_details_list_prefix
    }
  }

  #Optional
  configuration_details {
    #Required
    type = var.pipeline_configuration_details_type

    #Optional
    command_line_arguments     = var.pipeline_configuration_details_command_line_arguments
    environment_variables      = var.pipeline_configuration_details_environment_variables
    maximum_runtime_in_minutes = var.pipeline_configuration_details_maximum_runtime_in_minutes
  }
  defined_tags  = tomap({ oci_identity_tag_namespace.tag-namespace1.name.oci_identity_tag.tag1.name = var.pipeline_defined_tags_value })
  description   = var.pipeline_description
  display_name  = var.pipeline_display_name
  freeform_tags = var.pipeline_freeform_tags
  infrastructure_configuration_details {
    #Required
    block_storage_size_in_gbs = var.pipeline_infrastructure_configuration_details_block_storage_size_in_gbs
    shape_name                = oci_core_shape.test_shape.name

    #Optional
    block_storage_size_in_gbs_parameterized = var.pipeline_infrastructure_configuration_details_block_storage_size_in_gbs_parameterized
    shape_config_details {

      #Optional
      cpu_baseline                = var.pipeline_infrastructure_configuration_details_shape_config_details_cpu_baseline
      memory_in_gbs               = var.pipeline_infrastructure_configuration_details_shape_config_details_memory_in_gbs
      memory_in_gbs_parameterized = var.pipeline_infrastructure_configuration_details_shape_config_details_memory_in_gbs_parameterized
      ocpus                       = var.pipeline_infrastructure_configuration_details_shape_config_details_ocpus
      ocpus_parameterized         = var.pipeline_infrastructure_configuration_details_shape_config_details_ocpus_parameterized
    }
    subnet_id = oci_core_subnet.test_subnet.id
  }
  log_configuration_details {

    #Optional
    enable_auto_log_creation = var.pipeline_log_configuration_details_enable_auto_log_creation
    enable_logging           = var.pipeline_log_configuration_details_enable_logging
    log_group_id             = oci_logging_log_group.test_log_group.id
    log_id                   = oci_apm_traces_log.test_log.id
  }
  parameters                            = var.pipeline_parameters
  pipeline_run_retention_period_in_days = var.pipeline_pipeline_run_retention_period_in_days
  storage_mount_configuration_details_list {
    #Required
    destination_directory_name = var.pipeline_storage_mount_configuration_details_list_destination_directory_name
    storage_type               = var.pipeline_storage_mount_configuration_details_list_storage_type

    #Optional
    bucket           = var.pipeline_storage_mount_configuration_details_list_bucket
    destination_path = var.pipeline_storage_mount_configuration_details_list_destination_path
    export_id        = oci_file_storage_export.test_export.id
    mount_target_id  = oci_file_storage_mount_target.test_mount_target.id
    namespace        = var.pipeline_storage_mount_configuration_details_list_namespace
    prefix           = var.pipeline_storage_mount_configuration_details_list_prefix
  }
}

data "oci_datascience_pipelines" "test_pipelines" {
  #Required
  compartment_id = var.compartment_id

  #Optional
  created_by   = var.pipeline_created_by
  display_name = var.pipeline_display_name
  id           = var.pipeline_id
  project_id   = oci_datascience_project.test_project.id
  state        = var.pipeline_state
}

