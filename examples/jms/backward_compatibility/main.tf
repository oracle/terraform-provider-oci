# Copyright (c) 2026, Oracle and/or its affiliates. All rights reserved.
# Licensed under the Mozilla Public License v2.0

# The workflow tool supplies the required_providers block for each test phase.
variable "region" {
  type = string
}

variable "fleet_ocid" {
  type = string
}

variable "auth" {
  type    = string
  default = "SecurityToken"
}

variable "config_file_profile" {
  type    = string
  default = "terraform-federation-test"
}

variable "execution_recurrences" {
  type        = string
  default     = "DTSTART=20300101T090000Z;RRULE:FREQ=DAILY;COUNT=2"
  description = "Use a future start time so the workflow destroys the schedule before it executes."
}

provider "oci" {
  region              = var.region
  auth                = var.auth
  config_file_profile = var.config_file_profile
}

# Existing configurations omit the JMS 11 work_request_id filter. Exercise that
# configuration with both the released provider and the development provider.
data "oci_jms_fleet_crypto_analysis_results" "existing" {
  fleet_id = var.fleet_ocid
}

data "oci_jms_fleet_java_migration_analysis_results" "existing" {
  fleet_id = var.fleet_ocid
}

data "oci_jms_fleet_performance_tuning_analysis_results" "existing" {
  fleet_id = var.fleet_ocid
}

data "oci_jms_fleet_export_setting" "existing" {
  fleet_id = var.fleet_ocid
}

# Use a task type available before JMS 11 to verify that a resource created by
# the released provider refreshes without changes under the development provider.
resource "oci_jms_task_schedule" "existing" {
  fleet_id              = var.fleet_ocid
  execution_recurrences = var.execution_recurrences

  task_details {
    task_type = "SCAN_LIBRARY"

    scan_library_task_request {
      is_dynamic_scan = false
    }
  }
}

data "oci_jms_task_schedule" "existing" {
  fleet_id         = var.fleet_ocid
  task_schedule_id = oci_jms_task_schedule.existing.id
}

data "oci_jms_task_schedules" "existing" {
  fleet_id   = var.fleet_ocid
  depends_on = [oci_jms_task_schedule.existing]
}

output "crypto_analysis_result_count" {
  value = length(data.oci_jms_fleet_crypto_analysis_results.existing.crypto_analysis_result_collection[0].items)
}

output "java_migration_analysis_result_count" {
  value = length(data.oci_jms_fleet_java_migration_analysis_results.existing.java_migration_analysis_result_collection[0].items)
}

output "performance_tuning_analysis_result_count" {
  value = length(data.oci_jms_fleet_performance_tuning_analysis_results.existing.performance_tuning_analysis_result_collection[0].items)
}

output "exports_enabled" {
  value = data.oci_jms_fleet_export_setting.existing.is_enabled
}

output "task_schedule_count" {
  value = length(data.oci_jms_task_schedules.existing.task_schedule_collection[0].items)
}

output "task_schedule_id" {
  value = data.oci_jms_task_schedule.existing.id
}
