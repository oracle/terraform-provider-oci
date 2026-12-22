// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "compartment_id" {}
variable "compute_target_compute_configuration_details_compute_type" {
  default = "MANAGED_COMPUTE_CLUSTER"
}

variable "compute_target_compute_configuration_details_instance_configuration_boot_volume_size_in_gbs" {
  default = 10
}

variable "compute_target_compute_configuration_details_instance_configuration_capacity_reservation_ids" {
  default = []
}

variable "compute_target_compute_configuration_details_instance_configuration_instance_shape" {
  default = "instanceShape"
}

variable "compute_target_compute_configuration_details_instance_configuration_instance_shape_details_memory_in_gbs" {
  default = 1.0
}

variable "compute_target_compute_configuration_details_instance_configuration_instance_shape_details_ocpus" {
  default = 1.0
}

variable "compute_target_compute_configuration_details_instance_configuration_network_configuration_details_network_type" {
  default = "CUSTOM_NETWORK"
}

variable "compute_target_compute_configuration_details_instance_configuration_network_configuration_details_subnet_ids" {
  default = []
}

variable "compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_auto_scaling_policy_type" {
  default = "THRESHOLD"
}

variable "compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_initial_instance_count" {
  default = 10
}

variable "compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_maximum_instance_count" {
  default = 10
}

variable "compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_minimum_instance_count" {
  default = 10
}

variable "compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_rules_metric_expression_rule_type" {
  default = "PREDEFINED_EXPRESSION"
}

variable "compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_rules_metric_type" {
  default = "CPU_UTILIZATION"
}

variable "compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_instance_count_adjustment" {
  default = 10
}

variable "compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_pending_duration" {
  default = "pendingDuration"
}

variable "compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_query" {
  default = "query"
}

variable "compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_scaling_configuration_type" {
  default = "THRESHOLD"
}

variable "compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_threshold" {
  default = 10
}

variable "compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_instance_count_adjustment" {
  default = 10
}

variable "compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_pending_duration" {
  default = "pendingDuration"
}

variable "compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_query" {
  default = "query"
}

variable "compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_scaling_configuration_type" {
  default = "THRESHOLD"
}

variable "compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_threshold" {
  default = 10
}

variable "compute_target_compute_configuration_details_scaling_policy_cool_down_in_seconds" {
  default = 10
}

variable "compute_target_compute_configuration_details_scaling_policy_instance_count" {
  default = 10
}

variable "compute_target_compute_configuration_details_scaling_policy_is_enabled" {
  default = false
}

variable "compute_target_compute_configuration_details_scaling_policy_policy_type" {
  default = "FIXED_SIZE"
}

variable "compute_target_defined_tags_value" {
  default = "value"
}

variable "compute_target_description" {
  default = "description"
}

variable "compute_target_display_name" {
  default = "displayName"
}

variable "compute_target_freeform_tags" {
  default = { "Department" = "Finance" }
}

variable "compute_target_id" {
  default = "id"
}

variable "compute_target_metadata" {
  default = "metadata"
}

variable "compute_target_state" {
  default = "AVAILABLE"
}



provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

resource "oci_datascience_compute_target" "test_compute_target" {
  #Required
  compartment_id = var.compartment_id
  compute_configuration_details {
    #Required
    compute_type = var.compute_target_compute_configuration_details_compute_type
    instance_configuration {
      #Required
      instance_shape = var.compute_target_compute_configuration_details_instance_configuration_instance_shape

      #Optional
      boot_volume_size_in_gbs  = var.compute_target_compute_configuration_details_instance_configuration_boot_volume_size_in_gbs
      capacity_reservation_ids = var.compute_target_compute_configuration_details_instance_configuration_capacity_reservation_ids
      instance_shape_details {

        #Optional
        memory_in_gbs = var.compute_target_compute_configuration_details_instance_configuration_instance_shape_details_memory_in_gbs
        ocpus         = var.compute_target_compute_configuration_details_instance_configuration_instance_shape_details_ocpus
      }
      network_configuration_details {
        #Required
        network_type = var.compute_target_compute_configuration_details_instance_configuration_network_configuration_details_network_type

        #Optional
        subnet_ids = var.compute_target_compute_configuration_details_instance_configuration_network_configuration_details_subnet_ids
      }
    }

    #Optional
    scaling_policy {
      #Required
      policy_type = var.compute_target_compute_configuration_details_scaling_policy_policy_type

      #Optional
      auto_scaling_policies {
        #Required
        auto_scaling_policy_type = var.compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_auto_scaling_policy_type
        initial_instance_count   = var.compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_initial_instance_count
        maximum_instance_count   = var.compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_maximum_instance_count
        minimum_instance_count   = var.compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_minimum_instance_count
        rules {
          #Required
          metric_expression_rule_type = var.compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_rules_metric_expression_rule_type
          scale_in_configuration {

            #Optional
            instance_count_adjustment  = var.compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_instance_count_adjustment
            pending_duration           = var.compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_pending_duration
            query                      = var.compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_query
            scaling_configuration_type = var.compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_scaling_configuration_type
            threshold                  = var.compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_threshold
          }
          scale_out_configuration {

            #Optional
            instance_count_adjustment  = var.compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_instance_count_adjustment
            pending_duration           = var.compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_pending_duration
            query                      = var.compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_query
            scaling_configuration_type = var.compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_scaling_configuration_type
            threshold                  = var.compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_threshold
          }

          #Optional
          metric_type = var.compute_target_compute_configuration_details_scaling_policy_auto_scaling_policies_rules_metric_type
        }
      }
      cool_down_in_seconds = var.compute_target_compute_configuration_details_scaling_policy_cool_down_in_seconds
      instance_count       = var.compute_target_compute_configuration_details_scaling_policy_instance_count
      is_enabled           = var.compute_target_compute_configuration_details_scaling_policy_is_enabled
    }
  }

  #Optional
  defined_tags  = tomap({ oci_identity_tag_namespace.tag-namespace1.name.oci_identity_tag.tag1.name = var.compute_target_defined_tags_value })
  description   = var.compute_target_description
  display_name  = var.compute_target_display_name
  freeform_tags = var.compute_target_freeform_tags
  metadata      = var.compute_target_metadata
}

data "oci_datascience_compute_targets" "test_compute_targets" {
  #Required
  compartment_id = var.compartment_id

  #Optional
  display_name = var.compute_target_display_name
  id           = var.compute_target_id
  state        = var.compute_target_state
}

