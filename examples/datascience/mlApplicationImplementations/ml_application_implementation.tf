// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "compartment_id" {}
variable "ml_application_implementation_allowed_migration_destinations" {
  default = []
}

variable "ml_application_implementation_compartment_id_in_subtree" {
  default = false
}

variable "ml_application_implementation_defined_tags_value" {
  default = "value"
}

variable "ml_application_implementation_freeform_tags" {
  default = { "Department" = "Finance" }
}

variable "ml_application_implementation_logging_aggregated_instance_view_log_enable_logging" {
  default = false
}

variable "ml_application_implementation_logging_implementation_log_enable_logging" {
  default = false
}

variable "ml_application_implementation_logging_trigger_log_enable_logging" {
  default = false
}

variable "ml_application_implementation_name" {
  default = "name"
}

variable "ml_application_implementation_state" {
  default = "AVAILABLE"
}



provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

resource "oci_datascience_ml_application_implementation" "test_ml_application_implementation" {
  #Required
  compartment_id    = var.compartment_id
  ml_application_id = oci_datascience_ml_application.test_ml_application.id
  name              = var.ml_application_implementation_name

  #Optional
  allowed_migration_destinations = var.ml_application_implementation_allowed_migration_destinations
  defined_tags                   = tomap({ oci_identity_tag_namespace.tag-namespace1.name.oci_identity_tag.tag1.name = var.ml_application_implementation_defined_tags_value })
  freeform_tags                  = var.ml_application_implementation_freeform_tags
  logging {

    #Optional
    aggregated_instance_view_log {

      #Optional
      enable_logging = var.ml_application_implementation_logging_aggregated_instance_view_log_enable_logging
      log_group_id   = oci_logging_log_group.test_log_group.id
      log_id         = oci_apm_traces_log.test_log.id
    }
    implementation_log {

      #Optional
      enable_logging = var.ml_application_implementation_logging_implementation_log_enable_logging
      log_group_id   = oci_logging_log_group.test_log_group.id
      log_id         = oci_apm_traces_log.test_log.id
    }
    trigger_log {

      #Optional
      enable_logging = var.ml_application_implementation_logging_trigger_log_enable_logging
      log_group_id   = oci_logging_log_group.test_log_group.id
      log_id         = oci_apm_traces_log.test_log.id
    }
  }
}

data "oci_datascience_ml_application_implementations" "test_ml_application_implementations" {
  #Required
  compartment_id = var.compartment_id

  #Optional
  compartment_id_in_subtree        = var.ml_application_implementation_compartment_id_in_subtree
  ml_application_id                = oci_datascience_ml_application.test_ml_application.id
  ml_application_implementation_id = oci_datascience_ml_application_implementation.test_ml_application_implementation.id
  name                             = var.ml_application_implementation_name
  state                            = var.ml_application_implementation_state
}

