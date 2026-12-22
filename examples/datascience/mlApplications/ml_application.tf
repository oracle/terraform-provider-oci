// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "compartment_id" {}
variable "ml_application_compartment_id_in_subtree" {
  default = false
}

variable "ml_application_defined_tags_value" {
  default = "value"
}

variable "ml_application_description" {
  default = "description"
}

variable "ml_application_freeform_tags" {
  default = { "Department" = "Finance" }
}

variable "ml_application_name" {
  default = "name"
}

variable "ml_application_state" {
  default = "AVAILABLE"
}



provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

resource "oci_datascience_ml_application" "test_ml_application" {
  #Required
  compartment_id = var.compartment_id
  name           = var.ml_application_name

  #Optional
  defined_tags  = tomap({ oci_identity_tag_namespace.tag-namespace1.name.oci_identity_tag.tag1.name = var.ml_application_defined_tags_value })
  description   = var.ml_application_description
  freeform_tags = var.ml_application_freeform_tags
}

data "oci_datascience_ml_applications" "test_ml_applications" {
  #Required
  compartment_id = var.compartment_id

  #Optional
  compartment_id_in_subtree = var.ml_application_compartment_id_in_subtree
  ml_application_id         = oci_datascience_ml_application.test_ml_application.id
  name                      = var.ml_application_name
  state                     = var.ml_application_state
}

