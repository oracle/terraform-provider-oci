// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "model_group_artifact_model_group_artifact" {
  default = "modelGroupArtifact"
}

variable "model_group_artifact_content_disposition" {
  default = "contentDisposition"
}

variable "model_group_artifact_content_length" {
  default = 10
}



provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

resource "oci_datascience_model_group_artifact" "test_model_group_artifact" {
  #Required
  model_group_artifact = var.model_group_artifact_model_group_artifact
  content_length       = var.model_group_artifact_content_length
  model_group_id       = oci_datascience_model_group.test_model_group.id

  #Optional
  content_disposition = var.model_group_artifact_content_disposition
}


