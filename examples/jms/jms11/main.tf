# Copyright (c) 2026, Oracle and/or its affiliates. All rights reserved.
# Licensed under the Mozilla Public License v2.0

# The workflow tool supplies the required_providers block.
variable "region" {
  type = string
}

variable "fleet_ocid" {
  type = string
}

variable "analytic_bucket_name" {
  type = string
}

variable "analytic_bucket_namespace" {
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
  description = "Use a future start time so the workflow can destroy the schedule before it executes."
}

provider "oci" {
  region              = var.region
  auth                = var.auth
  config_file_profile = var.config_file_profile
}

resource "oci_jms_fleet_label" "example" {
  fleet_id     = var.fleet_ocid
  display_name = "Terraform JMS 11 example"
  description  = "Applications whose names start with prod"

  rule_sets {
    rules {
      attribute = "NAME"
      operator  = "STARTS_WITH"
      value     = "prod"
    }
  }
}

data "oci_jms_fleet_label" "example" {
  fleet_id  = var.fleet_ocid
  label_key = oci_jms_fleet_label.example.label_key
}

data "oci_jms_fleet_labels" "example" {
  fleet_id = var.fleet_ocid

  filter {
    name   = "label_key"
    values = [oci_jms_fleet_label.example.label_key]
  }
}

resource "oci_jms_task_schedule" "example" {
  fleet_id              = var.fleet_ocid
  execution_recurrences = var.execution_recurrences

  task_details {
    task_type = "EXPORT_DATA"

    export_data_task_request {
      display_name                 = "Terraform JMS 11 scheduled export"
      export_duration              = "LAST_30_DAYS"
      export_resources             = "MANAGED_INSTANCE_JAVA_RUNTIME_APPLICATION_LIBRARY"
      is_cross_region_acknowledged = false
      target_bucket_name           = var.analytic_bucket_name
      target_bucket_namespace      = var.analytic_bucket_namespace
      target_bucket_region         = var.region

      export_data_filters {
        application_labels         = [oci_jms_fleet_label.example.display_name]
        library_name_contains      = ["logging"]
        library_name_equal_to      = ["log4j"]
        cvss_score_greater_than    = 7
        cvss_score_less_than       = 10
        security_statuses          = ["UP_TO_DATE"]
        vulnerability_key_contains = ["CVE-"]
        vulnerability_key_equal_to = ["CVE-2026-1234"]
      }
    }
  }
}

data "oci_jms_task_schedule" "example" {
  fleet_id         = var.fleet_ocid
  task_schedule_id = oci_jms_task_schedule.example.id
}

data "oci_jms_task_schedules" "example" {
  fleet_id = var.fleet_ocid
  id       = oci_jms_task_schedule.example.id
}

output "label_key" {
  value = data.oci_jms_fleet_label.example.label_key
}

output "matching_label_count" {
  value = length(data.oci_jms_fleet_labels.example.label_collection[0].items)
}

output "task_schedule_id" {
  value = data.oci_jms_task_schedule.example.id
}

output "matching_task_schedule_count" {
  value = length(data.oci_jms_task_schedules.example.task_schedule_collection[0].items)
}
