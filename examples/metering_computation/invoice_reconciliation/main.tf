// Copyright (c) 2026, Oracle and/or its affiliates.
// Licensed under the Mozilla Public License v2.0

// Set these inputs in terraform.tfvars or through TF_VAR_ environment variables.
variable "tenancy_ocid" {
  type = string
}

variable "region" {
  type = string
}

variable "invoice_id" {
  type        = string
  description = "Billing invoice OCID, beginning with ocid1.ocs-billing-invoice."
  default = "1234"
}

variable "time_usage_started" {
  type = string
  default = "2020-01-01T00:00:00.000Z"
}

variable "time_usage_ended" {
  type = string
  default = "2020-01-02T00:00:00.000Z"
}

provider "oci" {
  auth                = "SecurityToken"
  config_file_profile = "terraform-federation-test"
}

resource "oci_metering_computation_usage" "invoice_reconciliation" {
  # Required API inputs. Invoice selection is driven by the filter below.
  tenant_id          = var.tenancy_ocid
  time_usage_started = var.time_usage_started
  time_usage_ended   = var.time_usage_ended
  granularity        = "MONTHLY"

  #Optional
  compartment_depth = 1

  # Query invoice costs, grouped by invoice and service.
  query_type = "COST"
  group_by   = ["invoiceId", "service"]

  filter = jsonencode({
    operator = "AND"
    dimensions = [
      {
        key   = "invoiceId"
        value = "${var.invoice_id}"
      }
    ]
  })
}
