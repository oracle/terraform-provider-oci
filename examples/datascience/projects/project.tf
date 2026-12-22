// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "compartment_id" {}
variable "project_created_by" {
  default = "createdBy"
}

variable "project_defined_tags_value" {
  default = "value"
}

variable "project_description" {
  default = "description"
}

variable "project_display_name" {
  default = "displayName"
}

variable "project_freeform_tags" {
  default = { "Department" = "Finance" }
}

variable "project_id" {
  default = "id"
}

variable "project_state" {
  default = "ACTIVE"
}



provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

resource "oci_datascience_project" "test_project" {
  #Required
  compartment_id = var.compartment_id

  #Optional
  defined_tags  = tomap({ oci_identity_tag_namespace.tag-namespace1.name.oci_identity_tag.tag1.name = var.project_defined_tags_value })
  description   = var.project_description
  display_name  = var.project_display_name
  freeform_tags = var.project_freeform_tags
}

data "oci_datascience_projects" "test_projects" {
  #Required
  compartment_id = var.compartment_id

  #Optional
  created_by   = var.project_created_by
  display_name = var.project_display_name
  id           = var.project_id
  state        = var.project_state
}

