// Copyright (c) 2026, Oracle and/or its affiliates.
// Licensed under the Mozilla Public License v2.0

variable "auth" {
  description = "OCI authentication method."
  type        = string
  default     = "SecurityToken"
}

variable "config_file_profile" {
  description = "OCI CLI configuration profile used by the provider."
  type        = string
  default     = "DEFAULT"
}

variable "region" {
  description = "Region containing the existing dual-stack subnet."
  type        = string
  default     = "us-ashburn-1"
}

variable "compartment_id" {
  description = "Compartment OCID in which to create both clusters."
  type        = string
}

variable "subnet_id" {
  description = "Existing dual-stack subnet OCID in the selected region, with IPv4 and IPv6 address space available for both clusters."
  type        = string
}

variable "display_name_prefix" {
  description = "Stable display-name prefix for both clusters. Use a different prefix for independent runs."
  type        = string
  default     = "redis-ipv6-example"
}

variable "node_count" {
  description = "Number of nodes in the non-sharded cluster and number of nodes per shard in the sharded cluster."
  type        = number
  default     = 2

  validation {
    condition     = var.node_count > 0 && floor(var.node_count) == var.node_count
    error_message = "node_count must be a positive integer."
  }
}

variable "node_memory_in_gbs" {
  description = "Memory, in GB, allocated to each node."
  type        = number
  default     = 2

  validation {
    condition     = var.node_memory_in_gbs > 0
    error_message = "node_memory_in_gbs must be positive."
  }
}

variable "software_version" {
  description = "Software version for both clusters."
  type        = string
  default     = "VALKEY_8_1"
}

variable "shard_count" {
  description = "Number of shards in the sharded cluster only."
  type        = number
  default     = 3

  validation {
    condition     = var.shard_count >= 3 && var.shard_count % 2 == 1
    error_message = "shard_count must be an odd integer greater than or equal to 3."
  }
}

provider "oci" {
  auth                = var.auth
  config_file_profile = var.config_file_profile
  region              = var.region
}

# The existing subnet and VCN are not created or managed by this example.
# IPv6 endpoints are computed response fields, not cluster creation inputs.
resource "oci_redis_redis_cluster" "nonsharded" {
  compartment_id     = var.compartment_id
  display_name       = "${var.display_name_prefix}-nonsharded"
  subnet_id          = var.subnet_id
  node_count         = var.node_count
  node_memory_in_gbs = var.node_memory_in_gbs
  software_version   = var.software_version
  cluster_mode       = "NONSHARDED"
}

resource "oci_redis_redis_cluster" "sharded" {
  compartment_id     = var.compartment_id
  display_name       = "${var.display_name_prefix}-sharded"
  subnet_id          = var.subnet_id
  node_count         = var.node_count
  node_memory_in_gbs = var.node_memory_in_gbs
  software_version   = var.software_version
  cluster_mode       = "SHARDED"
  shard_count        = var.shard_count
}

# Read each cluster after creation to demonstrate the data-source fields too.
data "oci_redis_redis_cluster" "nonsharded" {
  redis_cluster_id = oci_redis_redis_cluster.nonsharded.id
}

data "oci_redis_redis_cluster" "sharded" {
  redis_cluster_id = oci_redis_redis_cluster.sharded.id
}

# NONSHARDED clusters expose primary and replicas IPv6 endpoints.
output "nonsharded_cluster" {
  description = "Non-sharded cluster OCID and IPv6 endpoints, read through the resource and data source."
  value = {
    id                            = oci_redis_redis_cluster.nonsharded.id
    primary_endpoint_ipv6address  = oci_redis_redis_cluster.nonsharded.primary_endpoint_ipv6address
    replicas_endpoint_ipv6address = oci_redis_redis_cluster.nonsharded.replicas_endpoint_ipv6address
    data_source = {
      primary_endpoint_ipv6address  = data.oci_redis_redis_cluster.nonsharded.primary_endpoint_ipv6address
      replicas_endpoint_ipv6address = data.oci_redis_redis_cluster.nonsharded.replicas_endpoint_ipv6address
    }
  }
}

# SHARDED clusters expose a discovery IPv6 endpoint instead.
output "sharded_cluster" {
  description = "Sharded cluster OCID and IPv6 endpoint, read through the resource and data source."
  value = {
    id                             = oci_redis_redis_cluster.sharded.id
    discovery_endpoint_ipv6address = oci_redis_redis_cluster.sharded.discovery_endpoint_ipv6address
    data_source = {
      discovery_endpoint_ipv6address = data.oci_redis_redis_cluster.sharded.discovery_endpoint_ipv6address
    }
  }
}
