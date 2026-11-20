variable "region" { type = string }
variable "config_file_profile" { type = string }
provider "oci" {
  auth                = "SecurityToken"
  config_file_profile = var.config_file_profile
  region              = var.region
}
variable "log_retention_days" {
  type    = number
  default = 10
}

variable "compartment_id" { type = string }
resource "oci_core_vcn" "customer_logging" {
  compartment_id = var.compartment_id
  cidr_block     = "10.152.0.0/16"
  display_name   = "tersi-5252-customer-logging"
}
resource "oci_core_subnet" "customer_logging" {
  compartment_id = var.compartment_id
  vcn_id         = oci_core_vcn.customer_logging.id
  cidr_block     = "10.152.0.0/24"
  display_name   = "tersi-5252-customer-logging"
}
resource "oci_opensearch_opensearch_cluster" "test_customer_logging" {
  compartment_id                     = var.compartment_id
  display_name                       = "tersi-5252-customer-logging-example"
  software_version                   = "2.11.0"
  security_mode                      = "DISABLED"
  data_node_count                    = 1
  data_node_host_type                = "FLEX"
  data_node_host_ocpu_count          = 2
  data_node_host_memory_gb           = 20
  data_node_storage_gb               = 50
  master_node_count                  = 1
  master_node_host_type              = "FLEX"
  master_node_host_ocpu_count        = 1
  master_node_host_memory_gb         = 20
  opendashboard_node_count           = 1
  opendashboard_node_host_ocpu_count = 2
  opendashboard_node_host_memory_gb  = 10
  vcn_id                             = oci_core_vcn.customer_logging.id
  vcn_compartment_id                 = var.compartment_id
  subnet_id                          = oci_core_subnet.customer_logging.id
  subnet_compartment_id              = var.compartment_id
  logging_config {
    open_search_logging_config {
      log_retention_days = var.log_retention_days
    }
  }
}

output "log_retention_days" {
  value = oci_opensearch_opensearch_cluster.test_customer_logging.logging_config[0].open_search_logging_config[0].log_retention_days
}
