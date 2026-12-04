variable "compartment_id" { type = string }
variable "region" { type = string }
variable "topic_id" { type = string }
variable "topic_compartment_id" { type = string }

resource "oci_capacity_management_occm_demand_signal_notification_conf" "example" {
  compartment_id       = var.compartment_id
  notification_type    = "DEMAND_SIGNAL_UPDATES"
  region               = var.region
  topic_id             = var.topic_id
  topic_compartment_id = var.topic_compartment_id
}

data "oci_capacity_management_occm_demand_signal_notification_conf" "example" {
  occm_demand_signal_notification_conf_id = oci_capacity_management_occm_demand_signal_notification_conf.example.id
}

data "oci_capacity_management_occm_demand_signal_notification_confs" "example" {
  compartment_id    = var.compartment_id
  topic_id          = oci_capacity_management_occm_demand_signal_notification_conf.example.topic_id
  notification_type = "DEMAND_SIGNAL_UPDATES"
  state             = "ACTIVE"
}
