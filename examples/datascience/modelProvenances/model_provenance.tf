// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "model_provenance_git_branch" {
  default = "gitBranch"
}

variable "model_provenance_git_commit" {
  default = "gitCommit"
}

variable "model_provenance_repository_url" {
  default = "repositoryUrl"
}

variable "model_provenance_script_dir" {
  default = "scriptDir"
}

variable "model_provenance_training_script" {
  default = "trainingScript"
}



provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

resource "oci_datascience_model_provenance" "test_model_provenance" {
  #Required
  model_id = oci_datascience_model.test_model.id

  #Optional
  git_branch      = var.model_provenance_git_branch
  git_commit      = var.model_provenance_git_commit
  repository_url  = var.model_provenance_repository_url
  script_dir      = var.model_provenance_script_dir
  training_id     = oci_datascience_training.test_training.id
  training_script = var.model_provenance_training_script
}

data "oci_datascience_model_provenances" "test_model_provenances" {
  #Required
  model_id = oci_datascience_model.test_model.id
}

