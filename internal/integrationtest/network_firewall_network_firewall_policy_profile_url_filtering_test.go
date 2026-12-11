// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package integrationtest

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/hashicorp/terraform-exec/tfexec"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/oracle/oci-go-sdk/v65/common"
	oci_network_firewall "github.com/oracle/oci-go-sdk/v65/networkfirewall"
	"github.com/oracle/terraform-provider-oci/httpreplay"
	"github.com/oracle/terraform-provider-oci/internal/acctest"
	tf_client "github.com/oracle/terraform-provider-oci/internal/client"
	tf_export "github.com/oracle/terraform-provider-oci/internal/commonexport"
	"github.com/oracle/terraform-provider-oci/internal/resourcediscovery"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
	"github.com/oracle/terraform-provider-oci/internal/utils"
)

var (
	NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringRequiredOnlyResource = NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceDependencies +
		acctest.GenerateResourceFromRepresentationMap("oci_network_firewall_network_firewall_policy_profile_url_filtering", "test_network_firewall_policy_profile_url_filtering", acctest.Required, acctest.Create, NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringRepresentation)

	NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceConfig = NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceDependencies +
		acctest.GenerateResourceFromRepresentationMap("oci_network_firewall_network_firewall_policy_profile_url_filtering", "test_network_firewall_policy_profile_url_filtering", acctest.Optional, acctest.Update, NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringRepresentation)

	NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringSingularDataSourceRepresentation = map[string]interface{}{
		"network_firewall_policy_id": acctest.Representation{RepType: acctest.Required, Create: `${oci_network_firewall_network_firewall_policy.test_network_firewall_policy.id}`},
		"name":                       acctest.Representation{RepType: acctest.Required, Create: `${oci_network_firewall_network_firewall_policy_profile_url_filtering.test_network_firewall_policy_profile_url_filtering.name}`},
	}

	NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringDataSourceRepresentation = map[string]interface{}{
		"network_firewall_policy_id": acctest.Representation{RepType: acctest.Required, Create: `${oci_network_firewall_network_firewall_policy.test_network_firewall_policy.id}`},
		"display_name":               acctest.Representation{RepType: acctest.Optional, Create: `name`},
		"filter":                     acctest.RepresentationGroup{RepType: acctest.Required, Group: NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringDataSourceFilterRepresentation}}
	NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringDataSourceFilterRepresentation = map[string]interface{}{
		"name":   acctest.Representation{RepType: acctest.Required, Create: `name`},
		"values": acctest.Representation{RepType: acctest.Required, Create: []string{`${oci_network_firewall_network_firewall_policy_profile_url_filtering.test_network_firewall_policy_profile_url_filtering.name}`}},
	}

	NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringRepresentation = map[string]interface{}{
		"actions":                    acctest.RepresentationGroup{RepType: acctest.Required, Group: NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringActionsRepresentation},
		"name":                       acctest.Representation{RepType: acctest.Required, Create: `name`},
		"network_firewall_policy_id": acctest.Representation{RepType: acctest.Required, Create: `${oci_network_firewall_network_firewall_policy.test_network_firewall_policy.id}`},
		"description":                acctest.Representation{RepType: acctest.Optional, Create: `description`, Update: `description2`},
		"is_log_container_page_only": acctest.Representation{RepType: acctest.Optional, Create: `false`, Update: `true`},
		"log_http_headers":           acctest.Representation{RepType: acctest.Optional, Create: []string{`Referer`}, Update: []string{`User-Agent`}},
		"safe_search_enabled":        acctest.Representation{RepType: acctest.Optional, Create: `false`, Update: `true`},
	}
	NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringActionsRepresentation = map[string]interface{}{
		"action": acctest.Representation{RepType: acctest.Required, Create: `ALLOW`, Update: `ALERT`},
		"name":   acctest.Representation{RepType: acctest.Required, Create: `${oci_network_firewall_network_firewall_policy_url_list.test_network_firewall_policy_url_list.name}`, Update: `${oci_network_firewall_network_firewall_policy_url_list.test_network_firewall_policy_url_list.name}`},
		"type":   acctest.Representation{RepType: acctest.Required, Create: `URL_LIST`, Update: `URL_LIST`},
	}

	NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceDependencies = createUrlListResourceConfig
)

// issue-routing-tag: network_firewall/default
func TestNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource_basic(t *testing.T) {
	httpreplay.SetScenario("TestNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource_basic")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()

	compartmentId := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	compartmentIdVariableStr := fmt.Sprintf("variable \"compartment_id\" { default = \"%s\" }\n", compartmentId)

	resourceName := "oci_network_firewall_network_firewall_policy_profile_url_filtering.test_network_firewall_policy_profile_url_filtering"
	datasourceName := "data.oci_network_firewall_network_firewall_policy_profile_url_filterings.test_network_firewall_policy_profile_url_filterings"
	singularDatasourceName := "data.oci_network_firewall_network_firewall_policy_profile_url_filtering.test_network_firewall_policy_profile_url_filtering"

	var resId, resId2 string
	// Save TF content to Create resource with optional properties. This has to be exactly the same as the config part in the "create with optionals" step in the test.
	acctest.SaveConfigContent(config+compartmentIdVariableStr+NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceDependencies+
		acctest.GenerateResourceFromRepresentationMap("oci_network_firewall_network_firewall_policy_profile_url_filtering", "test_network_firewall_policy_profile_url_filtering", acctest.Optional, acctest.Create, NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringRepresentation), "networkfirewall", "networkFirewallPolicyProfileUrlFiltering", t)

	acctest.ResourceTest(t, testAccCheckNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringDestroy, []resource.TestStep{
		// verify Create
		{
			Config: config + compartmentIdVariableStr + NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_network_firewall_network_firewall_policy_profile_url_filtering", "test_network_firewall_policy_profile_url_filtering", acctest.Required, acctest.Create, NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "actions.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "actions.0.action", "ALLOW"),
				resource.TestCheckResourceAttr(resourceName, "actions.0.name", "url_list_1"),
				resource.TestCheckResourceAttr(resourceName, "actions.0.type", "URL_LIST"),
				resource.TestCheckResourceAttr(resourceName, "name", "name"),
				resource.TestCheckResourceAttrSet(resourceName, "network_firewall_policy_id"),

				func(s *terraform.State) (err error) {
					resId, err = acctest.FromInstanceState(s, resourceName, "id")
					return err
				},
			),
		},

		// delete before next Create
		{
			Config: config + compartmentIdVariableStr + NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceDependencies,
		},
		// verify Create with optionals
		{
			Config: config + compartmentIdVariableStr + NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_network_firewall_network_firewall_policy_profile_url_filtering", "test_network_firewall_policy_profile_url_filtering", acctest.Optional, acctest.Create, NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "actions.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "actions.0.action", "ALLOW"),
				resource.TestCheckResourceAttr(resourceName, "actions.0.name", "url_list_1"),
				resource.TestCheckResourceAttr(resourceName, "actions.0.type", "URL_LIST"),
				resource.TestCheckResourceAttr(resourceName, "description", "description"),
				resource.TestCheckResourceAttr(resourceName, "is_log_container_page_only", "false"),
				resource.TestCheckResourceAttr(resourceName, "log_http_headers.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "name", "name"),
				resource.TestCheckResourceAttrSet(resourceName, "network_firewall_policy_id"),
				resource.TestCheckResourceAttrSet(resourceName, "parent_resource_id"),
				resource.TestCheckResourceAttr(resourceName, "safe_search_enabled", "false"),

				func(s *terraform.State) (err error) {
					resId, err = acctest.FromInstanceState(s, resourceName, "id")
					if isEnableExportCompartment, _ := strconv.ParseBool(utils.GetEnvSettingWithDefault("enable_export_compartment", "true")); isEnableExportCompartment {
						exportID := "oci_network_firewall_network_firewall_policy_profile_url_filtering:" + url.PathEscape(resId)
						if errExport := testNetworkFirewallExportNoChanges(t, exportID, compartmentId); errExport != nil {
							return errExport
						}
					}
					return err
				},
			),
		},

		// verify updates to updatable parameters
		{
			Config: config + compartmentIdVariableStr + NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_network_firewall_network_firewall_policy_profile_url_filtering", "test_network_firewall_policy_profile_url_filtering", acctest.Optional, acctest.Update, NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "actions.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "actions.0.action", "ALERT"),
				resource.TestCheckResourceAttr(resourceName, "actions.0.name", "url_list_1"),
				resource.TestCheckResourceAttr(resourceName, "actions.0.type", "URL_LIST"),
				resource.TestCheckResourceAttr(resourceName, "description", "description2"),
				resource.TestCheckResourceAttr(resourceName, "is_log_container_page_only", "true"),
				resource.TestCheckResourceAttr(resourceName, "log_http_headers.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "name", "name"),
				resource.TestCheckResourceAttrSet(resourceName, "network_firewall_policy_id"),
				resource.TestCheckResourceAttrSet(resourceName, "parent_resource_id"),
				resource.TestCheckResourceAttr(resourceName, "safe_search_enabled", "true"),

				func(s *terraform.State) (err error) {
					resId2, err = acctest.FromInstanceState(s, resourceName, "id")
					if resId != resId2 {
						return fmt.Errorf("Resource recreated when it was supposed to be updated.")
					}
					return err
				},
			),
		},
		// verify datasource
		{
			Config: config +
				acctest.GenerateDataSourceFromRepresentationMap("oci_network_firewall_network_firewall_policy_profile_url_filterings", "test_network_firewall_policy_profile_url_filterings", acctest.Optional, acctest.Update, NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringDataSourceRepresentation) +
				compartmentIdVariableStr + NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_network_firewall_network_firewall_policy_profile_url_filtering", "test_network_firewall_policy_profile_url_filtering", acctest.Optional, acctest.Update, NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(datasourceName, "display_name", "name"),
				resource.TestCheckResourceAttrSet(datasourceName, "network_firewall_policy_id"),

				resource.TestCheckResourceAttr(datasourceName, "url_filtering_profile_summary_collection.#", "1"),
				resource.TestCheckResourceAttr(datasourceName, "url_filtering_profile_summary_collection.0.items.#", "1"),
			),
		},
		// verify singular datasource
		{
			Config: config +
				acctest.GenerateDataSourceFromRepresentationMap("oci_network_firewall_network_firewall_policy_profile_url_filtering", "test_network_firewall_policy_profile_url_filtering", acctest.Required, acctest.Create, NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringSingularDataSourceRepresentation) +
				compartmentIdVariableStr + NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceConfig,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttrSet(singularDatasourceName, "network_firewall_policy_id"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "name"),

				resource.TestCheckResourceAttr(singularDatasourceName, "actions.#", "1"),
				resource.TestCheckResourceAttr(singularDatasourceName, "actions.0.action", "ALERT"),
				resource.TestCheckResourceAttr(singularDatasourceName, "actions.0.name", "url_list_1"),
				resource.TestCheckResourceAttr(singularDatasourceName, "actions.0.type", "URL_LIST"),
				resource.TestCheckResourceAttr(singularDatasourceName, "description", "description2"),
				resource.TestCheckResourceAttr(singularDatasourceName, "is_log_container_page_only", "true"),
				resource.TestCheckResourceAttr(singularDatasourceName, "log_http_headers.#", "1"),
				resource.TestCheckResourceAttr(singularDatasourceName, "name", "name"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "parent_resource_id"),
				resource.TestCheckResourceAttr(singularDatasourceName, "safe_search_enabled", "true"),
			),
		},
		// verify resource import
		{
			Config:                  config + NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringRequiredOnlyResource,
			ImportState:             true,
			ImportStateVerify:       true,
			ImportStateVerifyIgnore: []string{},
			ResourceName:            resourceName,
		},
	})
}

// These native acceptance fixtures use temporary policies without creating a firewall.
// They are opt-in through the standard acctest runner; unit tests use mock SDK transports.
func aurlNativePolicyFixture() string {
	return acctest.ProviderTestConfig() + fmt.Sprintf(`
resource "oci_network_firewall_network_firewall_policy" "aurl" {
  compartment_id = %q
  display_name = "aurl-provider-acceptance"
}
resource "oci_network_firewall_network_firewall_policy_url_list" "aurl" {
  network_firewall_policy_id = oci_network_firewall_network_firewall_policy.aurl.id
  name = "aurl_urls"
  urls {
    pattern = "example.com"
    type = "SIMPLE"
  }
}
`, utils.GetEnvSettingWithBlankDefault("compartment_ocid"))
}

func aurlNativeProfileFixture(headers string) string {
	return aurlNativePolicyFixture() + fmt.Sprintf(`
resource "oci_network_firewall_network_firewall_policy_profile_url_filtering" "aurl" {
  network_firewall_policy_id = oci_network_firewall_network_firewall_policy.aurl.id
  name = "aurl_profile"
  %s
  actions {
    name = oci_network_firewall_network_firewall_policy_url_list.aurl.name
    type = "URL_LIST"
    action = "ALERT"
  }
}
`, headers)
}

// issue-routing-tag: network_firewall/default
func TestNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource_rejectHttpHeaderClear(t *testing.T) {
	httpreplay.SetScenario("TestNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource_rejectHttpHeaderClear")
	defer httpreplay.SaveScenario()
	address := "oci_network_firewall_network_firewall_policy_profile_url_filtering.aurl"
	empty := aurlNativeProfileFixture("")
	enabled := aurlNativeProfileFixture(`log_http_headers = ["Referer"]`)
	replaced := aurlNativeProfileFixture(`log_http_headers = ["User-Agent"]`)
	expected := regexp.MustCompile(`Clearing log_http_headers on an existing URL filtering profile is not supported by the API\.`)
	steps := []resource.TestStep{
		{Config: empty, Check: resource.TestCheckResourceAttr(address, "log_http_headers.#", "0")},
		{Config: enabled, Check: resource.TestCheckResourceAttr(address, "log_http_headers.0", "Referer")},
	}
	for _, field := range []string{`log_http_headers = []`, `log_http_headers = null`, ""} {
		steps = append(steps,
			resource.TestStep{Config: aurlNativeProfileFixture(field), ExpectError: expected},
			resource.TestStep{Config: enabled, Check: resource.TestCheckResourceAttr(address, "log_http_headers.0", "Referer")},
		)
	}
	steps = append(steps,
		resource.TestStep{Config: replaced, Check: resource.TestCheckResourceAttr(address, "log_http_headers.0", "User-Agent")},
		resource.TestStep{Config: replaced, ResourceName: address, ImportState: true, ImportStateVerify: true},
		resource.TestStep{Config: empty, Taint: []string{address}, Check: resource.TestCheckResourceAttr(address, "log_http_headers.#", "0")},
	)
	acctest.ResourceTest(t, testAccCheckNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringDestroy, steps)
}

func aurlNativeRuleFixture(profile string, clearCriteria bool) string {
	inspection := `inspection_profiles = []`
	if profile != "" {
		inspection = fmt.Sprintf(`inspection_profiles {
  url_filtering_profile_name = oci_network_firewall_network_firewall_policy_profile_url_filtering.%s.name
}`, profile)
	}
	criteria := `url = [oci_network_firewall_network_firewall_policy_url_list.aurl.name]
    services = [oci_network_firewall_network_firewall_policy_service_list.aurl.name]
    predefined_url_category = ["adult"]`
	if clearCriteria {
		criteria = `url = []
    services = []
    predefined_url_category = []`
	}
	base := aurlNativePolicyFixture()
	if profile != "" {
		base = aurlNativeProfileFixture("") + `
resource "oci_network_firewall_network_firewall_policy_profile_url_filtering" "aurl_second" {
  network_firewall_policy_id = oci_network_firewall_network_firewall_policy.aurl.id
  name = "aurl_second"
  actions {
    name = "adult"
    type = "PRE_DEFINED_CATEGORY"
    action = "BLOCK"
  }
}
`
	}
	return base + fmt.Sprintf(`
resource "oci_network_firewall_network_firewall_policy_service" "aurl" {
  network_firewall_policy_id = oci_network_firewall_network_firewall_policy.aurl.id
  name = "aurl_https"
  type = "TCP_SERVICE"
  port_ranges {
    minimum_port = 443
    maximum_port = 443
  }
}
resource "oci_network_firewall_network_firewall_policy_service_list" "aurl" {
  network_firewall_policy_id = oci_network_firewall_network_firewall_policy.aurl.id
  name = "aurl_services"
  services = [oci_network_firewall_network_firewall_policy_service.aurl.name]
}
resource "oci_network_firewall_network_firewall_policy_security_rule" "aurl" {
  network_firewall_policy_id = oci_network_firewall_network_firewall_policy.aurl.id
  name = "aurl_security"
  action = "ALLOW"
  condition { url = [oci_network_firewall_network_firewall_policy_url_list.aurl.name] }
  %s
}
resource "oci_network_firewall_network_firewall_policy_decryption_rule" "aurl" {
  network_firewall_policy_id = oci_network_firewall_network_firewall_policy.aurl.id
  name = "aurl_decryption"
  action = "NO_DECRYPT"
  condition {
    %s
  }
}
data "oci_network_firewall_network_firewall_policy_security_rule" "aurl" {
  network_firewall_policy_id = oci_network_firewall_network_firewall_policy.aurl.id
  name = oci_network_firewall_network_firewall_policy_security_rule.aurl.name
}
data "oci_network_firewall_network_firewall_policy_decryption_rule" "aurl" {
  network_firewall_policy_id = oci_network_firewall_network_firewall_policy.aurl.id
  name = oci_network_firewall_network_firewall_policy_decryption_rule.aurl.name
}
data "oci_network_firewall_network_firewall_policy_url_list" "aurl" {
  network_firewall_policy_id = oci_network_firewall_network_firewall_policy.aurl.id
  name = oci_network_firewall_network_firewall_policy_url_list.aurl.name
}
`, inspection, criteria)
}

var (
	aurlNativeMissingProfileError  = regexp.MustCompile(`(?s)400-(?:InvalidParameter,\s+|CannotParseRequest,\s+Incorrectly formatted request\.\s+)Referenced URL_FILTERING_PROFILE 'aurl_missing_profile' must exist in the policy`)
	aurlNativeMissingUrlListError  = regexp.MustCompile(`(?s)400-(?:InvalidParameter,\s+|CannotParseRequest,\s+Incorrectly formatted request\.\s+)(URL list aurl_missing_url_list not found\.|Referenced URL_LIST 'aurl_missing_url_list' must exist in the policy)`)
	aurlNativeMissingCategoryError = regexp.MustCompile(`(?s)400-InvalidParameter,\s+URL category action 'aurl_missing_category' must reference an existing URL list in this policy or an\s+active predefined category\.`)
)

// issue-routing-tag: network_firewall/default
func TestNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource_rules(t *testing.T) {
	httpreplay.SetScenario("TestNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource_rules")
	defer httpreplay.SaveScenario()
	policy := "oci_network_firewall_network_firewall_policy.aurl"
	security := "oci_network_firewall_network_firewall_policy_security_rule.aurl"
	decryption := "oci_network_firewall_network_firewall_policy_decryption_rule.aurl"
	urlList := "oci_network_firewall_network_firewall_policy_url_list.aurl"
	attached := aurlNativeRuleFixture("aurl", false)
	swapped := aurlNativeRuleFixture("aurl_second", false)
	cleared := aurlNativeRuleFixture("", true)
	detached := strings.Replace(aurlNativeRuleFixture("aurl_second", true), `inspection_profiles {
  url_filtering_profile_name = oci_network_firewall_network_firewall_policy_profile_url_filtering.aurl_second.name
}`, `inspection_profiles = []`, 1)

	omittedInitial := strings.NewReplacer(
		`inspection_profiles = []`, "",
		`url = []`, "", `services = []`, "", `predefined_url_category = []`, "",
	).Replace(cleared)
	omittedUpdate := strings.NewReplacer(
		`inspection_profiles {
  url_filtering_profile_name = oci_network_firewall_network_firewall_policy_profile_url_filtering.aurl_second.name
}`, "",
		`    url = [oci_network_firewall_network_firewall_policy_url_list.aurl.name]`, "",
		`services = [oci_network_firewall_network_firewall_policy_service_list.aurl.name]`, "",
		`predefined_url_category = ["adult"]`, "",
		`name = "aurl_security"`, `name = "aurl_security"
  description = "Update with profile omitted"`,
		`name = "aurl_decryption"`, `name = "aurl_decryption"
  description = "Update with criteria omitted"`,
	).Replace(swapped)
	categoryOnly := aurlNativeRuleFixture("", false)
	updatedWithoutProfiles := strings.Replace(categoryOnly, `pattern = "example.com"`, `pattern = "example.org"`, 1)
	updatedWithProfiles := strings.Replace(attached, `pattern = "example.com"`, `pattern = "example.net"`, 1)
	ids := map[string]string{}
	checks := func(profileCount, inspectionCount, criteriaCount, pattern string) resource.TestCheckFunc {
		return resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(security, "inspection_profiles.#", inspectionCount),
			resource.TestCheckResourceAttr("data."+security, "inspection_profiles.#", inspectionCount),
			resource.TestCheckResourceAttr(decryption, "condition.0.url.#", criteriaCount),
			resource.TestCheckResourceAttr(decryption, "condition.0.services.#", criteriaCount),
			resource.TestCheckResourceAttr(decryption, "condition.0.predefined_url_category.#", criteriaCount),
			resource.TestCheckResourceAttr("data."+decryption, "condition.0.predefined_url_category.#", criteriaCount),
			resource.TestCheckResourceAttr(urlList, "urls.0.pattern", pattern),
			resource.TestCheckResourceAttr(urlList, "type", "CUSTOM"),
			resource.TestCheckResourceAttr("data."+urlList, "type", "CUSTOM"),
			resource.TestCheckResourceAttr("data."+urlList, "urls.0.pattern", pattern),
			func(s *terraform.State) error {
				for _, address := range []string{policy, security, decryption, urlList} {
					rs := s.RootModule().Resources[address]
					if rs == nil || rs.Primary == nil || rs.Primary.ID == "" {
						return fmt.Errorf("missing resource %s", address)
					}
					if previous, ok := ids[address]; ok && previous != rs.Primary.ID {
						return fmt.Errorf("resource %s was recreated during an update", address)
					}
					ids[address] = rs.Primary.ID
				}
				client := acctest.TestAccProvider.Meta().(*tf_client.OracleClients).NetworkFirewallClient()
				request := oci_network_firewall.ListUrlFilteringProfilesRequest{NetworkFirewallPolicyId: common.String(ids[policy])}
				count := 0
				for {
					response, err := client.ListUrlFilteringProfiles(context.Background(), request)
					if err != nil {
						return err
					}
					count += len(response.Items)
					if response.OpcNextPage == nil || *response.OpcNextPage == "" {
						break
					}
					if request.Page != nil && *request.Page == *response.OpcNextPage {
						return fmt.Errorf("URL filtering profile listing repeated a pagination token")
					}
					request.Page = response.OpcNextPage
				}
				if strconv.Itoa(count) != profileCount {
					return fmt.Errorf("expected exactly %s URL filtering profiles, got %d", profileCount, count)
				}
				return nil
			},
		)
	}
	acctest.ResourceTest(t, testAccCheckNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringDestroy, []resource.TestStep{
		// Omitted fields on creation do not invent an inspection profile or decryption criteria.
		{Config: omittedInitial, Check: checks("0", "0", "0", "example.com")},
		{Config: omittedInitial, PlanOnly: true},
		// Fresh policy with no AURL profiles; then category-based decryption without profiles.
		{Config: cleared, Check: checks("0", "0", "0", "example.com")},
		{Config: cleared, PlanOnly: true},
		{Config: categoryOnly, Check: checks("0", "0", "1", "example.com")},
		{Config: updatedWithoutProfiles, Check: checks("0", "0", "1", "example.org")},
		{Config: updatedWithoutProfiles, PlanOnly: true},
		{Config: updatedWithoutProfiles, ResourceName: security, ImportState: true, ImportStateVerify: true},
		{Config: updatedWithoutProfiles, ResourceName: decryption, ImportState: true, ImportStateVerify: true},
		{Config: updatedWithoutProfiles, ResourceName: urlList, ImportState: true, ImportStateVerify: true},
		// The same subcomponents with a custom-list AURL profile, then a predefined-category profile.
		{Config: attached, Check: checks("2", "1", "1", "example.com")},
		{Config: updatedWithProfiles, Check: checks("2", "1", "1", "example.net")},
		{Config: updatedWithProfiles, PlanOnly: true},
		{Config: updatedWithProfiles, ResourceName: urlList, ImportState: true, ImportStateVerify: true},
		{Config: swapped, Check: resource.ComposeTestCheckFunc(checks("2", "1", "1", "example.com"), resource.TestCheckResourceAttr(security, "inspection_profiles.0.url_filtering_profile_name", "aurl_second"))},
		// Optional+Computed fields preserve refreshed values when omitted on update.
		{Config: omittedUpdate, Check: resource.ComposeTestCheckFunc(checks("2", "1", "1", "example.com"), resource.TestCheckResourceAttr(security, "inspection_profiles.0.url_filtering_profile_name", "aurl_second"))},
		{Config: omittedUpdate, PlanOnly: true},
		// Detach the profile before deleting it; deleting a referenced profile correctly returns Conflict.
		{Config: detached, Check: checks("2", "0", "0", "example.com")},
		{Config: detached, PlanOnly: true},
		// Remove both profile objects, then restore them without replacing the rules/list.
		{Config: cleared, Check: checks("0", "0", "0", "example.com")},
		{Config: cleared, PlanOnly: true},
		{Config: attached, Check: checks("2", "1", "1", "example.com")},
		{Config: attached, ResourceName: security, ImportState: true, ImportStateVerify: true},
		{Config: attached, ResourceName: decryption, ImportState: true, ImportStateVerify: true},
		{Config: strings.Replace(attached, `url_filtering_profile_name = oci_network_firewall_network_firewall_policy_profile_url_filtering.aurl.name`, `url_filtering_profile_name = "aurl_missing_profile"`, 1), ExpectError: aurlNativeMissingProfileError},
		{Config: attached, Check: checks("2", "1", "1", "example.com")},
		{Config: strings.Replace(attached, `url = [oci_network_firewall_network_firewall_policy_url_list.aurl.name]`, `url = ["aurl_missing_url_list"]`, -1), ExpectError: aurlNativeMissingUrlListError},
		{Config: attached, Check: checks("2", "1", "1", "example.com")},
	})
}

// issue-routing-tag: network_firewall/default
func TestNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource_predefined(t *testing.T) {
	httpreplay.SetScenario("TestNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource_predefined")
	defer httpreplay.SaveScenario()
	address := "oci_network_firewall_network_firewall_policy_profile_url_filtering.aurl"
	custom := aurlNativeProfileFixture("")
	predefined := strings.Replace(custom, `name = oci_network_firewall_network_firewall_policy_url_list.aurl.name`, `name = "adult"`, 1)
	predefined = strings.Replace(predefined, `type = "URL_LIST"`, `type = "PRE_DEFINED_CATEGORY"`, 1)
	acctest.ResourceTest(t, testAccCheckNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringDestroy, []resource.TestStep{
		{Config: predefined, Check: resource.TestCheckResourceAttr(address, "actions.0.type", "PRE_DEFINED_CATEGORY")},
		{Config: strings.Replace(predefined, `name = "adult"`, `name = "aurl_missing_category"`, 1), ExpectError: aurlNativeMissingCategoryError},
		{Config: custom, Check: resource.TestCheckResourceAttr(address, "actions.0.type", "URL_LIST")},
		{Config: custom, ResourceName: address, ImportState: true, ImportStateVerify: true},
	})
}

func TestUnitAurlNativeMissingReferenceErrors(t *testing.T) {
	profileMessage := "400-CannotParseRequest, Incorrectly formatted request. Referenced URL_FILTERING_PROFILE 'aurl_missing_profile' must exist in the policy and not be pending deletion; categories must be active."
	urlListMessage := "400-CannotParseRequest, Incorrectly formatted request. URL list aurl_missing_url_list not found."
	categoryMessage := "400-InvalidParameter, URL category action 'aurl_missing_category' must reference an existing URL list in this policy or an active predefined category."
	for _, test := range []struct {
		name      string
		pattern   *regexp.Regexp
		message   string
		wantMatch bool
	}{
		{"missing_profile", aurlNativeMissingProfileError, profileMessage, true},
		{"missing_security_url_list", aurlNativeMissingUrlListError, urlListMessage, true},
		{"missing_decryption_url_list", aurlNativeMissingUrlListError, "400-CannotParseRequest, Incorrectly formatted request. Referenced URL_LIST 'aurl_missing_url_list' must exist in the policy and not be pending deletion; categories must be active.", true},
		{"missing_category", aurlNativeMissingCategoryError, categoryMessage, true},
		{"missing_profile_current_api", aurlNativeMissingProfileError, "400-InvalidParameter, Referenced URL_FILTERING_PROFILE 'aurl_missing_profile' must exist in the policy and not be pending deletion; categories must be active.", true},
		{"missing_security_url_list_current_api", aurlNativeMissingUrlListError, "400-InvalidParameter, URL list aurl_missing_url_list not found.", true},
		{"missing_decryption_url_list_current_api", aurlNativeMissingUrlListError, "400-InvalidParameter, Referenced URL_LIST 'aurl_missing_url_list' must exist in the policy and not be pending deletion; categories must be active.", true},
		{"url_list_wrong_code", aurlNativeMissingUrlListError, "400-InvalidArgument, URL list aurl_missing_url_list not found.", false},
		{"profile_wrong_status", aurlNativeMissingProfileError, strings.Replace(profileMessage, "400-CannotParseRequest", "404-NotAuthorizedOrNotFound", 1), false},
		{"profile_server_error", aurlNativeMissingProfileError, strings.Replace(profileMessage, "400-CannotParseRequest", "500-InternalError", 1), false},
		{"profile_wrong_code", aurlNativeMissingProfileError, strings.Replace(profileMessage, "CannotParseRequest", "InvalidArgument", 1), false},
		{"profile_wrong_identifier", aurlNativeMissingProfileError, strings.Replace(profileMessage, "aurl_missing_profile", "unrelated_profile", 1), false},
		{"profile_unrelated_validation", aurlNativeMissingProfileError, "400-CannotParseRequest, Incorrectly formatted request. aurl_missing_profile has an invalid field.", false},
		{"url_list_wrong_identifier", aurlNativeMissingUrlListError, strings.Replace(urlListMessage, "aurl_missing_url_list", "unrelated_url_list", 1), false},
		{"category_wrong_status", aurlNativeMissingCategoryError, strings.Replace(categoryMessage, "400-InvalidParameter", "404-NotAuthorizedOrNotFound", 1), false},
		{"category_wrong_identifier", aurlNativeMissingCategoryError, strings.Replace(categoryMessage, "aurl_missing_category", "unrelated_category", 1), false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := test.pattern.MatchString(test.message); got != test.wantMatch {
				t.Fatalf("reference error match = %v, want %v for %q", got, test.wantMatch, test.message)
			}
		})
	}
}

func TestUnitAurlNativeFixtureSyntax(t *testing.T) {
	for name, config := range map[string]string{
		"without_headers":                        aurlNativeProfileFixture(""),
		"with_headers":                           aurlNativeProfileFixture(`log_http_headers = ["Referer"]`),
		"empty_headers":                          aurlNativeProfileFixture(`log_http_headers = []`),
		"null_headers":                           aurlNativeProfileFixture(`log_http_headers = null`),
		"rules_attached":                         aurlNativeRuleFixture("aurl", false),
		"rules_swapped":                          aurlNativeRuleFixture("aurl_second", false),
		"rules_cleared":                          aurlNativeRuleFixture("", true),
		"decryption_categories_without_profiles": aurlNativeRuleFixture("", false),
	} {
		t.Run(name, func(t *testing.T) {
			if _, diagnostics := hclsyntax.ParseConfig([]byte(config), "aurl_fixture.tf", hcl.Pos{Line: 1, Column: 1}); diagnostics.HasErrors() {
				t.Fatal(diagnostics.Error())
			}
		})
	}
}

func testAccCheckNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringDestroy(s *terraform.State) error {
	noResourceFound := true
	client := acctest.TestAccProvider.Meta().(*tf_client.OracleClients).NetworkFirewallClient()
	for _, rs := range s.RootModule().Resources {
		if rs.Type == "oci_network_firewall_network_firewall_policy_profile_url_filtering" {
			noResourceFound = false
			request := oci_network_firewall.GetUrlFilteringProfileRequest{}

			if value, ok := rs.Primary.Attributes["network_firewall_policy_id"]; ok {
				request.NetworkFirewallPolicyId = &value
			}

			if value, ok := rs.Primary.Attributes["name"]; ok {
				request.UrlFilteringProfileName = &value
			}

			request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(true, "network_firewall")

			_, err := client.GetUrlFilteringProfile(context.Background(), request)

			if err == nil {
				return fmt.Errorf("resource still exists")
			}

			//Verify that exception is for '404 not found'.
			if failure, isServiceError := common.IsServiceError(err); !isServiceError || failure.GetHTTPStatusCode() != 404 {
				return err
			}
		}
	}
	if noResourceFound {
		return fmt.Errorf("at least one resource was expected from the state file, but could not be found")
	}

	return nil
}

func init() {
	if acctest.DependencyGraph == nil {
		acctest.InitDependencyGraph()
	}
	if !acctest.InSweeperExcludeList("NetworkFirewallNetworkFirewallPolicyProfileUrlFiltering") {
		resource.AddTestSweepers("NetworkFirewallNetworkFirewallPolicyProfileUrlFiltering", &resource.Sweeper{
			Name:         "NetworkFirewallNetworkFirewallPolicyProfileUrlFiltering",
			Dependencies: acctest.DependencyGraph["networkFirewallPolicyProfileUrlFiltering"],
			F:            sweepNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource,
		})
	}
}

func sweepNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource(compartment string) error {
	networkFirewallClient := acctest.GetTestClients(&schema.ResourceData{}).NetworkFirewallClient()
	networkFirewallPolicyProfileUrlFilteringIds, err := getNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringIds(compartment)
	if err != nil {
		return err
	}
	for _, networkFirewallPolicyProfileUrlFilteringId := range networkFirewallPolicyProfileUrlFilteringIds {
		if ok := acctest.SweeperDefaultResourceId[networkFirewallPolicyProfileUrlFilteringId]; !ok {
			parts := strings.Split(networkFirewallPolicyProfileUrlFilteringId, "/")
			if len(parts) != 5 {
				return fmt.Errorf("invalid profile composite ID %q", networkFirewallPolicyProfileUrlFilteringId)
			}
			policyID, err := url.PathUnescape(parts[1])
			if err != nil {
				return err
			}
			name, err := url.PathUnescape(parts[4])
			if err != nil {
				return err
			}
			deleteUrlFilteringProfileRequest := oci_network_firewall.DeleteUrlFilteringProfileRequest{NetworkFirewallPolicyId: &policyID, UrlFilteringProfileName: &name}

			deleteUrlFilteringProfileRequest.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(true, "network_firewall")
			_, error := networkFirewallClient.DeleteUrlFilteringProfile(context.Background(), deleteUrlFilteringProfileRequest)
			if error != nil {
				fmt.Printf("Error deleting NetworkFirewallPolicyProfileUrlFiltering %s %s, It is possible that the resource is already deleted. Please verify manually \n", networkFirewallPolicyProfileUrlFilteringId, error)
				continue
			}
		}
	}
	return nil
}

func getNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringIds(compartment string) ([]string, error) {
	ids := acctest.GetResourceIdsToSweep(compartment, "NetworkFirewallPolicyProfileUrlFilteringId")
	if ids != nil {
		return ids, nil
	}
	var resourceIds []string
	compartmentId := compartment
	networkFirewallClient := acctest.GetTestClients(&schema.ResourceData{}).NetworkFirewallClient()

	listUrlFilteringProfilesRequest := oci_network_firewall.ListUrlFilteringProfilesRequest{}

	networkFirewallPolicyIds, error := getNetworkFirewallPolicyIds(compartment)
	if error != nil {
		return resourceIds, fmt.Errorf("Error getting networkFirewallPolicyId required for NetworkFirewallPolicyProfileUrlFiltering resource requests \n")
	}
	for _, networkFirewallPolicyId := range networkFirewallPolicyIds {
		listUrlFilteringProfilesRequest.NetworkFirewallPolicyId = &networkFirewallPolicyId

		listUrlFilteringProfilesResponse, err := networkFirewallClient.ListUrlFilteringProfiles(context.Background(), listUrlFilteringProfilesRequest)

		if err != nil {
			return resourceIds, fmt.Errorf("Error getting NetworkFirewallPolicyProfileUrlFiltering list for compartment id : %s , %s \n", compartmentId, err)
		}
		for _, networkFirewallPolicyProfileUrlFiltering := range listUrlFilteringProfilesResponse.Items {
			id := "networkFirewallPolicies/" + url.PathEscape(networkFirewallPolicyId) + "/profiles/urlFiltering/" + url.PathEscape(*networkFirewallPolicyProfileUrlFiltering.Name)
			resourceIds = append(resourceIds, id)
			acctest.AddResourceIdToSweeperResourceIdMap(compartmentId, "NetworkFirewallPolicyProfileUrlFilteringId", id)
		}

	}
	return resourceIds, nil
}

// issue-routing-tag: network_firewall/default
func TestNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource_actionContract(t *testing.T) {
	httpreplay.SetScenario("TestNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource_actionContract")
	defer httpreplay.SaveScenario()
	config := func(action string) string {
		return strings.Replace(aurlNativeProfileFixture(""), `action = "ALERT"`, `action = "`+action+`"`, 1)
	}
	address := "oci_network_firewall_network_firewall_policy_profile_url_filtering.aurl"
	warnError := regexp.MustCompile(`(?s)400-InvalidParameter,\s+Invalid UrlFilteringActionType: WARN`)
	steps := []resource.TestStep{
		{Config: config("WARN"), ExpectError: warnError},
		{Config: config("BLOCK"), Check: resource.TestCheckResourceAttr(address, "actions.0.action", "BLOCK")},
		{Config: config("WARN"), ExpectError: warnError},
		{Config: config("BLOCK"), PlanOnly: true},
	}
	for _, action := range []string{"ALLOW", "ALERT", "BLOCK"} {
		steps = append(steps,
			resource.TestStep{Config: config(action), Check: resource.TestCheckResourceAttr(address, "actions.0.action", action)},
			resource.TestStep{Config: config(action), ResourceName: address, ImportState: true, ImportStateVerify: true},
		)
	}
	acctest.ResourceTest(t, testAccCheckNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringDestroy, steps)
}

// The URL-profile and URL-list tests require exported state to produce an empty plan.
func testNetworkFirewallExportNoChanges(t *testing.T, exportID, compartmentID string) error {
	t.Helper()
	pluginDir := utils.GetEnvSettingWithBlankDefault("provider_bin_path")
	if pluginDir == "" {
		return fmt.Errorf("provider_bin_path must point to the provider under test")
	}
	terraformPath := utils.GetEnvSettingWithBlankDefault("terraform_bin_path")
	if terraformPath == "" {
		var err error
		terraformPath, err = exec.LookPath("terraform")
		if err != nil {
			return err
		}
	}

	outputDir := t.TempDir()
	var tfVersion tf_export.TfHclVersion = &tf_export.TfHclVersion12{Value: tf_export.TfVersion12}
	args := tf_export.ExportCommandArgs{
		CompartmentId: &compartmentID,
		OutputDir:     &outputDir,
		Services:      []string{"network_firewall", "availability_domain"},
		IDs:           []string{exportID},
		GenerateState: true,
		TFVersion:     &tfVersion,
		Parallelism:   1,
	}
	utils.Log("-------------------------------- Executing Resource Discovery Sub-Step --------------------------------")
	defer utils.Log("-------------------------------- Exiting Resource Discovery Sub-Step --------------------------------")
	if err, status := resourcediscovery.RunExportCommand(&args); err != nil {
		return fmt.Errorf("Network Firewall export failed: %w", err)
	} else if status != resourcediscovery.StatusSuccess {
		return fmt.Errorf("Network Firewall export was incomplete: status %v", status)
	}

	tf, err := tfexec.NewTerraform(outputDir, terraformPath)
	if err != nil {
		return err
	}
	tf.SetStdout(os.Stdout)
	tf.SetStderr(os.Stderr)
	t.Setenv("TF_VAR_compartment_ocid", compartmentID)
	ctx := context.Background()
	if err := tf.Init(ctx, tfexec.PluginDir(pluginDir)); err != nil {
		return fmt.Errorf("Network Firewall export init failed: %w", err)
	}
	hasChanges, err := tf.Plan(ctx)
	if err != nil {
		return fmt.Errorf("Network Firewall export plan failed: %w", err)
	}
	if hasChanges {
		return fmt.Errorf("Network Firewall export plan contains unexpected changes; expected no changes after export")
	}
	return nil
}
