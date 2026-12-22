// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "compartment_id" {}
variable "job_run_created_by" {
  default = "createdBy"
}

variable "job_run_defined_tags_value" {
  default = "value"
}

variable "job_run_display_name" {
  default = "displayName"
}

variable "job_run_freeform_tags" {
  default = { "Department" = "Finance" }
}

variable "job_run_id" {
  default = "id"
}

variable "job_run_job_configuration_override_details_command_line_arguments" {
  default = "commandLineArguments"
}

variable "job_run_job_configuration_override_details_environment_variables" {
  default = "environmentVariables"
}

variable "job_run_job_configuration_override_details_job_type" {
  default = "DEFAULT"
}

variable "job_run_job_configuration_override_details_maximum_runtime_in_minutes" {
  default = 10
}

variable "job_run_job_configuration_override_details_startup_probe_details_command" {
  default = []
}

variable "job_run_job_configuration_override_details_startup_probe_details_failure_threshold" {
  default = 10
}

variable "job_run_job_configuration_override_details_startup_probe_details_initial_delay_in_seconds" {
  default = 10
}

variable "job_run_job_configuration_override_details_startup_probe_details_job_probe_check_type" {
  default = "EXEC"
}

variable "job_run_job_configuration_override_details_startup_probe_details_period_in_seconds" {
  default = 10
}

variable "job_run_job_environment_configuration_override_details_cmd" {
  default = []
}

variable "job_run_job_environment_configuration_override_details_entrypoint" {
  default = []
}

variable "job_run_job_environment_configuration_override_details_image" {
  default = "image"
}

variable "job_run_job_environment_configuration_override_details_image_digest" {
  default = "imageDigest"
}

variable "job_run_job_environment_configuration_override_details_job_environment_type" {
  default = "OCIR_CONTAINER"
}

variable "job_run_job_infrastructure_configuration_override_details_block_storage_size_in_gbs" {
  default = 10
}

variable "job_run_job_infrastructure_configuration_override_details_job_infrastructure_type" {
  default = "STANDALONE"
}

variable "job_run_job_infrastructure_configuration_override_details_job_shape_config_details_cpu_baseline" {
  default = "BASELINE_1_8"
}

variable "job_run_job_infrastructure_configuration_override_details_job_shape_config_details_memory_in_gbs" {
  default = 1.0
}

variable "job_run_job_infrastructure_configuration_override_details_job_shape_config_details_ocpus" {
  default = 1.0
}

variable "job_run_job_infrastructure_configuration_override_details_network_configuration_network_type" {
  default = "CUSTOM_NETWORK"
}

variable "job_run_job_infrastructure_configuration_override_details_resource_configuration_resource_limit_configuration_memory_in_gbs" {
  default = 1.0
}

variable "job_run_job_infrastructure_configuration_override_details_resource_configuration_resource_limit_configuration_ocpus" {
  default = 1.0
}

variable "job_run_job_infrastructure_configuration_override_details_resource_configuration_resource_request_configuration_gpus" {
  default = 10
}

variable "job_run_job_infrastructure_configuration_override_details_resource_configuration_resource_request_configuration_memory_in_gbs" {
  default = 1.0
}

variable "job_run_job_infrastructure_configuration_override_details_resource_configuration_resource_request_configuration_ocpus" {
  default = 1.0
}

variable "job_run_job_log_configuration_override_details_enable_auto_log_creation" {
  default = false
}

variable "job_run_job_log_configuration_override_details_enable_logging" {
  default = false
}

variable "job_run_job_node_configuration_override_details_job_network_configuration_job_network_type" {
  default = "CUSTOM_NETWORK"
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_configuration_details_command_line_arguments" {
  default = "commandLineArguments"
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_configuration_details_environment_variables" {
  default = "environmentVariables"
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_configuration_details_job_type" {
  default = "DEFAULT"
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_configuration_details_maximum_runtime_in_minutes" {
  default = 10
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_configuration_details_startup_probe_details_command" {
  default = []
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_configuration_details_startup_probe_details_failure_threshold" {
  default = 10
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_configuration_details_startup_probe_details_initial_delay_in_seconds" {
  default = 10
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_configuration_details_startup_probe_details_job_probe_check_type" {
  default = "EXEC"
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_configuration_details_startup_probe_details_period_in_seconds" {
  default = 10
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_environment_configuration_details_cmd" {
  default = []
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_environment_configuration_details_entrypoint" {
  default = []
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_environment_configuration_details_image" {
  default = "image"
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_environment_configuration_details_image_digest" {
  default = "imageDigest"
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_environment_configuration_details_job_environment_type" {
  default = "OCIR_CONTAINER"
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_infrastructure_configuration_details_block_storage_size_in_gbs" {
  default = 10
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_infrastructure_configuration_details_job_infrastructure_type" {
  default = "STANDALONE"
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_infrastructure_configuration_details_job_shape_config_details_cpu_baseline" {
  default = "BASELINE_1_8"
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_infrastructure_configuration_details_job_shape_config_details_memory_in_gbs" {
  default = 1.0
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_infrastructure_configuration_details_job_shape_config_details_ocpus" {
  default = 1.0
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_infrastructure_configuration_details_network_configuration_network_type" {
  default = "CUSTOM_NETWORK"
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_infrastructure_configuration_details_resource_configuration_resource_limit_configuration_memory_in_gbs" {
  default = 1.0
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_infrastructure_configuration_details_resource_configuration_resource_limit_configuration_ocpus" {
  default = 1.0
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_infrastructure_configuration_details_resource_configuration_resource_request_configuration_gpus" {
  default = 10
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_infrastructure_configuration_details_resource_configuration_resource_request_configuration_memory_in_gbs" {
  default = 1.0
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_infrastructure_configuration_details_resource_configuration_resource_request_configuration_ocpus" {
  default = 1.0
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_minimum_success_replicas" {
  default = 10
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_name" {
  default = "name"
}

variable "job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_replicas" {
  default = 10
}

variable "job_run_job_node_configuration_override_details_job_node_type" {
  default = "MULTI_NODE"
}

variable "job_run_job_node_configuration_override_details_maximum_runtime_in_minutes" {
  default = 10
}

variable "job_run_job_node_configuration_override_details_startup_order" {
  default = "IN_ORDER"
}

variable "job_run_job_run_retention_period_in_days_override" {
  default = 10
}

variable "job_run_job_storage_mount_configuration_override_details_list_bucket" {
  default = "bucket"
}

variable "job_run_job_storage_mount_configuration_override_details_list_destination_directory_name" {
  default = "destinationDirectoryName"
}

variable "job_run_job_storage_mount_configuration_override_details_list_destination_path" {
  default = "destinationPath"
}

variable "job_run_job_storage_mount_configuration_override_details_list_namespace" {
  default = "namespace"
}

variable "job_run_job_storage_mount_configuration_override_details_list_prefix" {
  default = "prefix"
}

variable "job_run_job_storage_mount_configuration_override_details_list_storage_type" {
  default = "FILE_STORAGE"
}

variable "job_run_opc_parent_rpt_url" {
  default = "opcParentRptUrl"
}

variable "job_run_state" {
  default = "AVAILABLE"
}



provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

resource "oci_datascience_job_run" "test_job_run" {
  #Required
  compartment_id = var.compartment_id
  job_id         = oci_datascience_job.test_job.id
  project_id     = oci_datascience_project.test_project.id

  #Optional
  defined_tags  = tomap({ oci_identity_tag_namespace.tag-namespace1.name.oci_identity_tag.tag1.name = var.job_run_defined_tags_value })
  display_name  = var.job_run_display_name
  freeform_tags = var.job_run_freeform_tags
  job_configuration_override_details {
    #Required
    job_type = var.job_run_job_configuration_override_details_job_type

    #Optional
    command_line_arguments     = var.job_run_job_configuration_override_details_command_line_arguments
    environment_variables      = var.job_run_job_configuration_override_details_environment_variables
    maximum_runtime_in_minutes = var.job_run_job_configuration_override_details_maximum_runtime_in_minutes
    startup_probe_details {
      #Required
      command              = var.job_run_job_configuration_override_details_startup_probe_details_command
      job_probe_check_type = var.job_run_job_configuration_override_details_startup_probe_details_job_probe_check_type

      #Optional
      failure_threshold        = var.job_run_job_configuration_override_details_startup_probe_details_failure_threshold
      initial_delay_in_seconds = var.job_run_job_configuration_override_details_startup_probe_details_initial_delay_in_seconds
      period_in_seconds        = var.job_run_job_configuration_override_details_startup_probe_details_period_in_seconds
    }
  }
  job_environment_configuration_override_details {
    #Required
    image                = var.job_run_job_environment_configuration_override_details_image
    job_environment_type = var.job_run_job_environment_configuration_override_details_job_environment_type

    #Optional
    cmd                = var.job_run_job_environment_configuration_override_details_cmd
    entrypoint         = var.job_run_job_environment_configuration_override_details_entrypoint
    image_digest       = var.job_run_job_environment_configuration_override_details_image_digest
    image_signature_id = oci_datascience_image_signature.test_image_signature.id
  }
  job_infrastructure_configuration_override_details {
    #Required
    job_infrastructure_type = var.job_run_job_infrastructure_configuration_override_details_job_infrastructure_type

    #Optional
    block_storage_size_in_gbs = var.job_run_job_infrastructure_configuration_override_details_block_storage_size_in_gbs
    capacity_reservation_id   = oci_datascience_capacity_reservation.test_capacity_reservation.id
    compute_target_id         = oci_datascience_compute_target.test_compute_target.id
    job_shape_config_details {

      #Optional
      cpu_baseline  = var.job_run_job_infrastructure_configuration_override_details_job_shape_config_details_cpu_baseline
      memory_in_gbs = var.job_run_job_infrastructure_configuration_override_details_job_shape_config_details_memory_in_gbs
      ocpus         = var.job_run_job_infrastructure_configuration_override_details_job_shape_config_details_ocpus
    }
    network_configuration {
      #Required
      network_type = var.job_run_job_infrastructure_configuration_override_details_network_configuration_network_type

      #Optional
      subnet_id = oci_core_subnet.test_subnet.id
    }
    resource_configuration {

      #Optional
      resource_limit_configuration {

        #Optional
        memory_in_gbs = var.job_run_job_infrastructure_configuration_override_details_resource_configuration_resource_limit_configuration_memory_in_gbs
        ocpus         = var.job_run_job_infrastructure_configuration_override_details_resource_configuration_resource_limit_configuration_ocpus
      }
      resource_request_configuration {

        #Optional
        gpus          = var.job_run_job_infrastructure_configuration_override_details_resource_configuration_resource_request_configuration_gpus
        memory_in_gbs = var.job_run_job_infrastructure_configuration_override_details_resource_configuration_resource_request_configuration_memory_in_gbs
        ocpus         = var.job_run_job_infrastructure_configuration_override_details_resource_configuration_resource_request_configuration_ocpus
      }
    }
    shape_name = oci_core_shape.test_shape.name
    subnet_id  = oci_core_subnet.test_subnet.id
  }
  job_log_configuration_override_details {

    #Optional
    enable_auto_log_creation = var.job_run_job_log_configuration_override_details_enable_auto_log_creation
    enable_logging           = var.job_run_job_log_configuration_override_details_enable_logging
    log_group_id             = oci_logging_log_group.test_log_group.id
    log_id                   = oci_apm_traces_log.test_log.id
  }
  job_node_configuration_override_details {
    #Required
    job_node_type = var.job_run_job_node_configuration_override_details_job_node_type

    #Optional
    job_network_configuration {
      #Required
      job_network_type = var.job_run_job_node_configuration_override_details_job_network_configuration_job_network_type

      #Optional
      subnet_id = oci_core_subnet.test_subnet.id
    }
    job_node_group_configuration_details_list {
      #Required
      name = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_name

      #Optional
      job_configuration_details {
        #Required
        job_type = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_configuration_details_job_type

        #Optional
        command_line_arguments     = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_configuration_details_command_line_arguments
        environment_variables      = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_configuration_details_environment_variables
        maximum_runtime_in_minutes = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_configuration_details_maximum_runtime_in_minutes
        startup_probe_details {
          #Required
          command              = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_configuration_details_startup_probe_details_command
          job_probe_check_type = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_configuration_details_startup_probe_details_job_probe_check_type

          #Optional
          failure_threshold        = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_configuration_details_startup_probe_details_failure_threshold
          initial_delay_in_seconds = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_configuration_details_startup_probe_details_initial_delay_in_seconds
          period_in_seconds        = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_configuration_details_startup_probe_details_period_in_seconds
        }
      }
      job_environment_configuration_details {
        #Required
        image                = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_environment_configuration_details_image
        job_environment_type = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_environment_configuration_details_job_environment_type

        #Optional
        cmd                = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_environment_configuration_details_cmd
        entrypoint         = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_environment_configuration_details_entrypoint
        image_digest       = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_environment_configuration_details_image_digest
        image_signature_id = oci_datascience_image_signature.test_image_signature.id
      }
      job_infrastructure_configuration_details {
        #Required
        job_infrastructure_type = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_infrastructure_configuration_details_job_infrastructure_type

        #Optional
        block_storage_size_in_gbs = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_infrastructure_configuration_details_block_storage_size_in_gbs
        capacity_reservation_id   = oci_datascience_capacity_reservation.test_capacity_reservation.id
        compute_target_id         = oci_datascience_compute_target.test_compute_target.id
        job_shape_config_details {

          #Optional
          cpu_baseline  = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_infrastructure_configuration_details_job_shape_config_details_cpu_baseline
          memory_in_gbs = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_infrastructure_configuration_details_job_shape_config_details_memory_in_gbs
          ocpus         = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_infrastructure_configuration_details_job_shape_config_details_ocpus
        }
        network_configuration {
          #Required
          network_type = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_infrastructure_configuration_details_network_configuration_network_type

          #Optional
          subnet_id = oci_core_subnet.test_subnet.id
        }
        resource_configuration {

          #Optional
          resource_limit_configuration {

            #Optional
            memory_in_gbs = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_infrastructure_configuration_details_resource_configuration_resource_limit_configuration_memory_in_gbs
            ocpus         = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_infrastructure_configuration_details_resource_configuration_resource_limit_configuration_ocpus
          }
          resource_request_configuration {

            #Optional
            gpus          = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_infrastructure_configuration_details_resource_configuration_resource_request_configuration_gpus
            memory_in_gbs = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_infrastructure_configuration_details_resource_configuration_resource_request_configuration_memory_in_gbs
            ocpus         = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_job_infrastructure_configuration_details_resource_configuration_resource_request_configuration_ocpus
          }
        }
        shape_name = oci_core_shape.test_shape.name
        subnet_id  = oci_core_subnet.test_subnet.id
      }
      minimum_success_replicas = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_minimum_success_replicas
      replicas                 = var.job_run_job_node_configuration_override_details_job_node_group_configuration_details_list_replicas
    }
    maximum_runtime_in_minutes = var.job_run_job_node_configuration_override_details_maximum_runtime_in_minutes
    startup_order              = var.job_run_job_node_configuration_override_details_startup_order
  }
  job_run_retention_period_in_days_override = var.job_run_job_run_retention_period_in_days_override
  job_storage_mount_configuration_override_details_list {
    #Required
    destination_directory_name = var.job_run_job_storage_mount_configuration_override_details_list_destination_directory_name
    storage_type               = var.job_run_job_storage_mount_configuration_override_details_list_storage_type

    #Optional
    bucket           = var.job_run_job_storage_mount_configuration_override_details_list_bucket
    destination_path = var.job_run_job_storage_mount_configuration_override_details_list_destination_path
    export_id        = oci_file_storage_export.test_export.id
    mount_target_id  = oci_file_storage_mount_target.test_mount_target.id
    namespace        = var.job_run_job_storage_mount_configuration_override_details_list_namespace
    prefix           = var.job_run_job_storage_mount_configuration_override_details_list_prefix
  }
  opc_parent_rpt_url = var.job_run_opc_parent_rpt_url
}

data "oci_datascience_job_runs" "test_job_runs" {
  #Required
  compartment_id = var.compartment_id

  #Optional
  created_by   = var.job_run_created_by
  display_name = var.job_run_display_name
  id           = var.job_run_id
  job_id       = oci_datascience_job.test_job.id
  state        = var.job_run_state
}

