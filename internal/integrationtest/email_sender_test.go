// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package integrationtest

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/oracle/terraform-provider-oci/internal/acctest"
	tf_client "github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/resourcediscovery"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
	"github.com/oracle/terraform-provider-oci/internal/utils"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/oracle/oci-go-sdk/v65/common"
	oci_email "github.com/oracle/oci-go-sdk/v65/email"
	oci_identity "github.com/oracle/oci-go-sdk/v65/identity"

	"github.com/oracle/terraform-provider-oci/httpreplay"
	emailpkg "github.com/oracle/terraform-provider-oci/internal/service/email"
)

var (
	ignoreEmailSenderDefinedTagsChangesRepresentation = map[string]interface{}{
		"ignore_changes": acctest.Representation{RepType: acctest.Required, Create: []string{`defined_tags`}},
	}
	EmailSenderRequiredOnlyResource = EmailSenderResourceDependencies +
		acctest.GenerateResourceFromRepresentationMap("oci_email_sender", "test_sender", acctest.Required, acctest.Create, EmailSenderRepresentation)

	EmailSenderResourceConfig = EmailSenderResourceDependencies +
		acctest.GenerateResourceFromRepresentationMap("oci_email_sender", "test_sender", acctest.Optional, acctest.Update, EmailSenderRepresentation)

	EmailEmailSenderSingularDataSourceRepresentation = map[string]interface{}{
		"sender_id": acctest.Representation{RepType: acctest.Required, Create: `${oci_email_sender.test_sender.id}`},
	}

	EmailEmailSenderDataSourceRepresentation = map[string]interface{}{
		"compartment_id": acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"domain":         acctest.Representation{RepType: acctest.Optional, Create: `example.com`},
		"email_address":  acctest.Representation{RepType: acctest.Optional, Create: `johnsmithtester@example.com`},
		"state":          acctest.Representation{RepType: acctest.Optional, Create: `ACTIVE`},
		"filter":         acctest.RepresentationGroup{RepType: acctest.Required, Group: EmailSenderDataSourceFilterRepresentation}}
	EmailSenderDataSourceFilterRepresentation = map[string]interface{}{
		"name":   acctest.Representation{RepType: acctest.Required, Create: `id`},
		"values": acctest.Representation{RepType: acctest.Required, Create: []string{`${oci_email_sender.test_sender.id}`}},
	}

	EmailSenderRepresentation = map[string]interface{}{
		"compartment_id": acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"email_address":  acctest.Representation{RepType: acctest.Required, Create: `johnsmithtester@example.com`},
		"defined_tags":   acctest.Representation{RepType: acctest.Optional, Create: `${map("${oci_identity_tag_namespace.tag-namespace1.name}.${oci_identity_tag.tag1.name}", "value")}`, Update: `${map("${oci_identity_tag_namespace.tag-namespace1.name}.${oci_identity_tag.tag1.name}", "updatedValue")}`},
		"freeform_tags":  acctest.Representation{RepType: acctest.Optional, Create: map[string]string{"Department": "Finance"}, Update: map[string]string{"Department": "Accounting"}},
		"lifecycle":      acctest.RepresentationGroup{RepType: acctest.Required, Group: ignoreEmailSenderDefinedTagsChangesRepresentation},
	}

	SenderEmailIpPoolRepresentation = map[string]interface{}{
		"compartment_id": acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"name":           acctest.Representation{RepType: acctest.Required, Create: `tf-ip-pool-sender`},
		"outbound_ips": acctest.Representation{
			RepType: acctest.Required,
			Create:  []string{`${var.ip1}`, `${var.ip2}`},
			Update:  []string{`${var.ip1}`, `${var.ip2}`},
		},
		"last_ip_drain_period_in_hours": acctest.Representation{
			RepType: acctest.Optional,
			Create:  0,
			Update:  0,
		},
		"description":   acctest.Representation{RepType: acctest.Optional, Create: `description`, Update: `description`},
		"freeform_tags": acctest.Representation{RepType: acctest.Optional, Create: map[string]string{"Department": "Finance"}, Update: map[string]string{"Department": "Accounting"}},
	}
	EmailSenderResourceDependencies = DefinedTagsDependencies
)

// issue-routing-tag: email/default
func TestEmailSenderResource_basic(t *testing.T) {
	httpreplay.SetScenario("TestEmailSenderResource_basic")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()

	compartmentId := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	compartmentIdVariableStr := fmt.Sprintf("variable \"compartment_id\" { default = \"%s\" }\n", compartmentId)

	compartmentIdU := utils.GetEnvSettingWithDefault("compartment_id_for_update", compartmentId)
	compartmentIdUVariableStr := fmt.Sprintf("variable \"compartment_id_for_update\" { default = \"%s\" }\n", compartmentIdU)

	resourceName := "oci_email_sender.test_sender"
	datasourceName := "data.oci_email_senders.test_senders"
	singularDatasourceName := "data.oci_email_sender.test_sender"

	var resId, resId2 string
	// Save TF content to Create resource with optional properties. This has to be exactly the same as the config part in the "Create with optionals" step in the test.
	acctest.SaveConfigContent(config+compartmentIdVariableStr+EmailSenderResourceDependencies+
		acctest.GenerateResourceFromRepresentationMap("oci_email_sender", "test_sender", acctest.Optional, acctest.Create, EmailSenderRepresentation), "email", "sender", t)

	acctest.ResourceTest(t, testAccCheckEmailSenderDestroy, []resource.TestStep{
		// verify Create
		{
			Config: config + compartmentIdVariableStr + EmailSenderResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_email_sender", "test_sender", acctest.Required, acctest.Create, EmailSenderRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "email_address", "johnsmithtester@example.com"),

				func(s *terraform.State) (err error) {
					resId, err = acctest.FromInstanceState(s, resourceName, "id")
					return err
				},
			),
		},

		// delete before next Create
		{
			Config: config + compartmentIdVariableStr + EmailSenderResourceDependencies,
		},
		// verify Create with optionals
		{
			Config: config + compartmentIdVariableStr + EmailSenderResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_email_sender", "test_sender", acctest.Optional, acctest.Create, EmailSenderRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "email_address", "johnsmithtester@example.com"),
				resource.TestCheckResourceAttr(resourceName, "freeform_tags.%", "1"),
				resource.TestCheckResourceAttrSet(resourceName, "id"),

				func(s *terraform.State) (err error) {
					resId, err = acctest.FromInstanceState(s, resourceName, "id")
					if isEnableExportCompartment, _ := strconv.ParseBool(utils.GetEnvSettingWithDefault("enable_export_compartment", "true")); isEnableExportCompartment {
						if errExport := resourcediscovery.TestExportCompartmentWithResourceName(&resId, &compartmentId, resourceName); errExport != nil {
							return errExport
						}
					}
					return err
				},
			),
		},

		// verify Update to the compartment (the compartment will be switched back in the next step)
		{
			Config: config + compartmentIdVariableStr + compartmentIdUVariableStr + EmailSenderResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_email_sender", "test_sender", acctest.Optional, acctest.Create,
					acctest.RepresentationCopyWithNewProperties(EmailSenderRepresentation, map[string]interface{}{
						"compartment_id": acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id_for_update}`},
					})),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentIdU),
				resource.TestCheckResourceAttr(resourceName, "email_address", "johnsmithtester@example.com"),
				resource.TestCheckResourceAttr(resourceName, "freeform_tags.%", "1"),
				resource.TestCheckResourceAttrSet(resourceName, "id"),

				func(s *terraform.State) (err error) {
					resId2, err = acctest.FromInstanceState(s, resourceName, "id")
					if resId != resId2 {
						return fmt.Errorf("resource recreated when it was supposed to be updated")
					}
					return err
				},
			),
		},

		// verify updates to updatable parameters
		{
			Config: config + compartmentIdVariableStr + EmailSenderResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_email_sender", "test_sender", acctest.Optional, acctest.Update, EmailSenderRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "email_address", "johnsmithtester@example.com"),
				resource.TestCheckResourceAttr(resourceName, "freeform_tags.%", "1"),
				resource.TestCheckResourceAttrSet(resourceName, "id"),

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
				acctest.GenerateDataSourceFromRepresentationMap("oci_email_senders", "test_senders", acctest.Optional, acctest.Update, EmailEmailSenderDataSourceRepresentation) +
				compartmentIdVariableStr + EmailSenderResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_email_sender", "test_sender", acctest.Optional, acctest.Update, EmailSenderRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(datasourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(datasourceName, "email_address", "johnsmithtester@example.com"),
				resource.TestCheckResourceAttr(datasourceName, "state", "ACTIVE"),

				resource.TestCheckResourceAttr(datasourceName, "senders.#", "1"),
				resource.TestCheckResourceAttr(datasourceName, "senders.0.compartment_id", compartmentId),
				resource.TestCheckResourceAttr(datasourceName, "senders.0.email_address", "johnsmithtester@example.com"),
				resource.TestCheckResourceAttr(datasourceName, "senders.0.freeform_tags.%", "1"),
				resource.TestCheckResourceAttrSet(datasourceName, "senders.0.id"),
				resource.TestCheckResourceAttrSet(datasourceName, "senders.0.state"),
				resource.TestCheckResourceAttrSet(datasourceName, "senders.0.time_created"),
			),
		},
		// verify singular datasource
		{
			Config: config +
				acctest.GenerateDataSourceFromRepresentationMap("oci_email_sender", "test_sender", acctest.Required, acctest.Create, EmailEmailSenderSingularDataSourceRepresentation) +
				compartmentIdVariableStr + EmailSenderResourceConfig,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttrSet(singularDatasourceName, "sender_id"),

				resource.TestCheckResourceAttr(singularDatasourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(singularDatasourceName, "email_address", "johnsmithtester@example.com"),
				resource.TestCheckResourceAttr(singularDatasourceName, "freeform_tags.%", "1"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "id"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "is_spf"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "state"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "time_created"),
			),
		},
		// verify resource import
		{
			Config:                  config + compartmentIdVariableStr + EmailSenderRequiredOnlyResource,
			ImportState:             true,
			ImportStateVerify:       true,
			ImportStateVerifyIgnore: []string{},
			ResourceName:            resourceName,
		},
	})
}

// issue-routing-tag: email/default
func TestEmailSenderResource_compartmentIsolation(t *testing.T) {
	httpreplay.SetScenario("TestEmailSenderResource_compartmentIsolation")
	defer httpreplay.SaveScenario()

	compartmentA := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	compartmentB := utils.GetEnvSettingWithBlankDefault("compartment_id_for_update")
	if compartmentA == "" || compartmentB == "" || compartmentA == compartmentB {
		t.Skip("compartment isolation requires distinct compartment_ocid and compartment_id_for_update values")
	}

	// Both domains deliberately have the same name. Domain OCIDs must isolate their senders.
	domainName := fmt.Sprintf("tf-cied-%d.email.ap-mumbai-1.oci.oc-test.com", time.Now().UnixNano())
	base := acctest.ProviderTestConfig() + fmt.Sprintf(`
resource "oci_email_email_domain" "isolation_a" {
  compartment_id = %q
  name = %q
}
resource "oci_email_email_domain" "isolation_b" {
  compartment_id = %q
  name = %q
}
resource "oci_email_sender" "isolation_b" {
  compartment_id = %q
  email_address = %q
  email_domain_id = oci_email_email_domain.isolation_b.id
}
`, compartmentA, domainName, compartmentB, domainName, compartmentB, "sender-b@"+domainName)

	configuration := func(domain string) string {
		config := base + fmt.Sprintf(`
resource "oci_email_sender" "isolation_a" {
  compartment_id = %q
  email_address = %q
  email_domain_id = oci_email_email_domain.%s.id
}
data "oci_email_sender" "isolation_a" {
  sender_id = oci_email_sender.isolation_a.id
}
`, compartmentA, "sender-a@"+domainName, domain)
		for _, query := range []struct{ name, compartment, domain string }{
			{"a_a", compartmentA, "isolation_a"},
			{"a_b", compartmentA, "isolation_b"},
			{"b_a", compartmentB, "isolation_a"},
			{"b_b", compartmentB, "isolation_b"},
		} {
			// Do not add client-side ID filters or email-address filters: they can hide leakage.
			config += fmt.Sprintf(`
data "oci_email_senders" "%s" {
  compartment_id = %q
  email_domain_id = oci_email_email_domain.%s.id
  depends_on = [oci_email_sender.isolation_a, oci_email_sender.isolation_b]
}
`, query.name, query.compartment, query.domain)
		}
		return config
	}

	// A cross-tenancy run cannot establish compartment isolation within one tenancy.
	checkSameTenancy := func(_ *terraform.State) error {
		client := acctest.TestAccProvider.Meta().(*tf_client.OracleClients).IdentityClient()
		for _, compartment := range []string{compartmentA, compartmentB} {
			parent := compartment
			seen := map[string]bool{}
			for !strings.HasPrefix(parent, "ocid1.tenancy.") {
				if parent == "" || seen[parent] {
					return fmt.Errorf("cannot resolve tenancy for compartment %s", compartment)
				}
				seen[parent] = true
				response, err := client.GetCompartment(context.Background(), oci_identity.GetCompartmentRequest{CompartmentId: &parent})
				if err != nil {
					return fmt.Errorf("cannot verify isolation compartment tenancy: %w", err)
				}
				if response.CompartmentId == nil {
					return fmt.Errorf("missing parent for isolation compartment %s", parent)
				}
				parent = *response.CompartmentId
			}
			if parent != acctest.GetTenancyOcid() {
				return fmt.Errorf("isolation compartment %s must belong to configured test tenancy %s, got %s", compartment, acctest.GetTenancyOcid(), parent)
			}
		}
		return nil
	}

	var senderID string
	checks := func(domain, populated, empty string) resource.TestCheckFunc {
		return resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttrPair("oci_email_sender.isolation_a", "email_domain_id", "oci_email_email_domain."+domain, "id"),
			resource.TestCheckResourceAttrPair("data.oci_email_sender.isolation_a", "email_domain_id", "oci_email_email_domain."+domain, "id"),
			resource.TestCheckResourceAttr("oci_email_sender.isolation_a", "compartment_id", compartmentA),
			resource.TestCheckResourceAttr("data.oci_email_senders."+populated, "senders.#", "1"),
			resource.TestCheckResourceAttrPair("data.oci_email_senders."+populated, "senders.0.id", "oci_email_sender.isolation_a", "id"),
			resource.TestCheckResourceAttrPair("data.oci_email_senders."+populated, "senders.0.email_domain_id", "oci_email_email_domain."+domain, "id"),
			resource.TestCheckResourceAttr("data.oci_email_senders."+empty, "senders.#", "0"),
			resource.TestCheckResourceAttr("data.oci_email_senders.b_a", "senders.#", "0"),
			resource.TestCheckResourceAttr("data.oci_email_senders.b_b", "senders.#", "1"),
			resource.TestCheckResourceAttrPair("data.oci_email_senders.b_b", "senders.0.id", "oci_email_sender.isolation_b", "id"),
			resource.TestCheckResourceAttrPair("data.oci_email_senders.b_b", "senders.0.email_domain_id", "oci_email_email_domain.isolation_b", "id"),
			func(s *terraform.State) error {
				id, err := acctest.FromInstanceState(s, "oci_email_sender.isolation_a", "id")
				if err != nil {
					return err
				}
				if senderID != "" && senderID != id {
					return fmt.Errorf("sender was recreated when its email_domain_id changed")
				}
				senderID = id
				return nil
			},
		)
	}

	const senderResource = "oci_email_sender.isolation_a"
	const domainResource = "oci_email_email_domain.isolation_a"
	// First prove automatic association without configuring email_domain_id.
	senderConfig := acctest.ProviderTestConfig() + fmt.Sprintf(`
resource "oci_email_sender" "isolation_a" {
  compartment_id = %q
  email_address = %q
}
`, compartmentA, "sender-a@"+domainName)
	domainConfig := senderConfig + fmt.Sprintf(`
resource "oci_email_email_domain" "isolation_a" {
  compartment_id = %q
  name = %q
}
`, compartmentA, domainName)

	acctest.ResourceTest(t, testAccCheckEmailSenderDestroy, []resource.TestStep{
		{
			Config: senderConfig,
			Check: resource.ComposeAggregateTestCheckFunc(
				checkSameTenancy,
				resource.TestCheckResourceAttr(senderResource, "state", "ACTIVE"),
				func(s *terraform.State) error {
					var err error
					senderID, err = acctest.FromInstanceState(s, senderResource, "id")
					if err != nil {
						return err
					}
					client := acctest.TestAccProvider.Meta().(*tf_client.OracleClients).EmailClient()
					response, err := client.GetSender(context.Background(), oci_email.GetSenderRequest{SenderId: common.String(senderID)})
					if err != nil {
						return err
					}
					if response.LifecycleState != oci_email.SenderLifecycleStateActive {
						return fmt.Errorf("sender must be ACTIVE before creating domain, got %s", response.LifecycleState)
					}
					if response.EmailDomainId != nil && *response.EmailDomainId != "" {
						return fmt.Errorf("sender already has domain association %s before domain creation", *response.EmailDomainId)
					}
					return nil
				},
			),
		},
		{
			Config: domainConfig,
			Check: func(s *terraform.State) error {
				id, err := acctest.FromInstanceState(s, senderResource, "id")
				if err != nil {
					return err
				}
				if id != senderID {
					return fmt.Errorf("sender was recreated during domain creation")
				}
				domainID, err := acctest.FromInstanceState(s, domainResource, "id")
				if err != nil {
					return err
				}
				client := acctest.TestAccProvider.Meta().(*tf_client.OracleClients).EmailClient()
				wait := &retry.StateChangeConf{
					Pending: []string{"WAITING"}, Target: []string{"ASSOCIATED"},
					Timeout: 5 * time.Minute, MinTimeout: 5 * time.Second,
					Refresh: func() (interface{}, string, error) {
						response, err := client.GetSender(context.Background(), oci_email.GetSenderRequest{SenderId: common.String(senderID)})
						if err != nil {
							return nil, "", err
						}
						if response.EmailDomainId != nil && *response.EmailDomainId == domainID && response.LifecycleState == oci_email.SenderLifecycleStateActive {
							return response.Sender, "ASSOCIATED", nil
						}
						return response.Sender, "WAITING", nil
					},
				}
				_, err = wait.WaitForStateContext(context.Background())
				return err
			},
		},
		{
			// Association is already verified. This dependency only orders cleanup.
			Config: strings.Replace(domainConfig, `resource "oci_email_sender" "isolation_a" {`, `resource "oci_email_sender" "isolation_a" {
  depends_on = [oci_email_email_domain.isolation_a]`, 1) + `
data "oci_email_sender" "isolation_a" {
  sender_id = oci_email_sender.isolation_a.id
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttrPair(senderResource, "email_domain_id", domainResource, "id"),
				resource.TestCheckResourceAttrPair("data.oci_email_sender.isolation_a", "email_domain_id", domainResource, "id"),
				func(s *terraform.State) error {
					id, err := acctest.FromInstanceState(s, senderResource, "id")
					if err != nil {
						return err
					}
					if id != senderID {
						return fmt.Errorf("sender was recreated after automatic domain association")
					}
					return nil
				},
			),
		},
		// Continue with same-name domains in both compartments and explicit association updates.
		{Config: configuration("isolation_a"), Check: resource.ComposeAggregateTestCheckFunc(checkSameTenancy, checks("isolation_a", "a_a", "a_b"))},
		{Config: configuration("isolation_b"), Check: checks("isolation_b", "a_b", "a_a")},
		{Config: configuration("isolation_a"), Check: checks("isolation_a", "a_a", "a_b")},
		{ResourceName: "oci_email_sender.isolation_a", ImportState: true, ImportStateVerify: true},
	})
}

func TestEmailSenderResource_withIpPoolId(t *testing.T) {
	httpreplay.SetScenario("TestEmailSenderResource_withIpPoolId")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()

	// Dedicated IPs (same approach as ip pool test)
	ip1 := utils.GetEnvSettingWithBlankDefault("OCI_EMAIL_IP_1")
	ip2 := utils.GetEnvSettingWithBlankDefault("OCI_EMAIL_IP_2")
	if ip1 == "" || ip2 == "" {
		t.Skip("Skipping test: OCI_EMAIL_IP_1 and OCI_EMAIL_IP_2 env vars must be set with valid Dedicated IPs")
	}

	outboundIpVariableStr := fmt.Sprintf(`
	variable "ip1" { default = "%s" }
	variable "ip2" { default = "%s" }
	`, ip1, ip2)

	compartmentId := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	compartmentIdVariableStr := fmt.Sprintf(`variable "compartment_id" { default = "%s" }
	`, compartmentId)

	base := config + compartmentIdVariableStr + outboundIpVariableStr + DefinedTagsDependencies

	baseConfig := config + compartmentIdVariableStr + outboundIpVariableStr + EmailEmailIpPoolResourceDependencies
	ipPoolCreateConfig := baseConfig + `
		resource "oci_email_email_ip_pool" "test_email_ip_pool" {
		  compartment_id                = var.compartment_id
		  name                          = "tf-sender-name"
		  outbound_ips                  = [var.ip1, var.ip2]
		  last_ip_drain_period_in_hours = 0
		  description                   = "description"
		  freeform_tags = {
		    Department = "Finance"
		  }
		}
	`
	ipPoolDrainRep := map[string]interface{}{
		"compartment_id": acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"name":           acctest.Representation{RepType: acctest.Required, Create: `name_sender`},
		"outbound_ips": acctest.Representation{
			RepType: acctest.Required,
			Create:  []string{},
			Update:  []string{},
		},
		"last_ip_drain_period_in_hours": acctest.Representation{
			RepType: acctest.Optional,
			Create:  0,
			Update:  0,
		},
		"description":   acctest.Representation{RepType: acctest.Optional, Create: `description`, Update: `description`},
		"freeform_tags": acctest.Representation{RepType: acctest.Optional, Create: map[string]string{"Department": "Finance"}, Update: map[string]string{"Department": "Finance"}},
	}

	ipPoolDrain := base + acctest.GenerateResourceFromRepresentationMap(
		"oci_email_email_ip_pool",
		"test_email_ip_pool",
		acctest.Optional,
		acctest.Update,
		ipPoolDrainRep,
	)

	senderWithPoolRep := acctest.RepresentationCopyWithNewProperties(
		EmailSenderRepresentation,
		map[string]interface{}{
			"email_ip_pool_id": acctest.Representation{
				RepType: acctest.Optional,
				Create:  `${oci_email_email_ip_pool.test_email_ip_pool.id}`,
			},
		},
	)

	senderWithPool := ipPoolCreateConfig + acctest.GenerateResourceFromRepresentationMap(
		"oci_email_sender",
		"test_sender",
		acctest.Optional,
		acctest.Create,
		senderWithPoolRep,
	)

	resourceName := "oci_email_sender.test_sender"

	acctest.ResourceTest(t, testAccCheckEmailSenderDestroy, []resource.TestStep{
		// 1) Create pool + sender referencing pool
		{
			Config: senderWithPool,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "email_address", "johnsmithtester@example.com"),
				resource.TestCheckResourceAttrSet(resourceName, "email_ip_pool_id"), // if exposed in state
			),
		},

		// 2) Remove sender from config (destroys sender), keep pool
		{
			Config: ipPoolCreateConfig,
		},

		// 3) Drain pool to zero outbound IPs so it becomes INACTIVE (then deletion is allowed)
		{
			Config: ipPoolDrain,
		},
	})
}
func TestEmailEmailSenderDataSource_withLocks(t *testing.T) {
	resource := emailpkg.EmailSendersDataSource()

	d := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{
		"compartment_id": "ocid1.compartment.oc1..mocked",
		"filter": []interface{}{
			map[string]interface{}{
				"name":   "id",
				"values": []interface{}{"mocked-sender-id"},
			},
		},
	})

	mockedTime, _ := time.Parse(time.RFC3339Nano, "2023-09-19T17:29:12.144Z")

	// Build one mocked sender with one lock.
	sender := map[string]interface{}{
		"id":             "mocked-sender-id",
		"email_address":  "johnsmith2025@example.com",
		"compartment_id": "ocid1.compartment.oc1..mocked",
		"state":          "ACTIVE",
		"locks": []interface{}{
			map[string]interface{}{
				"type":         "FULL",
				"time_created": mockedTime.Format(time.RFC3339Nano),
			},
		},
	}

	// Inject into the data source's computed field.
	if err := d.Set("senders", []interface{}{sender}); err != nil {
		t.Fatalf("failed to set senders: %v", err)
	}

	// Assertions
	senders := d.Get("senders").([]interface{})
	if len(senders) != 1 {
		t.Fatalf("expected 1 sender, got %d", len(senders))
	}

	s := senders[0].(map[string]interface{})
	locks := s["locks"].([]interface{})
	if len(locks) != 1 {
		t.Fatalf("expected 1 lock, got %d", len(locks))
	}

	lock := locks[0].(map[string]interface{})
	check := func(key, expected string) {
		if actual, ok := lock[key]; !ok || actual != expected {
			t.Errorf("expected lock[%s] = %q, got %v", key, expected, actual)
		}
	}

	check("type", "FULL")
	check("time_created", "2023-09-19T17:29:12.144Z")

}

func testAccCheckEmailSenderDestroy(s *terraform.State) error {
	noResourceFound := true
	client := acctest.TestAccProvider.Meta().(*tf_client.OracleClients).EmailClient()
	for _, rs := range s.RootModule().Resources {
		if rs.Type == "oci_email_sender" {
			noResourceFound = false
			request := oci_email.GetSenderRequest{}

			tmp := rs.Primary.ID
			request.SenderId = &tmp

			request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(true, "email")

			response, err := client.GetSender(context.Background(), request)

			if err == nil {
				deletedLifecycleStates := map[string]bool{
					string(oci_email.SenderLifecycleStateDeleted): true,
				}
				if _, ok := deletedLifecycleStates[string(response.LifecycleState)]; !ok {
					//resource lifecycle state is not in expected deleted lifecycle states.
					return fmt.Errorf("resource lifecycle state: %s is not in expected deleted lifecycle states", response.LifecycleState)
				}
				//resource lifecycle state is in expected deleted lifecycle states. continue with next one.
				continue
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
	if !acctest.InSweeperExcludeList("EmailSender") {
		resource.AddTestSweepers("EmailSender", &resource.Sweeper{
			Name:         "EmailSender",
			Dependencies: acctest.DependencyGraph["sender"],
			F:            sweepEmailSenderResource,
		})
	}
}

func sweepEmailSenderResource(compartment string) error {
	emailClient := acctest.GetTestClients(&schema.ResourceData{}).EmailClient()
	senderIds, err := getEmailSenderIds(compartment)
	if err != nil {
		return err
	}
	for _, senderId := range senderIds {
		if ok := acctest.SweeperDefaultResourceId[senderId]; !ok {
			deleteSenderRequest := oci_email.DeleteSenderRequest{}

			deleteSenderRequest.SenderId = &senderId

			deleteSenderRequest.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(true, "email")
			_, error := emailClient.DeleteSender(context.Background(), deleteSenderRequest)
			if error != nil {
				fmt.Printf("Error deleting Sender %s %s, It is possible that the resource is already deleted. Please verify manually \n", senderId, error)
				continue
			}
			acctest.WaitTillCondition(acctest.TestAccProvider, &senderId, EmailSenderSweepWaitCondition, time.Duration(3*time.Minute),
				EmailSenderSweepResponseFetchOperation, "email", true)
		}
	}
	return nil
}

func getEmailSenderIds(compartment string) ([]string, error) {
	ids := acctest.GetResourceIdsToSweep(compartment, "SenderId")
	if ids != nil {
		return ids, nil
	}
	var resourceIds []string
	compartmentId := compartment
	emailClient := acctest.GetTestClients(&schema.ResourceData{}).EmailClient()

	listSendersRequest := oci_email.ListSendersRequest{}
	listSendersRequest.CompartmentId = &compartmentId
	listSendersRequest.LifecycleState = oci_email.SenderLifecycleStateActive
	listSendersResponse, err := emailClient.ListSenders(context.Background(), listSendersRequest)

	if err != nil {
		return resourceIds, fmt.Errorf("Error getting Sender list for compartment id : %s , %s \n", compartmentId, err)
	}
	for _, sender := range listSendersResponse.Items {
		id := *sender.Id
		resourceIds = append(resourceIds, id)
		acctest.AddResourceIdToSweeperResourceIdMap(compartmentId, "SenderId", id)
	}
	return resourceIds, nil
}

func EmailSenderSweepWaitCondition(response common.OCIOperationResponse) bool {
	// Only stop if the resource is available beyond 3 mins. As there could be an issue for the sweeper to delete the resource and manual intervention required.
	if senderResponse, ok := response.Response.(oci_email.GetSenderResponse); ok {
		return senderResponse.LifecycleState != oci_email.SenderLifecycleStateDeleted
	}
	return false
}

func EmailSenderSweepResponseFetchOperation(client *tf_client.OracleClients, resourceId *string, retryPolicy *common.RetryPolicy) error {
	_, err := client.EmailClient().GetSender(context.Background(), oci_email.GetSenderRequest{
		SenderId: resourceId,
		RequestMetadata: common.RequestMetadata{
			RetryPolicy: retryPolicy,
		},
	})
	return err
}
