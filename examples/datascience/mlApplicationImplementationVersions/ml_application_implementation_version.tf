// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "ml_application_implementation_version_state" {
  default = "AVAILABLE"
}



provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

data "oci_datascience_ml_application_implementation_versions" "test_ml_application_implementation_versions" {
  #Required
  ml_application_implementation_id = oci_datascience_ml_application_implementation.test_ml_application_implementation.id

  #Optional
  state = var.ml_application_implementation_version_state
}

