// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "compartment_id" {}
variable "model_group_model_created_by" {
  default = "createdBy"
}

variable "model_group_model_display_name" {
  default = "displayName"
}

variable "model_group_model_id" {
  default = "id"
}

variable "model_group_model_state" {
  default = "AVAILABLE"
}



provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

data "oci_datascience_model_group_models" "test_model_group_models" {
  #Required
  compartment_id = var.compartment_id
  model_group_id = oci_datascience_model_group.test_model_group.id

  #Optional
  created_by   = var.model_group_model_created_by
  display_name = var.model_group_model_display_name
  id           = var.model_group_model_id
  state        = var.model_group_model_state
}

