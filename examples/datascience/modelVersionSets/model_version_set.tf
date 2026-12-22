// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "compartment_id" {}
variable "model_version_set_category" {
  default = "USER"
}

variable "model_version_set_created_by" {
  default = "createdBy"
}

variable "model_version_set_defined_tags_value" {
  default = "value"
}

variable "model_version_set_description" {
  default = "description"
}

variable "model_version_set_freeform_tags" {
  default = { "Department" = "Finance" }
}

variable "model_version_set_id" {
  default = "id"
}

variable "model_version_set_name" {
  default = "name"
}

variable "model_version_set_state" {
  default = "AVAILABLE"
}



provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

resource "oci_datascience_model_version_set" "test_model_version_set" {
  #Required
  compartment_id = var.compartment_id
  name           = var.model_version_set_name
  project_id     = oci_datascience_project.test_project.id

  #Optional
  defined_tags  = tomap({ oci_identity_tag_namespace.tag-namespace1.name.oci_identity_tag.tag1.name = var.model_version_set_defined_tags_value })
  description   = var.model_version_set_description
  freeform_tags = var.model_version_set_freeform_tags
}

data "oci_datascience_model_version_sets" "test_model_version_sets" {
  #Required
  compartment_id = var.compartment_id

  #Optional
  category   = var.model_version_set_category
  created_by = var.model_version_set_created_by
  id         = var.model_version_set_id
  name       = var.model_version_set_name
  project_id = oci_datascience_project.test_project.id
  state      = var.model_version_set_state
}

