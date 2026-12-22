// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "compartment_id" {}
variable "model_group_version_history_created_by" {
  default = "createdBy"
}

variable "model_group_version_history_defined_tags_value" {
  default = "value"
}

variable "model_group_version_history_description" {
  default = "description"
}

variable "model_group_version_history_display_name" {
  default = "displayName"
}

variable "model_group_version_history_freeform_tags" {
  default = { "Department" = "Finance" }
}

variable "model_group_version_history_id" {
  default = "id"
}

variable "model_group_version_history_state" {
  default = "AVAILABLE"
}



provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

resource "oci_datascience_model_group_version_history" "test_model_group_version_history" {
  #Required
  compartment_id = var.compartment_id
  project_id     = oci_datascience_project.test_project.id

  #Optional
  defined_tags          = tomap({ oci_identity_tag_namespace.tag-namespace1.name.oci_identity_tag.tag1.name = var.model_group_version_history_defined_tags_value })
  description           = var.model_group_version_history_description
  display_name          = var.model_group_version_history_display_name
  freeform_tags         = var.model_group_version_history_freeform_tags
  latest_model_group_id = oci_datascience_model_group.test_model_group.id
}

data "oci_datascience_model_group_version_histories" "test_model_group_version_histories" {
  #Required
  compartment_id = var.compartment_id

  #Optional
  created_by   = var.model_group_version_history_created_by
  display_name = var.model_group_version_history_display_name
  id           = var.model_group_version_history_id
  project_id   = oci_datascience_project.test_project.id
  state        = var.model_group_version_history_state
}

