// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "compartment_id" {}
variable "ml_application_instance_auth_configuration_type" {
  default = "IAM"
}

variable "ml_application_instance_configuration_key" {
  default = "key"
}

variable "ml_application_instance_configuration_value" {
  default = "value"
}

variable "ml_application_instance_defined_tags_value" {
  default = "value"
}

variable "ml_application_instance_display_name" {
  default = "displayName"
}

variable "ml_application_instance_freeform_tags" {
  default = { "Department" = "Finance" }
}

variable "ml_application_instance_is_enabled" {
  default = false
}

variable "ml_application_instance_state" {
  default = "AVAILABLE"
}



provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

resource "oci_datascience_ml_application_instance" "test_ml_application_instance" {
  #Required
  compartment_id                   = var.compartment_id
  ml_application_id                = oci_datascience_ml_application.test_ml_application.id
  ml_application_implementation_id = oci_datascience_ml_application_implementation.test_ml_application_implementation.id

  #Optional
  auth_configuration {
    #Required
    type = var.ml_application_instance_auth_configuration_type
  }
  configuration {
    #Required
    key = var.ml_application_instance_configuration_key

    #Optional
    value = var.ml_application_instance_configuration_value
  }
  defined_tags  = tomap({ oci_identity_tag_namespace.tag-namespace1.name.oci_identity_tag.tag1.name = var.ml_application_instance_defined_tags_value })
  display_name  = var.ml_application_instance_display_name
  freeform_tags = var.ml_application_instance_freeform_tags
  is_enabled    = var.ml_application_instance_is_enabled
}

data "oci_datascience_ml_application_instances" "test_ml_application_instances" {
  #Required
  compartment_id = var.compartment_id

  #Optional
  display_name      = var.ml_application_instance_display_name
  ml_application_id = oci_datascience_ml_application.test_ml_application.id
  state             = var.ml_application_instance_state
}

