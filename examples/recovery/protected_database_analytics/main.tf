// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "compartment_id" {}
variable "protected_database_analytic_group_by" {
  type    = list(string)
  default = []
}

variable "protected_database_analytic_metric_name" {
  type    = list(string)
  default = ["COUNT"]
}

variable "protected_database_analytic_should_include_deleted" {
  default = false
}

provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

data "oci_recovery_protected_database_analytics" "test_protected_database_analytics" {

  #Optional
  compartment_id         = var.compartment_id
  group_by               = var.protected_database_analytic_group_by
  metric_name            = var.protected_database_analytic_metric_name
  should_include_deleted = var.protected_database_analytic_should_include_deleted
}

