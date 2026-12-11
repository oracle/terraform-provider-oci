// Copyright (c) 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package network_firewall

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_common "github.com/oracle/oci-go-sdk/v65/common"
	oci_network_firewall "github.com/oracle/oci-go-sdk/v65/networkfirewall"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func TestUnitUrlFilteringProfileCompositeId(t *testing.T) {
	for _, tc := range []struct {
		name, policyID, want string
	}{
		{"profile", "policy-id", "networkFirewallPolicies/policy-id/profiles/urlFiltering/profile"},
		{"name with spaces", "ocid1.networkfirewallpolicy.oc1..example", "networkFirewallPolicies/ocid1.networkfirewallpolicy.oc1..example/profiles/urlFiltering/name%20with%20spaces"},
		{"name/with%?#", "policy/with%?#", "networkFirewallPolicies/policy%2Fwith%25%3F%23/profiles/urlFiltering/name%2Fwith%25%3F%23"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id := GetNetworkFirewallPolicyProfileUrlFilteringCompositeId(tc.name, tc.policyID)
			if id != tc.want {
				t.Fatalf("composite ID = %q, want %q", id, tc.want)
			}
			name, policyID, err := parseNetworkFirewallPolicyProfileUrlFilteringCompositeId(id)
			if err != nil || name != tc.name || policyID != tc.policyID {
				t.Fatalf("parse(%q) = (%q, %q, %v), want (%q, %q, nil)", id, name, policyID, err, tc.name, tc.policyID)
			}
		})
	}
}

func TestUnitUrlFilteringProfileRejectsMalformedCompositeId(t *testing.T) {
	for _, id := range []string{
		"", "profile", "/networkFirewallPolicies/policy/profiles/urlFiltering/profile",
		"networkFirewallPolicies/policy/profiles/urlFiltering/profile/extra",
		"otherPolicies/policy/profiles/urlFiltering/profile",
		"networkFirewallPolicies//profiles/urlFiltering/profile",
		"networkFirewallPolicies/policy/other/urlFiltering/profile",
		"networkFirewallPolicies/policy/profiles/decryption/profile",
		"networkFirewallPolicies/policy/profiles/urlFiltering/",
		"networkFirewallPolicies/%zz/profiles/urlFiltering/profile",
		"networkFirewallPolicies/policy/profiles/urlFiltering/%zz",
	} {
		t.Run(id, func(t *testing.T) {
			if _, _, err := parseNetworkFirewallPolicyProfileUrlFilteringCompositeId(id); err == nil {
				t.Fatalf("parse(%q) must reject malformed identity", id)
			}
		})
	}
}

func TestUnitUrlFilteringProfileIdentitySchema(t *testing.T) {
	resource := NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource()
	for _, key := range []string{"name", "network_firewall_policy_id"} {
		field := resource.Schema[key]
		if field == nil || field.Type != schema.TypeString || !field.Required || !field.ForceNew || field.Computed || field.Optional {
			t.Errorf("%s must be a required ForceNew string: %#v", key, field)
		}
	}
	for name, resource := range map[string]*schema.Resource{
		"resource":    resource,
		"data source": NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringDataSource(),
	} {
		field := resource.Schema["parent_resource_id"]
		if field == nil || field.Type != schema.TypeString || !field.Computed || field.Required || field.Optional || field.ForceNew {
			t.Errorf("%s parent_resource_id must be a computed string: %#v", name, field)
		}
	}
}

func TestUnitUrlFilteringProfileCreateUsesConfiguredIdentity(t *testing.T) {
	d := schema.TestResourceDataRaw(t, NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource().Schema, map[string]interface{}{
		"name": "profile", "network_firewall_policy_id": "policy-id",
		"actions":          []interface{}{map[string]interface{}{"name": "adult", "type": "PRE_DEFINED_CATEGORY", "action": "BLOCK"}},
		"log_http_headers": []interface{}{"User-Agent", "Referer", "X-Forwarded-For"},
	})
	requests := 0
	crud := &NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceCrud{
		BaseCrud: tfresource.BaseCrud{D: d},
		Client: urlFilteringProfileTestClient(func(r *http.Request) (*http.Response, error) {
			requests++
			assertUrlFilteringProfileRequest(t, r, http.MethodPost, "/20230501/networkFirewallPolicies/policy-id/profiles/urlFiltering")
			var body map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body["name"] != "profile" {
				t.Errorf("create name = %v, want profile", body["name"])
			}
			assertUrlFilteringProfileHeaders(t, body["logHttpHeaders"], []interface{}{"User-Agent", "Referer", "X-Forwarded-For"})
			return urlFilteringProfileTestResponse(r, http.StatusOK, urlFilteringProfileTestBody), nil
		}),
	}
	wantID := "networkFirewallPolicies/policy-id/profiles/urlFiltering/profile"
	// The response has no standalone profile ID; ID() must not depend on Res.
	if got := crud.ID(); got != wantID {
		t.Fatalf("ID() before create = %q, want %q", got, wantID)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := tfresource.CreateResourceWithContext(ctx, d, crud); err != nil {
		t.Fatal(err)
	}
	if requests != 1 || d.Id() != wantID || crud.ID() != wantID {
		t.Fatalf("create requests=%d state ID=%q ID()=%q, want one request and %q", requests, d.Id(), crud.ID(), wantID)
	}
	assertUrlFilteringProfileIdentity(t, d)
	assertUrlFilteringProfileHeaders(t, d.Get("log_http_headers"), []interface{}{"User-Agent", "Referer", "X-Forwarded-For"})
}

func TestUnitUrlFilteringProfileImportReadUpdateDelete(t *testing.T) {
	resource := NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource()
	d := schema.TestResourceDataRaw(t, resource.Schema, nil)
	d.SetId("networkFirewallPolicies/policy-id/profiles/urlFiltering/profile")
	imported, err := resource.Importer.State(d, nil)
	if err != nil || len(imported) != 1 || imported[0].Id() != d.Id() {
		t.Fatalf("import = %v, %v, want the composite ID preserved", imported, err)
	}
	var methods []string
	crud := &NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceCrud{
		BaseCrud: tfresource.BaseCrud{D: imported[0]},
		Client: urlFilteringProfileTestClient(func(r *http.Request) (*http.Response, error) {
			methods = append(methods, r.Method)
			assertUrlFilteringProfileRequest(t, r, r.Method, "/20230501/networkFirewallPolicies/policy-id/profiles/urlFiltering/profile")
			if r.Method == http.MethodPut {
				var body map[string]interface{}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Fatal(err)
				}
				assertUrlFilteringProfileHeaders(t, body["logHttpHeaders"], []interface{}{"Referer"})
			}
			if r.Method == http.MethodDelete {
				return urlFilteringProfileTestResponse(r, http.StatusNoContent, ""), nil
			}
			return urlFilteringProfileTestResponse(r, http.StatusOK, urlFilteringProfileTestBody), nil
		}),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// Initially only the import ID is present. GET must recover both path values.
	if err := tfresource.ReadResourceWithContext(ctx, crud); err != nil {
		t.Fatal(err)
	}
	assertUrlFilteringProfileIdentity(t, d)
	assertUrlFilteringProfileHeaders(t, d.Get("log_http_headers"), []interface{}{"User-Agent", "Referer", "X-Forwarded-For"})
	if err := d.Set("log_http_headers", []interface{}{"Referer"}); err != nil {
		t.Fatal(err)
	}
	if err := tfresource.UpdateResourceWithContext(ctx, d, crud); err != nil {
		t.Fatal(err)
	}
	assertUrlFilteringProfileIdentity(t, d)
	if err := tfresource.DeleteResourceWithContext(ctx, d, crud); err != nil {
		t.Fatal(err)
	}
	if want := []string{http.MethodGet, http.MethodPut, http.MethodDelete}; !reflect.DeepEqual(methods, want) {
		t.Fatalf("request methods = %v, want %v", methods, want)
	}
	if d.Id() != "" {
		t.Errorf("deleted resource ID = %q, want empty", d.Id())
	}
}

func TestUnitUrlFilteringProfileSetDataRestoresIdentityWithoutResponseName(t *testing.T) {
	d := schema.TestResourceDataRaw(t, NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource().Schema, nil)
	d.SetId("networkFirewallPolicies/policy%2Fid/profiles/urlFiltering/profile%20name")
	crud := &NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceCrud{
		BaseCrud: tfresource.BaseCrud{D: d},
		Res: &oci_network_firewall.UrlFilteringProfile{
			ParentResourceId: oci_common.String("response-parent-id"),
		},
	}
	if err := crud.SetData(); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"name": "profile name", "network_firewall_policy_id": "policy/id", "parent_resource_id": "response-parent-id",
	} {
		if got := d.Get(key); got != want {
			t.Errorf("%s = %v, want %q", key, got, want)
		}
	}
}

func TestUnitUrlFilteringProfileListReturnsOnlySummaryFields(t *testing.T) {
	resource := NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringsDataSource()
	itemSchema := resource.Schema["url_filtering_profile_summary_collection"].Elem.(*schema.Resource).Schema["items"].Elem.(*schema.Resource).Schema
	for name, field := range itemSchema {
		if !field.Computed || field.Required || field.Optional || field.ForceNew {
			t.Errorf("summary field %s must be computed only: %#v", name, field)
		}
	}
	d := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{"network_firewall_policy_id": "policy-id"})
	requests := 0
	crud := &NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringsDataSourceCrud{
		D: d,
		Client: urlFilteringProfileTestClient(func(r *http.Request) (*http.Response, error) {
			requests++
			assertUrlFilteringProfileRequest(t, r, http.MethodGet, "/20230501/networkFirewallPolicies/policy-id/profiles/urlFiltering")
			return urlFilteringProfileTestResponse(r, http.StatusOK, `{"items":[{"name":"first","description":"first summary","parentResourceId":"policy-id"},{"name":"second","description":"second summary","parentResourceId":"policy-id"}]}`), nil
		}),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := tfresource.ReadResourceWithContext(ctx, crud); err != nil {
		t.Fatal(err)
	}
	// Summary responses must not turn absent detail fields into empty actions,
	// empty headers, false booleans, or an empty network_firewall_policy_id.
	want := []interface{}{map[string]interface{}{
		"items": []interface{}{
			map[string]interface{}{"name": "first", "description": "first summary", "parent_resource_id": "policy-id"},
			map[string]interface{}{"name": "second", "description": "second summary", "parent_resource_id": "policy-id"},
		},
	}}
	if got := d.Get("url_filtering_profile_summary_collection"); !reflect.DeepEqual(got, want) {
		t.Errorf("summary state = %#v, want only API summary attributes %#v", got, want)
	}
	if requests != 1 || d.Id() == "" || d.Get("network_firewall_policy_id") != "policy-id" {
		t.Errorf("list requests=%d ID=%q policy=%v, want one read with retained identity", requests, d.Id(), d.Get("network_firewall_policy_id"))
	}
}

const urlFilteringProfileTestBody = `{"name":"profile","parentResourceId":"response-parent-id","actions":[{"name":"adult","type":"PRE_DEFINED_CATEGORY","action":"BLOCK"}],"logHttpHeaders":["User-Agent","Referer","X-Forwarded-For"]}`

func assertUrlFilteringProfileIdentity(t *testing.T, d *schema.ResourceData) {
	t.Helper()
	// A different response parent makes accidental overwriting of request identity visible.
	for key, want := range map[string]string{
		"name": "profile", "network_firewall_policy_id": "policy-id", "parent_resource_id": "response-parent-id",
	} {
		if got := d.Get(key); got != want {
			t.Errorf("%s = %v, want %q", key, got, want)
		}
	}
}

func assertUrlFilteringProfileHeaders(t *testing.T, got interface{}, want []interface{}) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("HTTP headers = %#v, want %#v", got, want)
	}
}

func assertUrlFilteringProfileRequest(t *testing.T, r *http.Request, method, path string) {
	t.Helper()
	if r.Method != method || r.URL.Host != "network-firewall.example.invalid" || r.URL.EscapedPath() != path {
		t.Fatalf("unexpected request: %s %s, want %s %s", r.Method, r.URL, method, path)
	}
}

// The signer and dispatcher keep all SDK requests in memory: no credentials or sockets.
type urlFilteringProfileTestTransport func(*http.Request) (*http.Response, error)

func (f urlFilteringProfileTestTransport) Do(r *http.Request) (*http.Response, error) { return f(r) }

type urlFilteringProfileTestSigner struct{}

func (urlFilteringProfileTestSigner) Sign(*http.Request) error { return nil }

func urlFilteringProfileTestClient(dispatch urlFilteringProfileTestTransport) *oci_network_firewall.NetworkFirewallClient {
	base := oci_common.DefaultBaseClientWithSigner(urlFilteringProfileTestSigner{})
	base.Host = "https://network-firewall.example.invalid"
	base.BasePath = "20230501"
	base.HTTPClient = dispatch
	return &oci_network_firewall.NetworkFirewallClient{BaseClient: base}
}

func urlFilteringProfileTestResponse(r *http.Request, status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    r,
	}
}

func TestUnitUrlFilteringProfileNameHasNoSchemaValidator(t *testing.T) {
	for label, r := range map[string]*schema.Resource{
		"resource":    NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource(),
		"data_source": NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringDataSource(),
	} {
		t.Run(label, func(t *testing.T) {
			if r.Schema["name"].ValidateFunc != nil {
				t.Fatal("name validation must be enforced by runtime guards, not schema ValidateFunc")
			}
		})
	}
}

// Runtime checks reject configured dot-only names, imports, and existing state
// without schema validation. No request may be sent or ID cleared.
func TestUnitUrlFilteringProfileDotNameRuntimeRejectsWithoutStateLoss(t *testing.T) {
	for _, mode := range []struct{ name, value string }{{"default", ""}, {"sdk_encoding_enabled", "true"}} {
		for _, name := range []string{".", ".."} {
			for _, operation := range []string{"create", "refresh", "update", "delete", "data_source", "import"} {
				t.Run(mode.name+"/"+name+"/"+operation, func(t *testing.T) {
					t.Setenv(oci_common.EncodePathParamsEnvVar, mode.value)
					r := NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource()
					config := urlFilteringProfileRegressionConfig()
					config["name"] = name
					if operation == "data_source" {
						r = NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringDataSource()
						delete(config, "actions")
					}
					d := schema.TestResourceDataRaw(t, r.Schema, config)
					if operation != "create" {
						d.SetId(GetNetworkFirewallPolicyProfileUrlFilteringCompositeId(name, "policy-id"))
					}
					originalID := d.Id()
					calls := 0
					c := urlFilteringProfileTestClient(func(req *http.Request) (*http.Response, error) {
						calls++
						return nil, errors.New("unexpected dot-name API request")
					})
					meta := urlFilteringProfileRegressionMeta(c)
					ctx := urlFilteringProfileRegressionContext(t)
					var message string
					switch operation {
					case "import":
						_, err := r.Importer.State(d, meta)
						if err != nil {
							message = err.Error()
						}
					case "create":
						diags := r.CreateContext(ctx, d, meta)
						if diags.HasError() {
							message = diags[0].Summary + diags[0].Detail
						}
					case "refresh", "data_source":
						diags := r.ReadContext(ctx, d, meta)
						if diags.HasError() {
							message = diags[0].Summary + diags[0].Detail
						}
					case "update":
						diags := r.UpdateContext(ctx, d, meta)
						if diags.HasError() {
							message = diags[0].Summary + diags[0].Detail
						}
					case "delete":
						diags := r.DeleteContext(ctx, d, meta)
						if diags.HasError() {
							message = diags[0].Summary + diags[0].Detail
						}
					}
					if !strings.Contains(message, "API gateway rejects dot-only path segments") {
						t.Fatalf("missing unsupported-name error: %q", message)
					}
					if calls != 0 || d.Id() != originalID {
						t.Fatalf("calls=%d ID=%q, want zero requests and preserved ID %q", calls, d.Id(), originalID)
					}
				})
			}
		}
	}
}

func TestUnitUrlFilteringProfileDecodedDotImportAndStateRejected(t *testing.T) {
	for _, mode := range []struct{ name, value string }{{"default", ""}, {"sdk_encoding_enabled", "true"}} {
		for _, segment := range []string{"%2E", "%2e", "%2E%2E", "%2e%2e", ".%2e", "%2E."} {
			for _, operation := range []string{"import", "refresh", "update", "delete"} {
				t.Run(mode.name+"/"+segment+"/"+operation, func(t *testing.T) {
					t.Setenv(oci_common.EncodePathParamsEnvVar, mode.value)
					r := NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource()
					// Deliberately different state name: encoded ID validation
					// must not be bypassed by a harmless configured name.
					d := schema.TestResourceDataRaw(t, r.Schema, urlFilteringProfileRegressionConfig())
					id := "networkFirewallPolicies/policy-id/profiles/urlFiltering/" + segment
					d.SetId(id)
					calls := 0
					c := urlFilteringProfileTestClient(func(req *http.Request) (*http.Response, error) {
						calls++
						return nil, errors.New("unexpected decoded dot-name API request")
					})
					meta := urlFilteringProfileRegressionMeta(c)
					var message string
					switch operation {
					case "import":
						_, err := r.Importer.State(d, meta)
						if err != nil {
							message = err.Error()
						}
					case "refresh":
						diags := r.ReadContext(context.Background(), d, meta)
						if diags.HasError() {
							message = diags[0].Summary + diags[0].Detail
						}
					case "update":
						diags := r.UpdateContext(context.Background(), d, meta)
						if diags.HasError() {
							message = diags[0].Summary + diags[0].Detail
						}
					case "delete":
						diags := r.DeleteContext(context.Background(), d, meta)
						if diags.HasError() {
							message = diags[0].Summary + diags[0].Detail
						}
					}
					if !strings.Contains(message, "API gateway rejects dot-only path segments") {
						t.Fatalf("missing unsupported-name error: %q", message)
					}
					if calls != 0 || d.Id() != id {
						t.Fatalf("calls=%d ID=%q, want zero requests and preserved ID %q", calls, d.Id(), id)
					}
				})
			}
		}
	}
}
