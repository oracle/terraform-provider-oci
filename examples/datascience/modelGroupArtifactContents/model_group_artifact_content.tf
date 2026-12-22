// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "model_group_artifact_content_range" {
  default = "range"
}



provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

data "oci_datascience_model_group_artifact_contents" "test_model_group_artifact_contents" {
  #Required
  model_group_id = oci_datascience_model_group.test_model_group.id

  #Optional
  range = var.model_group_artifact_content_range
}

