// Copyright (c) 2026, Oracle and/or its affiliates.
// Licensed under the Mozilla Public License v2.0

// Use only existing provider functionality: the workflow first applies this
// configuration with the released provider, then plans with the local provider.
// TERSI supplies required_providers_block.tf for both phases.

variable "tenancy_ocid" {
  type        = string
  description = "Test tenancy authorized for Usage API and scheduled reports."
}

variable "region" {
  type        = string
  description = "Usage API region where the existing scheduled run is accessible."
}

variable "time_usage_started" {
  type        = string
  description = "Fixed UTC start of a historical usage interval, at midnight, in RFC 3339 format."
  default     = "2020-01-01T00:00:00.000Z"
}

variable "time_usage_ended" {
  type        = string
  description = "Fixed UTC end of the usage interval, at midnight and after its start, in RFC 3339 format."
  default     = "2020-01-02T00:00:00.000Z"
}

variable "schedule_name" {
  type        = string
  description = "Unique name for the disposable Cost Analysis schedule created and deleted by this test."
  default     = "tf-bc-metering-schedule"
}

variable "schedule_time_scheduled" {
  type        = string
  description = "Fixed future RFC 3339 start time, comfortably after this test will finish. Do not use timestamp()."
  // Fixed for this test run. Override before this date becomes current or past.
  default = "2026-11-12T00:00:00Z"
}

variable "result_location_bucket" {
  type        = string
  description = "Existing test bucket in result_location_region. Default matches ../schedule; override for your tenancy."
  default     = "costCsv"
}

variable "result_location_namespace" {
  type        = string
  description = "Object Storage namespace containing result_location_bucket. Default matches ../schedule."
  default     = "r1uoqjtybbv4"
}

variable "result_location_region" {
  type        = string
  description = "Destination bucket region. Default matches ../schedule and is independent of the provider region."
  default     = "us-seattle-1"
}

variable "scheduled_run_id" {
  type        = string
  description = "OCID of an existing completed scheduled run in the test tenancy and region, with a retained parent schedule."
}

provider "oci" {
  region              = var.region
  auth                = "SecurityToken"
  config_file_profile = "terraform-federation-test"
}

// Exercise the existing usage resource without invoice-specific inputs.
resource "oci_metering_computation_usage" "test_usage" {
  tenant_id          = var.tenancy_ocid
  time_usage_started = var.time_usage_started
  time_usage_ended   = var.time_usage_ended
  granularity        = "DAILY"
  query_type         = "COST"
  group_by           = ["service"]
}

// Omitting report_type preserves the legacy Cost Analysis behavior.
// Keep the start time fixed across every phase to avoid replacement plans.
resource "oci_metering_computation_schedule" "test_schedule" {
  compartment_id       = var.tenancy_ocid
  name                 = var.schedule_name
  time_scheduled       = var.schedule_time_scheduled
  schedule_recurrences = "DAILY"
  output_file_format   = "CSV"

  query_properties {
    granularity = "DAILY"
    query_type  = "COST"
    group_by    = ["service"]

    date_range {
      date_range_type         = "DYNAMIC"
      dynamic_date_range_type = "LAST_7_DAYS"
    }
  }

  result_location {
    location_type = "OBJECT_STORAGE"
    bucket        = var.result_location_bucket
    namespace     = var.result_location_namespace
    region        = var.result_location_region
  }
}

data "oci_metering_computation_schedule" "test_schedule" {
  schedule_id = oci_metering_computation_schedule.test_schedule.id
}

// Read an existing completed run instead of waiting for the new schedule to run.
// These data sources do not manage or delete the existing run or its schedule.
data "oci_metering_computation_scheduled_run" "test_scheduled_run" {
  scheduled_run_id = var.scheduled_run_id
}

data "oci_metering_computation_scheduled_runs" "test_scheduled_runs" {
  schedule_id = data.oci_metering_computation_scheduled_run.test_scheduled_run.schedule_id
}
