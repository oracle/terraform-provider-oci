// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "compartment_id" {}
variable "model_deployment_model_state_display_name" {
  default = "displayName"
}

variable "model_deployment_model_state_inference_key" {
  default = "inferenceKey"
}



provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

data "oci_datascience_model_deployment_model_states" "test_model_deployment_model_states" {
  #Required
  compartment_id      = var.compartment_id
  model_deployment_id = oci_datascience_model_deployment.test_model_deployment.id

  #Optional
  display_name  = var.model_deployment_model_state_display_name
  inference_key = var.model_deployment_model_state_inference_key
  model_id      = oci_datascience_model.test_model.id
  project_id    = oci_datascience_project.test_project.id
}

