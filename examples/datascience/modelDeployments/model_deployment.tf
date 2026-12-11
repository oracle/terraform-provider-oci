// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "compartment_id" {}
variable "model_deployment_created_by" {
  default = "createdBy"
}

variable "model_deployment_defined_tags_value" {
  default = "value"
}

variable "model_deployment_description" {
  default = "description"
}

variable "model_deployment_display_name" {
  default = "displayName"
}

variable "model_deployment_freeform_tags" {
  default = { "Department" = "Finance" }
}

variable "model_deployment_id" {
  default = "id"
}

variable "model_deployment_model_deployment_configuration_details_deployment_type" {
  default = "SINGLE_MODEL"
}

variable "model_deployment_model_deployment_configuration_details_environment_configuration_details_cmd" {
  default = []
}

variable "model_deployment_model_deployment_configuration_details_environment_configuration_details_custom_http_endpoints_endpoint_uri_suffix" {
  default = "endpointUriSuffix"
}

variable "model_deployment_model_deployment_configuration_details_environment_configuration_details_custom_http_endpoints_http_methods" {
  default = []
}

variable "model_deployment_model_deployment_configuration_details_environment_configuration_details_default_environment_variables" {
  default = "defaultEnvironmentVariables"
}

variable "model_deployment_model_deployment_configuration_details_environment_configuration_details_entrypoint" {
  default = []
}

variable "model_deployment_model_deployment_configuration_details_environment_configuration_details_environment_configuration_type" {
  default = "DEFAULT"
}

variable "model_deployment_model_deployment_configuration_details_environment_configuration_details_environment_variables" {
  default = "environmentVariables"
}

variable "model_deployment_model_deployment_configuration_details_environment_configuration_details_health_check_port" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_environment_configuration_details_image" {
  default = "image"
}

variable "model_deployment_model_deployment_configuration_details_environment_configuration_details_image_digest" {
  default = "imageDigest"
}

variable "model_deployment_model_deployment_configuration_details_environment_configuration_details_predict_api_specification" {
  default = "predictApiSpecification"
}

variable "model_deployment_model_deployment_configuration_details_environment_configuration_details_server_port" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_bandwidth_mbps" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_infrastructure_type" {
  default = "MANAGED_COMPUTE_CLUSTER"
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_instance_configuration_capacity_reservation_ids" {
  default = []
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_instance_configuration_model_deployment_instance_shape_config_details_cpu_baseline" {
  default = "BASELINE_1_8"
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_instance_configuration_model_deployment_instance_shape_config_details_memory_in_gbs" {
  default = 1.0
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_instance_configuration_model_deployment_instance_shape_config_details_ocpus" {
  default = 1.0
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_instance_configuration_network_access_type" {
  default = "MANAGED_NETWORKING_NO_INTERNET_ACCESS"
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_maximum_bandwidth_mbps" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_model_deployment_resource_configuration_resource_limit_configuration_memory_in_gbs" {
  default = 1.0
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_model_deployment_resource_configuration_resource_limit_configuration_ocpus" {
  default = 1.0
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_model_deployment_resource_configuration_resource_request_configuration_gpus" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_model_deployment_resource_configuration_resource_request_configuration_memory_in_gbs" {
  default = 1.0
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_model_deployment_resource_configuration_resource_request_configuration_ocpus" {
  default = 1.0
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_network_configuration_network_type" {
  default = "CUSTOM_NETWORK"
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_auto_scaling_policy_type" {
  default = "THRESHOLD"
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_initial_instance_count" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_maximum_instance_count" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_minimum_instance_count" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_metric_expression_rule_type" {
  default = "TARGET_PREDEFINED_EXPRESSION"
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_metric_type" {
  default = "CPU_UTILIZATION"
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_configuration_metric_namespace" {
  default = "metricNamespace"
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_configuration_query" {
  default = "query"
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_configuration_target_scaling_configuration_type" {
  default = "THRESHOLD"
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_configuration_threshold" {
  default = 1.0
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_instance_count_adjustment" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_pending_duration" {
  default = "pendingDuration"
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_query" {
  default = "query"
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_scaling_configuration_type" {
  default = "THRESHOLD"
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_threshold" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_instance_count_adjustment" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_pending_duration" {
  default = "pendingDuration"
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_query" {
  default = "query"
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_scaling_configuration_type" {
  default = "THRESHOLD"
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_threshold" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_scale_in_policy_cool_down_in_seconds" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_scale_in_policy_instance_count_adjustment" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_scale_in_policy_pending_duration" {
  default = "pendingDuration"
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_scale_out_policy_cool_down_in_seconds" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_scale_out_policy_instance_count_adjustment" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_scale_out_policy_pending_duration" {
  default = "pendingDuration"
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_cool_down_in_seconds" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_instance_count" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_is_enabled" {
  default = false
}

variable "model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_policy_type" {
  default = "FIXED_SIZE"
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_bandwidth_mbps" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_instance_configuration_capacity_reservation_ids" {
  default = []
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_instance_configuration_model_deployment_instance_shape_config_details_cpu_baseline" {
  default = "BASELINE_1_8"
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_instance_configuration_model_deployment_instance_shape_config_details_memory_in_gbs" {
  default = 1.0
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_instance_configuration_model_deployment_instance_shape_config_details_ocpus" {
  default = 1.0
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_instance_configuration_network_access_type" {
  default = "MANAGED_NETWORKING_NO_INTERNET_ACCESS"
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_maximum_bandwidth_mbps" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_auto_scaling_policy_type" {
  default = "THRESHOLD"
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_initial_instance_count" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_maximum_instance_count" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_minimum_instance_count" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_rules_metric_expression_rule_type" {
  default = "PREDEFINED_EXPRESSION"
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_rules_metric_type" {
  default = "CPU_UTILIZATION"
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_instance_count_adjustment" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_pending_duration" {
  default = "pendingDuration"
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_query" {
  default = "query"
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_scaling_configuration_type" {
  default = "THRESHOLD"
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_threshold" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_instance_count_adjustment" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_pending_duration" {
  default = "pendingDuration"
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_query" {
  default = "query"
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_scaling_configuration_type" {
  default = "THRESHOLD"
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_threshold" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_cool_down_in_seconds" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_instance_count" {
  default = 10
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_is_enabled" {
  default = false
}

variable "model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_policy_type" {
  default = "FIXED_SIZE"
}

variable "model_deployment_opc_parent_rpt_url" {
  default = "opcParentRptUrl"
}

variable "model_deployment_state" {
  default = "AVAILABLE"
}



provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

resource "oci_datascience_model_deployment" "test_model_deployment" {
  #Required
  compartment_id = var.compartment_id
  model_deployment_configuration_details {
    #Required
    deployment_type = var.model_deployment_model_deployment_configuration_details_deployment_type

    #Optional
    environment_configuration_details {
      #Required
      environment_configuration_type = var.model_deployment_model_deployment_configuration_details_environment_configuration_details_environment_configuration_type

      #Optional
      cmd = var.model_deployment_model_deployment_configuration_details_environment_configuration_details_cmd
      custom_http_endpoints {

        #Optional
        endpoint_uri_suffix = var.model_deployment_model_deployment_configuration_details_environment_configuration_details_custom_http_endpoints_endpoint_uri_suffix
        http_methods        = var.model_deployment_model_deployment_configuration_details_environment_configuration_details_custom_http_endpoints_http_methods
      }
      default_environment_variables = var.model_deployment_model_deployment_configuration_details_environment_configuration_details_default_environment_variables
      entrypoint                    = var.model_deployment_model_deployment_configuration_details_environment_configuration_details_entrypoint
      environment_variables         = var.model_deployment_model_deployment_configuration_details_environment_configuration_details_environment_variables
      health_check_port             = var.model_deployment_model_deployment_configuration_details_environment_configuration_details_health_check_port
      image                         = var.model_deployment_model_deployment_configuration_details_environment_configuration_details_image
      image_digest                  = var.model_deployment_model_deployment_configuration_details_environment_configuration_details_image_digest
      image_signature_id            = oci_datascience_image_signature.test_image_signature.id
      predict_api_specification     = var.model_deployment_model_deployment_configuration_details_environment_configuration_details_predict_api_specification
      server_port                   = var.model_deployment_model_deployment_configuration_details_environment_configuration_details_server_port
    }
    infrastructure_configuration_details {
      #Required
      compute_target_id   = oci_datascience_compute_target.test_compute_target.id
      infrastructure_type = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_infrastructure_type
      instance_configuration {
        #Required
        instance_shape_name = oci_core_shape.test_shape.name

        #Optional
        capacity_reservation_ids = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_instance_configuration_capacity_reservation_ids
        model_deployment_instance_shape_config_details {

          #Optional
          cpu_baseline  = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_instance_configuration_model_deployment_instance_shape_config_details_cpu_baseline
          memory_in_gbs = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_instance_configuration_model_deployment_instance_shape_config_details_memory_in_gbs
          ocpus         = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_instance_configuration_model_deployment_instance_shape_config_details_ocpus
        }
        network_access_type = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_instance_configuration_network_access_type
        private_endpoint_id = oci_dataflow_private_endpoint.test_private_endpoint.id
        subnet_id           = oci_core_subnet.test_subnet.id
      }
      model_deployment_resource_configuration {
        #Required
        resource_request_configuration {
          #Required
          memory_in_gbs = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_model_deployment_resource_configuration_resource_request_configuration_memory_in_gbs
          ocpus         = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_model_deployment_resource_configuration_resource_request_configuration_ocpus

          #Optional
          gpus = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_model_deployment_resource_configuration_resource_request_configuration_gpus
        }

        #Optional
        resource_limit_configuration {
          #Required
          memory_in_gbs = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_model_deployment_resource_configuration_resource_limit_configuration_memory_in_gbs
          ocpus         = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_model_deployment_resource_configuration_resource_limit_configuration_ocpus
        }
      }

      #Optional
      bandwidth_mbps         = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_bandwidth_mbps
      maximum_bandwidth_mbps = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_maximum_bandwidth_mbps
      network_configuration {
        #Required
        network_type = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_network_configuration_network_type

        #Optional
        subnet_id = oci_core_subnet.test_subnet.id
      }
      scaling_policy {
        #Required
        policy_type = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_policy_type

        #Optional
        auto_scaling_policies {
          #Required
          auto_scaling_policy_type = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_auto_scaling_policy_type
          initial_instance_count   = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_initial_instance_count
          maximum_instance_count   = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_maximum_instance_count
          minimum_instance_count   = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_minimum_instance_count
          rules {
            #Required
            metric_expression_rule_type = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_metric_expression_rule_type
            metric_type                 = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_metric_type
            scale_configuration {

              #Optional
              metric_namespace                  = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_configuration_metric_namespace
              query                             = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_configuration_query
              target_scaling_configuration_type = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_configuration_target_scaling_configuration_type
              threshold                         = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_configuration_threshold
            }
            scale_in_configuration {

              #Optional
              instance_count_adjustment  = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_instance_count_adjustment
              pending_duration           = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_pending_duration
              query                      = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_query
              scaling_configuration_type = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_scaling_configuration_type
              threshold                  = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_threshold
            }
            scale_out_configuration {

              #Optional
              instance_count_adjustment  = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_instance_count_adjustment
              pending_duration           = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_pending_duration
              query                      = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_query
              scaling_configuration_type = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_scaling_configuration_type
              threshold                  = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_threshold
            }
          }

          #Optional
          scale_in_policy {

            #Optional
            cool_down_in_seconds      = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_scale_in_policy_cool_down_in_seconds
            instance_count_adjustment = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_scale_in_policy_instance_count_adjustment
            pending_duration          = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_scale_in_policy_pending_duration
          }
          scale_out_policy {

            #Optional
            cool_down_in_seconds      = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_scale_out_policy_cool_down_in_seconds
            instance_count_adjustment = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_scale_out_policy_instance_count_adjustment
            pending_duration          = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_auto_scaling_policies_scale_out_policy_pending_duration
          }
        }
        cool_down_in_seconds = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_cool_down_in_seconds
        instance_count       = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_instance_count
        is_enabled           = var.model_deployment_model_deployment_configuration_details_infrastructure_configuration_details_scaling_policy_is_enabled
      }
    }
    model_configuration_details {

      #Optional
      bandwidth_mbps = var.model_deployment_model_deployment_configuration_details_model_configuration_details_bandwidth_mbps
      instance_configuration {

        #Optional
        capacity_reservation_ids = var.model_deployment_model_deployment_configuration_details_model_configuration_details_instance_configuration_capacity_reservation_ids
        instance_shape_name      = oci_core_shape.test_shape.name
        model_deployment_instance_shape_config_details {

          #Optional
          cpu_baseline  = var.model_deployment_model_deployment_configuration_details_model_configuration_details_instance_configuration_model_deployment_instance_shape_config_details_cpu_baseline
          memory_in_gbs = var.model_deployment_model_deployment_configuration_details_model_configuration_details_instance_configuration_model_deployment_instance_shape_config_details_memory_in_gbs
          ocpus         = var.model_deployment_model_deployment_configuration_details_model_configuration_details_instance_configuration_model_deployment_instance_shape_config_details_ocpus
        }
        network_access_type = var.model_deployment_model_deployment_configuration_details_model_configuration_details_instance_configuration_network_access_type
        private_endpoint_id = oci_dataflow_private_endpoint.test_private_endpoint.id
        subnet_id           = oci_core_subnet.test_subnet.id
      }
      maximum_bandwidth_mbps      = var.model_deployment_model_deployment_configuration_details_model_configuration_details_maximum_bandwidth_mbps
      model_artifact_signature_id = oci_datascience_model_artifact_signature.test_model_artifact_signature.id
      model_id                    = oci_datascience_model.test_model.id
      scaling_policy {
        #Required
        policy_type = var.model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_policy_type

        #Optional
        auto_scaling_policies {
          #Required
          auto_scaling_policy_type = var.model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_auto_scaling_policy_type
          initial_instance_count   = var.model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_initial_instance_count
          maximum_instance_count   = var.model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_maximum_instance_count
          minimum_instance_count   = var.model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_minimum_instance_count
          rules {
            #Required
            metric_expression_rule_type = var.model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_rules_metric_expression_rule_type
            scale_in_configuration {

              #Optional
              instance_count_adjustment  = var.model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_instance_count_adjustment
              pending_duration           = var.model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_pending_duration
              query                      = var.model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_query
              scaling_configuration_type = var.model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_scaling_configuration_type
              threshold                  = var.model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_in_configuration_threshold
            }
            scale_out_configuration {

              #Optional
              instance_count_adjustment  = var.model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_instance_count_adjustment
              pending_duration           = var.model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_pending_duration
              query                      = var.model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_query
              scaling_configuration_type = var.model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_scaling_configuration_type
              threshold                  = var.model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_rules_scale_out_configuration_threshold
            }

            #Optional
            metric_type = var.model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_auto_scaling_policies_rules_metric_type
          }
        }
        cool_down_in_seconds = var.model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_cool_down_in_seconds
        instance_count       = var.model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_instance_count
        is_enabled           = var.model_deployment_model_deployment_configuration_details_model_configuration_details_scaling_policy_is_enabled
      }
    }
    model_group_configuration_details {

      #Optional
      model_group_id = oci_datascience_model_group.test_model_group.id
    }
  }
  project_id = oci_datascience_project.test_project.id

  #Optional
  category_log_details {

    #Optional
    access {
      #Required
      log_group_id = oci_logging_log_group.test_log_group.id
      log_id       = oci_apm_traces_log.test_log.id
    }
    predict {
      #Required
      log_group_id = oci_logging_log_group.test_log_group.id
      log_id       = oci_apm_traces_log.test_log.id
    }
  }
  defined_tags       = tomap({ oci_identity_tag_namespace.tag-namespace1.name.oci_identity_tag.tag1.name = var.model_deployment_defined_tags_value })
  description        = var.model_deployment_description
  display_name       = var.model_deployment_display_name
  freeform_tags      = var.model_deployment_freeform_tags
  opc_parent_rpt_url = var.model_deployment_opc_parent_rpt_url
}

data "oci_datascience_model_deployments" "test_model_deployments" {
  #Required
  compartment_id = var.compartment_id

  #Optional
  created_by   = var.model_deployment_created_by
  display_name = var.model_deployment_display_name
  id           = var.model_deployment_id
  project_id   = oci_datascience_project.test_project.id
  state        = var.model_deployment_state
}

