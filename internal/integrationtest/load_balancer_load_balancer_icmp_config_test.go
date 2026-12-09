// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package integrationtest

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	oci_common "github.com/oracle/oci-go-sdk/v65/common"
	oci_load_balancer "github.com/oracle/oci-go-sdk/v65/loadbalancer"

	"github.com/oracle/terraform-provider-oci/httpreplay"
	"github.com/oracle/terraform-provider-oci/internal/acctest"
	tf_client "github.com/oracle/terraform-provider-oci/internal/client"

	"github.com/oracle/terraform-provider-oci/internal/resourcediscovery"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"

	"github.com/oracle/terraform-provider-oci/internal/utils"
)

var (
	LoadBalancerLoadBalancerIcmpConfigRequiredOnlyResource = LoadBalancerLoadBalancerIcmpConfigResourceDependencies +
		acctest.GenerateResourceFromRepresentationMap("oci_load_balancer_load_balancer_icmp_config", "test_load_balancer_icmp_config", acctest.Required, acctest.Create, LoadBalancerLoadBalancerIcmpConfigRepresentation)

	LoadBalancerLoadBalancerIcmpConfigResourceConfig = LoadBalancerLoadBalancerIcmpConfigResourceDependencies +
		acctest.GenerateResourceFromRepresentationMap("oci_load_balancer_load_balancer_icmp_config", "test_load_balancer_icmp_config", acctest.Optional, acctest.Update, LoadBalancerLoadBalancerIcmpConfigRepresentation)

	LoadBalancerLoadBalancerIcmpConfigSingularDataSourceRepresentation = map[string]interface{}{
		"load_balancer_id": acctest.Representation{RepType: acctest.Required, Create: `${oci_load_balancer_load_balancer.test_load_balancer.id}`},
	}

	LoadBalancerLoadBalancerIcmpConfigRepresentation = map[string]interface{}{
		"load_balancer_id":       acctest.Representation{RepType: acctest.Required, Create: `${oci_load_balancer_load_balancer.test_load_balancer.id}`},
		"icmp_backend_set_names": acctest.Representation{RepType: acctest.Optional, Create: []string{`${oci_load_balancer_backend_set.test_backend_set.name}`}, Update: []string{`${oci_load_balancer_backend_set.test_backend_set2.name}`}},
		"depends_on":             acctest.Representation{RepType: acctest.Required, Create: []string{`oci_load_balancer_listener.test_listener`, `oci_load_balancer_listener.test_listener2`}, Update: []string{`oci_load_balancer_listener.test_listener`, `oci_load_balancer_listener.test_listener2`}},
	}

	LoadBalancerLoadBalancerIcmpConfigInvalidRepresentation = acctest.RepresentationCopyWithNewProperties(LoadBalancerLoadBalancerIcmpConfigRepresentation, map[string]interface{}{
		"icmp_backend_set_names": acctest.Representation{RepType: acctest.Optional, Create: []string{`missing_bs`}, Update: []string{`missing_bs`}},
	})

	LoadBalancerLoadBalancerIcmpConfigExplicitClearRepresentation = acctest.RepresentationCopyWithNewProperties(LoadBalancerLoadBalancerIcmpConfigRepresentation, map[string]interface{}{
		"icmp_backend_set_names": acctest.Representation{RepType: acctest.Optional, Create: []string{}, Update: []string{}},
	})

	LoadBalancerLoadBalancerIcmpConfigExplicitClearResource = LoadBalancerLoadBalancerIcmpConfigResourceDependencies +
		acctest.GenerateResourceFromRepresentationMap("oci_load_balancer_load_balancer_icmp_config", "test_load_balancer_icmp_config", acctest.Optional, acctest.Create, LoadBalancerLoadBalancerIcmpConfigExplicitClearRepresentation)

	LoadBalancerLoadBalancerIcmpConfigResourceDependencies = loadBalancerLoadBalancerIcmpConfigResourceDependencies()
)

func loadBalancerLoadBalancerIcmpConfigResourceDependencies() string {
	subnetId := utils.GetEnvSettingWithBlankDefault("subnet_id")
	if subnetId != "" {
		return fmt.Sprintf(`
	variable "subnet_id" { default = "%s" }
`, subnetId) + loadBalancerLoadBalancerIcmpConfigDependencies("${var.subnet_id}")
	}

	return `
	data "oci_identity_availability_domains" "icmp_ads" {
		compartment_id = "${var.compartment_id}"
	}

	resource "oci_core_virtual_network" "icmp_vcn" {
		compartment_id = "${var.compartment_id}"
		cidr_block     = "10.0.0.0/16"
		display_name   = "lbIcmpVcn"
	}

	resource "oci_core_subnet" "icmp_subnet" {
		availability_domain = "${lookup(data.oci_identity_availability_domains.icmp_ads.availability_domains[0], "name")}"
		cidr_block          = "10.0.0.0/24"
		compartment_id      = "${var.compartment_id}"
		display_name        = "lbIcmpSubnet"
		dhcp_options_id     = "${oci_core_virtual_network.icmp_vcn.default_dhcp_options_id}"
		route_table_id      = "${oci_core_virtual_network.icmp_vcn.default_route_table_id}"
		security_list_ids   = ["${oci_core_virtual_network.icmp_vcn.default_security_list_id}"]
		vcn_id              = "${oci_core_virtual_network.icmp_vcn.id}"
	}
` + loadBalancerLoadBalancerIcmpConfigDependencies("${oci_core_subnet.icmp_subnet.id}")
}

func loadBalancerLoadBalancerIcmpConfigDependencies(subnetId string) string {
	return fmt.Sprintf(`
	resource "oci_load_balancer_load_balancer" "test_load_balancer" {
		compartment_id = "${var.compartment_id}"
		display_name   = "icmp_test_load_balancer"
		is_private     = true
		shape          = "100Mbps"
		subnet_ids     = ["%s"]
	}

	resource "oci_load_balancer_backend_set" "test_backend_set" {
		health_checker {
			protocol          = "HTTP"
			interval_ms      = 10000
			port             = 80
			retries          = 3
			return_code      = 200
			timeout_in_millis = 3000
			url_path         = "/healthcheck"
		}
		load_balancer_id = "${oci_load_balancer_load_balancer.test_load_balancer.id}"
		name             = "backendSet1"
		policy           = "LEAST_CONNECTIONS"
	}

	resource "oci_load_balancer_backend_set" "test_backend_set2" {
		depends_on = [oci_load_balancer_backend_set.test_backend_set]

		health_checker {
			protocol          = "HTTP"
			interval_ms      = 10000
			port             = 80
			retries          = 3
			return_code      = 200
			timeout_in_millis = 3000
			url_path         = "/healthcheck"
		}
		load_balancer_id = "${oci_load_balancer_load_balancer.test_load_balancer.id}"
		name             = "backendSet2"
		policy           = "LEAST_CONNECTIONS"
	}

	resource "oci_load_balancer_listener" "test_listener" {
		default_backend_set_name = "${oci_load_balancer_backend_set.test_backend_set.name}"
		load_balancer_id         = "${oci_load_balancer_load_balancer.test_load_balancer.id}"
		name                     = "icmpListener1"
		port                     = 8080
		protocol                 = "HTTP"
	}

	resource "oci_load_balancer_listener" "test_listener2" {
		default_backend_set_name = "${oci_load_balancer_backend_set.test_backend_set2.name}"
		load_balancer_id         = "${oci_load_balancer_load_balancer.test_load_balancer.id}"
		name                     = "icmpListener2"
		port                     = 8081
		protocol                 = "HTTP"
	}
`, subnetId)
}

// issue-routing-tag: load_balancer/default
func TestLoadBalancerLoadBalancerIcmpConfigResource_basic(t *testing.T) {
	httpreplay.SetScenario("TestLoadBalancerLoadBalancerIcmpConfigResource_basic")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()

	compartmentId := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	compartmentIdVariableStr := fmt.Sprintf("variable \"compartment_id\" { default = \"%s\" }\n", compartmentId)

	resourceName := "oci_load_balancer_load_balancer_icmp_config.test_load_balancer_icmp_config"

	singularDatasourceName := "data.oci_load_balancer_load_balancer_icmp_config.test_load_balancer_icmp_config"

	var resId, resId2 string
	acctest.SaveConfigContent(config+compartmentIdVariableStr+LoadBalancerLoadBalancerIcmpConfigResourceDependencies+
		acctest.GenerateResourceFromRepresentationMap("oci_load_balancer_load_balancer_icmp_config", "test_load_balancer_icmp_config", acctest.Optional, acctest.Create, LoadBalancerLoadBalancerIcmpConfigRepresentation), "loadbalancer", "loadBalancerIcmpConfig", t)

	acctest.ResourceTest(t, nil, []resource.TestStep{
		// verify Create with optionals
		{
			Config: config + compartmentIdVariableStr + LoadBalancerLoadBalancerIcmpConfigResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_load_balancer_load_balancer_icmp_config", "test_load_balancer_icmp_config", acctest.Optional, acctest.Create, LoadBalancerLoadBalancerIcmpConfigRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "icmp_backend_set_names.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "icmp_backend_set_names.0", "backendSet1"),
				resource.TestCheckResourceAttr(resourceName, "icmp_response_based_on", "BACKEND_SET"),
				resource.TestCheckResourceAttrSet(resourceName, "load_balancer_id"),

				func(s *terraform.State) (err error) {
					resId, err = acctest.FromInstanceState(s, resourceName, "id")
					if isEnableExportCompartment, _ := strconv.ParseBool(utils.GetEnvSettingWithDefault("enable_export_compartment", "false")); isEnableExportCompartment {
						if errExport := resourcediscovery.TestExportCompartmentWithResourceName(&resId, &compartmentId, resourceName); errExport != nil {
							return errExport
						}
					}
					return err
				},
			),
		},

		// verify updates to updatable parameters
		{
			Config: config + compartmentIdVariableStr + LoadBalancerLoadBalancerIcmpConfigResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_load_balancer_load_balancer_icmp_config", "test_load_balancer_icmp_config", acctest.Optional, acctest.Update, LoadBalancerLoadBalancerIcmpConfigRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "icmp_backend_set_names.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "icmp_backend_set_names.0", "backendSet2"),
				resource.TestCheckResourceAttr(resourceName, "icmp_response_based_on", "BACKEND_SET"),
				resource.TestCheckResourceAttrSet(resourceName, "load_balancer_id"),

				func(s *terraform.State) (err error) {
					resId2, err = acctest.FromInstanceState(s, resourceName, "id")
					if resId != resId2 {
						return fmt.Errorf("Resource recreated when it was supposed to be updated.")
					}
					return err
				},
			),
		},
		// verify missing backend set is rejected by the service and does not replace the valid state
		{
			Config: config + compartmentIdVariableStr + LoadBalancerLoadBalancerIcmpConfigResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_load_balancer_load_balancer_icmp_config", "test_load_balancer_icmp_config", acctest.Optional, acctest.Update, LoadBalancerLoadBalancerIcmpConfigInvalidRepresentation),
			ExpectError: regexp.MustCompile("InvalidParameter|missing_bs|does not exist"),
		},
		// verify singular datasource
		{
			Config: config +
				acctest.GenerateDataSourceFromRepresentationMap("oci_load_balancer_load_balancer_icmp_config", "test_load_balancer_icmp_config", acctest.Required, acctest.Create, LoadBalancerLoadBalancerIcmpConfigSingularDataSourceRepresentation) +
				compartmentIdVariableStr + LoadBalancerLoadBalancerIcmpConfigResourceConfig,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttrSet(singularDatasourceName, "load_balancer_id"),

				resource.TestCheckResourceAttr(singularDatasourceName, "icmp_backend_set_names.#", "1"),
				resource.TestCheckResourceAttr(singularDatasourceName, "icmp_backend_set_names.0", "backendSet2"),
				resource.TestCheckResourceAttr(singularDatasourceName, "icmp_response_based_on", "BACKEND_SET"),
			),
		},
		// verify resource import
		{
			Config:            config + compartmentIdVariableStr + LoadBalancerLoadBalancerIcmpConfigResourceConfig,
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateVerifyIgnore: []string{
				"state",
			},
			ResourceName: resourceName,
		},
		// verify removing the singleton clears through delete, then restore service state out of band
		{
			Config: config + compartmentIdVariableStr + LoadBalancerLoadBalancerIcmpConfigResourceDependencies,
			Check:  testAccSetLoadBalancerIcmpConfig([]string{"backendSet1"}),
		},
		// verify required-only create preserves the existing service-side ICMP config
		{
			Config: config + compartmentIdVariableStr + LoadBalancerLoadBalancerIcmpConfigRequiredOnlyResource,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "icmp_backend_set_names.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "icmp_backend_set_names.0", "backendSet1"),
				resource.TestCheckResourceAttr(resourceName, "icmp_response_based_on", "BACKEND_SET"),
				resource.TestCheckResourceAttrSet(resourceName, "load_balancer_id"),
			),
		},
		// verify explicit empty list clears the ICMP config
		{
			Config: config + compartmentIdVariableStr + LoadBalancerLoadBalancerIcmpConfigExplicitClearResource,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "icmp_backend_set_names.#", "0"),
				resource.TestCheckResourceAttr(resourceName, "icmp_response_based_on", "VIP"),
				resource.TestCheckResourceAttrSet(resourceName, "load_balancer_id"),
			),
		},
	})
}

func testAccSetLoadBalancerIcmpConfig(backendSetNames []string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		loadBalancerId, err := acctest.FromInstanceState(s, "oci_load_balancer_load_balancer.test_load_balancer", "id")
		if err != nil {
			return err
		}

		loadBalancerClient := acctest.TestAccProvider.Meta().(*tf_client.OracleClients).LoadBalancerClient()
		request := oci_load_balancer.UpdateIcmpConfigRequest{}
		request.LoadBalancerId = &loadBalancerId
		request.IcmpBackendSetNames = backendSetNames
		request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(true, "load_balancer")

		response, err := loadBalancerClient.UpdateIcmpConfig(context.Background(), request)
		if err != nil {
			return err
		}

		return testAccWaitForLoadBalancerIcmpConfigWorkRequest(response.OpcWorkRequestId)
	}
}

func testAccWaitForLoadBalancerIcmpConfigWorkRequest(workRequestId *string) error {
	if workRequestId == nil {
		return fmt.Errorf("missing load balancer work request id")
	}

	loadBalancerClient := acctest.TestAccProvider.Meta().(*tf_client.OracleClients).LoadBalancerClient()
	retryPolicy := tfresource.GetRetryPolicy(true, "load_balancer")
	retryPolicy.ShouldRetryOperation = acctest.ConditionShouldRetry(20*time.Minute, func(response oci_common.OCIOperationResponse) bool {
		if getWorkRequestResponse, ok := response.Response.(oci_load_balancer.GetWorkRequestResponse); ok {
			return getWorkRequestResponse.LifecycleState == oci_load_balancer.WorkRequestLifecycleStateAccepted ||
				getWorkRequestResponse.LifecycleState == oci_load_balancer.WorkRequestLifecycleStateInProgress
		}
		return false
	}, "load_balancer", true)

	response, err := loadBalancerClient.GetWorkRequest(context.Background(), oci_load_balancer.GetWorkRequestRequest{
		WorkRequestId: workRequestId,
		RequestMetadata: oci_common.RequestMetadata{
			RetryPolicy: retryPolicy,
		},
	})
	if err != nil {
		return err
	}

	if response.LifecycleState != oci_load_balancer.WorkRequestLifecycleStateSucceeded {
		return fmt.Errorf("load balancer work request %s finished with state %s", *workRequestId, response.LifecycleState)
	}
	return nil
}
