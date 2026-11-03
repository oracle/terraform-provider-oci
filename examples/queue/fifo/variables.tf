variable "tenancy_ocid" {
  description = "The OCID of the tenancy used for API-key authentication."
  type        = string
}

variable "user_ocid" {
  description = "The OCID of the user used for API-key authentication."
  type        = string
}

variable "fingerprint" {
  description = "The fingerprint of the API signing key."
  type        = string
}

variable "private_key_path" {
  description = "The local path to the API signing key."
  type        = string
}

variable "region" {
  description = "The OCI region in which to create the queue."
  type        = string
}

variable "compartment_id" {
  description = "The OCID of the compartment in which to create the queue."
  type        = string
}

variable "queue_display_name" {
  description = "Display name for the FIFO queue. Changing the queue type or any FIFO policy setting replaces the queue."
  type        = string
  default     = "fifo-queue"
}
