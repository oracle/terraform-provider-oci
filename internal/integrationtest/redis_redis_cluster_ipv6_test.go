// Copyright (c) 2017, 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package integrationtest

import (
	"fmt"
	"math"
	"net/netip"
	"strconv"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/oracle/terraform-provider-oci/httpreplay"
	"github.com/oracle/terraform-provider-oci/internal/acctest"
	"github.com/oracle/terraform-provider-oci/internal/utils"
)

// Required: TF_VAR_compartment_ocid and TF_VAR_redis_ipv6_subnet_id, plus the usual
// provider authentication/region settings. Use an existing dual-stack subnet in a
// region where Redis IPv6 endpoints are enabled. The subnet and VCN are not managed
// by this test; the acceptance-test framework cleans up only the test clusters.
// Optional overrides (defaults): TF_VAR_redis_ipv6_node_count (2),
// TF_VAR_redis_ipv6_node_memory_in_gbs (2), TF_VAR_redis_ipv6_software_version
// (VALKEY_8_1), and TF_VAR_redis_ipv6_shard_count (3, SHARDED only).
// issue-routing-tag: redis/default
func TestRedisRedisClusterIPv6Resource_basic(t *testing.T) {
	httpreplay.SetScenario("TestRedisRedisClusterIPv6Resource_basic")
	defer httpreplay.SaveScenario()

	inputs := redisIPv6TestInputs{
		compartmentID:   utils.GetEnvSettingWithBlankDefault("compartment_ocid"),
		subnetID:        utils.GetEnvSettingWithBlankDefault("redis_ipv6_subnet_id"),
		softwareVersion: utils.GetEnvSettingWithDefault("redis_ipv6_software_version", "VALKEY_8_1"),
	}
	if inputs.compartmentID == "" || inputs.subnetID == "" {
		t.Skip("set TF_VAR_compartment_ocid and TF_VAR_redis_ipv6_subnet_id to run the Redis IPv6 acceptance test")
	}
	inputs.nodeCount = redisIPv6PositiveIntSetting(t, "redis_ipv6_node_count", "2")
	inputs.shardCount = redisIPv6PositiveIntSetting(t, "redis_ipv6_shard_count", "3")
	if inputs.shardCount < 3 || inputs.shardCount%2 == 0 {
		t.Fatal("TF_VAR_redis_ipv6_shard_count must be an odd integer greater than or equal to 3")
	}
	memory := utils.GetEnvSettingWithDefault("redis_ipv6_node_memory_in_gbs", "2")
	var err error
	inputs.nodeMemoryInGBs, err = strconv.ParseFloat(memory, 64)
	if err != nil || inputs.nodeMemoryInGBs <= 0 || math.IsNaN(inputs.nodeMemoryInGBs) || math.IsInf(inputs.nodeMemoryInGBs, 0) {
		t.Fatalf("TF_VAR_redis_ipv6_node_memory_in_gbs must be a positive finite number; got %q", memory)
	}

	// Generate names once so that the second plan uses exactly the same configuration.
	config := acctest.ProviderTestConfig() + inputs.terraformConfig(fmt.Sprintf("tf-acc-redis-ipv6-%d", time.Now().UnixNano()))
	checks := acctest.ComposeAggregateTestCheckFuncWrapper(
		assertRedisIPv6ClusterEndpoints("nonsharded", "NONSHARDED", inputs.subnetID),
		assertRedisIPv6ClusterEndpoints("sharded", "SHARDED", inputs.subnetID),
	)
	acctest.SaveConfigContent(config, "redis", "redisClusterIpv6", t)

	acctest.ResourceTest(t, testAccCheckRedisRedisClusterDestroy, []resource.TestStep{
		{
			// Create both modes and read each through its Terraform data source.
			Config: config,
			Check:  checks,
		},
		{
			// Reading the computed endpoints again must not introduce a configuration diff.
			Config:             config,
			PlanOnly:           true,
			ExpectNonEmptyPlan: false,
		},
	})
}

type redisIPv6TestInputs struct {
	compartmentID   string
	subnetID        string
	nodeCount       int
	nodeMemoryInGBs float64
	softwareVersion string
	shardCount      int
}

func redisIPv6PositiveIntSetting(t *testing.T, name, defaultValue string) int {
	t.Helper()
	raw := utils.GetEnvSettingWithDefault(name, defaultValue)
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		t.Fatalf("TF_VAR_%s must be a positive integer; got %q", name, raw)
	}
	return value
}

func (i redisIPv6TestInputs) terraformConfig(displayNamePrefix string) string {
	config := ""
	for _, cluster := range []struct {
		name string
		mode string
	}{
		{name: "nonsharded", mode: "NONSHARDED"},
		{name: "sharded", mode: "SHARDED"},
	} {
		shards := ""
		if cluster.mode == "SHARDED" {
			shards = fmt.Sprintf("\n  shard_count        = %d", i.shardCount)
		}
		config += fmt.Sprintf(`
resource "oci_redis_redis_cluster" %[1]q {
  compartment_id     = %[2]q
  display_name       = %[3]q
  subnet_id          = %[4]q
  node_count         = %[5]d
  node_memory_in_gbs = %[6]g
  software_version   = %[7]q
  cluster_mode       = %[8]q%[9]s
}

data "oci_redis_redis_cluster" %[1]q {
  redis_cluster_id = oci_redis_redis_cluster.%[1]s.id
}
`, cluster.name, i.compartmentID, displayNamePrefix+"-"+cluster.name, i.subnetID,
			i.nodeCount, i.nodeMemoryInGBs, i.softwareVersion, cluster.mode, shards)
	}
	return config
}

func assertRedisIPv6ClusterEndpoints(name, mode, subnetID string) resource.TestCheckFunc {
	resourceName := "oci_redis_redis_cluster." + name
	dataSourceName := "data.oci_redis_redis_cluster." + name
	checks := []resource.TestCheckFunc{
		resource.TestCheckResourceAttrSet(resourceName, "id"),
		resource.TestCheckResourceAttrPair(resourceName, "id", dataSourceName, "redis_cluster_id"),
	}
	// Discovery endpoints apply only to SHARDED clusters; primary/replicas endpoints
	// apply only to NONSHARDED clusters. Do not require unrelated endpoints to be set.
	endpoints := []string{"primary", "replicas"}
	if mode == "SHARDED" {
		endpoints = []string{"discovery"}
	}
	for _, address := range []string{resourceName, dataSourceName} {
		checks = append(checks,
			resource.TestCheckResourceAttr(address, "state", "ACTIVE"),
			resource.TestCheckResourceAttr(address, "cluster_mode", mode),
			resource.TestCheckResourceAttr(address, "subnet_id", subnetID),
		)
		for _, endpoint := range endpoints {
			checks = append(checks,
				resource.TestCheckResourceAttrWith(address, endpoint+"_endpoint_ip_address", redisIPv6CheckIPAddress(false)),
				resource.TestCheckResourceAttrWith(address, endpoint+"_endpoint_ipv6address", redisIPv6CheckIPAddress(true)),
				resource.TestCheckResourceAttrSet(address, endpoint+"_fqdn"),
			)
		}
	}
	for _, endpoint := range endpoints {
		for _, suffix := range []string{"_endpoint_ip_address", "_endpoint_ipv6address", "_fqdn"} {
			field := endpoint + suffix
			checks = append(checks, resource.TestCheckResourceAttrPair(resourceName, field, dataSourceName, field))
		}
	}
	return acctest.ComposeAggregateTestCheckFuncWrapper(checks...)
}

func redisIPv6CheckIPAddress(ipv6 bool) resource.CheckResourceAttrWithFunc {
	return func(value string) error {
		address, err := netip.ParseAddr(value)
		if err != nil || address.Zone() != "" || (ipv6 && (!address.Is6() || address.Is4In6())) || (!ipv6 && !address.Is4()) {
			version := "IPv4"
			if ipv6 {
				version = "IPv6"
			}
			return fmt.Errorf("expected a valid %s endpoint address, got %q", version, value)
		}
		return nil
	}
}
