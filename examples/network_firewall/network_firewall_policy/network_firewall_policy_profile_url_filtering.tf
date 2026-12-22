// Copyright (c) 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

/*
  This example shows how to create a URL filtering profile associated to a firewall policy.
  It uses the URL list defined in network_firewall_policy_url_list.tf.
*/

variable "network_firewall_policy_profile_url_filtering_name" {
  default = "url_filtering_profile"
}

variable "network_firewall_policy_profile_url_filtering_actions_action" {
  default = "ALERT"
}

variable "network_firewall_policy_profile_url_filtering_description" {
  default = "A URL filtering profile"
}

variable "network_firewall_policy_profile_url_filtering_is_log_container_page_only" {
  default = false
}

variable "network_firewall_policy_profile_url_filtering_log_http_headers" {
  default = ["User-Agent", "Referer"]
}

variable "network_firewall_policy_profile_url_filtering_safe_search_enabled" {
  default = false
}

resource "oci_network_firewall_network_firewall_policy_profile_url_filtering" "test_network_firewall_policy_profile_url_filtering" {
  #Required
  name                       = var.network_firewall_policy_profile_url_filtering_name
  network_firewall_policy_id = oci_network_firewall_network_firewall_policy.test_network_firewall_policy.id
  actions {
    #Required
    action = var.network_firewall_policy_profile_url_filtering_actions_action
    name   = oci_network_firewall_network_firewall_policy_url_list.test_network_firewall_policy_url_list.name
    type   = "URL_LIST"
  }

  #Optional
  description                = var.network_firewall_policy_profile_url_filtering_description
  is_log_container_page_only = var.network_firewall_policy_profile_url_filtering_is_log_container_page_only
  # Use a nonempty update or replace the profile to remove configured headers.
  log_http_headers    = var.network_firewall_policy_profile_url_filtering_log_http_headers
  safe_search_enabled = var.network_firewall_policy_profile_url_filtering_safe_search_enabled
}

data "oci_network_firewall_network_firewall_policy_profile_url_filterings" "test_network_firewall_policy_profile_url_filterings" {
  #Required
  network_firewall_policy_id = oci_network_firewall_network_firewall_policy.test_network_firewall_policy.id

  #Optional
  display_name = oci_network_firewall_network_firewall_policy_profile_url_filtering.test_network_firewall_policy_profile_url_filtering.name
}

data "oci_network_firewall_network_firewall_policy_profile_url_filtering" "test_network_firewall_policy_profile_url_filtering" {
  #Required
  network_firewall_policy_id = oci_network_firewall_network_firewall_policy.test_network_firewall_policy.id
  name                       = oci_network_firewall_network_firewall_policy_profile_url_filtering.test_network_firewall_policy_profile_url_filtering.name
}
