// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "trail_ocid" {}
variable "target_ocid" {}

variable "audit_trail_trail_deviation_deviation_type" {
  default = "STATUS_DEVIATION"
}

provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

data "oci_data_safe_audit_trail_trail_deviations" "test_audit_trail_trail_deviations" {
  # Required
  audit_trail_id = var.trail_ocid

  # Optional
  deviation_type     = var.audit_trail_trail_deviation_deviation_type
  target_database_id = var.target_ocid
}
