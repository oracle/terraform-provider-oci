// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "compartment_id" {}
variable "notebook_session_created_by" {
  default = "createdBy"
}

variable "notebook_session_defined_tags_value" {
  default = "value"
}

variable "notebook_session_display_name" {
  default = "displayName"
}

variable "notebook_session_freeform_tags" {
  default = { "Department" = "Finance" }
}

variable "notebook_session_id" {
  default = "id"
}

variable "notebook_session_notebook_session_config_details_block_storage_size_in_gbs" {
  default = 10
}

variable "notebook_session_notebook_session_config_details_notebook_session_shape_config_details_cpu_baseline" {
  default = "BASELINE_1_8"
}

variable "notebook_session_notebook_session_config_details_notebook_session_shape_config_details_memory_in_gbs" {
  default = 1.0
}

variable "notebook_session_notebook_session_config_details_notebook_session_shape_config_details_ocpus" {
  default = 1.0
}

variable "notebook_session_notebook_session_config_details_shape" {
  default = "shape"
}

variable "notebook_session_notebook_session_configuration_details_block_storage_size_in_gbs" {
  default = "50"
}

variable "notebook_session_notebook_session_configuration_details_notebook_session_shape_config_details_cpu_baseline" {
  default = "BASELINE_1_8"
}

variable "notebook_session_notebook_session_configuration_details_notebook_session_shape_config_details_memory_in_gbs" {
  default = 1.0
}

variable "notebook_session_notebook_session_configuration_details_notebook_session_shape_config_details_ocpus" {
  default = 1.0
}

variable "notebook_session_notebook_session_configuration_details_shape" {
  default = "VM.Standard.E2.2"
}

variable "notebook_session_notebook_session_ingress_config_details_port_mappings_port" {
  default = 10
}

variable "notebook_session_notebook_session_ingress_config_details_port_mappings_route" {
  default = "route"
}

variable "notebook_session_notebook_session_ingress_config_details_ssh_users_pub_key" {
  default = "pubKey"
}

variable "notebook_session_notebook_session_runtime_config_details_custom_environment_variables" {
  default = "customEnvironmentVariables"
}

variable "notebook_session_notebook_session_runtime_config_details_notebook_session_git_config_details_notebook_session_git_repo_config_collection_url" {
  default = "url"
}

variable "notebook_session_notebook_session_storage_mount_configuration_details_list_bucket" {
  default = "bucket"
}

variable "notebook_session_notebook_session_storage_mount_configuration_details_list_destination_directory_name" {
  default = "destinationDirectoryName"
}

variable "notebook_session_notebook_session_storage_mount_configuration_details_list_destination_path" {
  default = "destinationPath"
}

variable "notebook_session_notebook_session_storage_mount_configuration_details_list_namespace" {
  default = "namespace"
}

variable "notebook_session_notebook_session_storage_mount_configuration_details_list_prefix" {
  default = "prefix"
}

variable "notebook_session_notebook_session_storage_mount_configuration_details_list_storage_type" {
  default = "FILE_STORAGE"
}

variable "notebook_session_state" {
  default = "ACTIVE"
}



provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

resource "oci_datascience_notebook_session" "test_notebook_session" {
  #Required
  compartment_id = var.compartment_id
  project_id     = oci_datascience_project.test_project.id

  #Optional
  defined_tags  = tomap({ oci_identity_tag_namespace.tag-namespace1.name.oci_identity_tag.tag1.name = var.notebook_session_defined_tags_value })
  display_name  = var.notebook_session_display_name
  freeform_tags = var.notebook_session_freeform_tags
  notebook_session_config_details {
    #Required
    shape = var.notebook_session_notebook_session_config_details_shape

    #Optional
    block_storage_size_in_gbs = var.notebook_session_notebook_session_config_details_block_storage_size_in_gbs
    capacity_reservation_id   = oci_datascience_capacity_reservation.test_capacity_reservation.id
    notebook_session_shape_config_details {

      #Optional
      cpu_baseline  = var.notebook_session_notebook_session_config_details_notebook_session_shape_config_details_cpu_baseline
      memory_in_gbs = var.notebook_session_notebook_session_config_details_notebook_session_shape_config_details_memory_in_gbs
      ocpus         = var.notebook_session_notebook_session_config_details_notebook_session_shape_config_details_ocpus
    }
    private_endpoint_id = oci_dataflow_private_endpoint.test_private_endpoint.id
    subnet_id           = oci_core_subnet.test_subnet.id
  }
  notebook_session_configuration_details {
    #Required
    shape     = var.notebook_session_notebook_session_configuration_details_shape
    subnet_id = oci_core_subnet.test_subnet.id

    #Optional
    block_storage_size_in_gbs = var.notebook_session_notebook_session_configuration_details_block_storage_size_in_gbs
    capacity_reservation_id   = oci_datascience_capacity_reservation.test_capacity_reservation.id
    notebook_session_shape_config_details {

      #Optional
      cpu_baseline  = var.notebook_session_notebook_session_configuration_details_notebook_session_shape_config_details_cpu_baseline
      memory_in_gbs = var.notebook_session_notebook_session_configuration_details_notebook_session_shape_config_details_memory_in_gbs
      ocpus         = var.notebook_session_notebook_session_configuration_details_notebook_session_shape_config_details_ocpus
    }
    private_endpoint_id = oci_dataflow_private_endpoint.test_private_endpoint.id
  }
  notebook_session_ingress_config_details {

    #Optional
    port_mappings {
      #Required
      port  = var.notebook_session_notebook_session_ingress_config_details_port_mappings_port
      route = var.notebook_session_notebook_session_ingress_config_details_port_mappings_route
    }
    ssh_users {
      #Required
      pub_key = var.notebook_session_notebook_session_ingress_config_details_ssh_users_pub_key
    }
  }
  notebook_session_runtime_config_details {

    #Optional
    custom_environment_variables = var.notebook_session_notebook_session_runtime_config_details_custom_environment_variables
    notebook_session_git_config_details {

      #Optional
      notebook_session_git_repo_config_collection {
        #Required
        url = var.notebook_session_notebook_session_runtime_config_details_notebook_session_git_config_details_notebook_session_git_repo_config_collection_url
      }
    }
  }
  notebook_session_storage_mount_configuration_details_list {
    #Required
    destination_directory_name = var.notebook_session_notebook_session_storage_mount_configuration_details_list_destination_directory_name
    storage_type               = var.notebook_session_notebook_session_storage_mount_configuration_details_list_storage_type

    #Optional
    bucket           = var.notebook_session_notebook_session_storage_mount_configuration_details_list_bucket
    destination_path = var.notebook_session_notebook_session_storage_mount_configuration_details_list_destination_path
    export_id        = oci_file_storage_export.test_export.id
    mount_target_id  = oci_file_storage_mount_target.test_mount_target.id
    namespace        = var.notebook_session_notebook_session_storage_mount_configuration_details_list_namespace
    prefix           = var.notebook_session_notebook_session_storage_mount_configuration_details_list_prefix
  }
}

data "oci_datascience_notebook_sessions" "test_notebook_sessions" {
  #Required
  compartment_id = var.compartment_id

  #Optional
  created_by   = var.notebook_session_created_by
  display_name = var.notebook_session_display_name
  id           = var.notebook_session_id
  project_id   = oci_datascience_project.test_project.id
  state        = var.notebook_session_state
}

