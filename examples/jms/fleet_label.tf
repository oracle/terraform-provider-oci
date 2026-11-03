# Copyright (c) 2017, 2026, Oracle and/or its affiliates. All rights reserved.
# Licensed under the Mozilla Public License v2.0

resource "oci_jms_fleet_label" "example_label" {
  fleet_id     = oci_jms_fleet.example_fleet.id
  display_name = "Production applications"
  description  = "Applications whose names start with prod"

  rule_sets {
    rules {
      attribute = "NAME"
      operator  = "STARTS_WITH"
      value     = "prod"
    }
  }
}

data "oci_jms_fleet_label" "example_label" {
  fleet_id  = oci_jms_fleet.example_fleet.id
  label_key = oci_jms_fleet_label.example_label.label_key
}

data "oci_jms_fleet_labels" "example_labels" {
  fleet_id = oci_jms_fleet.example_fleet.id

  filter {
    name   = "label_key"
    values = [oci_jms_fleet_label.example_label.label_key]
  }
}
