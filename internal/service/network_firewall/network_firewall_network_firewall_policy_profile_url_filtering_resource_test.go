// Copyright (c) 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package network_firewall

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	oci_common "github.com/oracle/oci-go-sdk/v65/common"
	oci_network_firewall "github.com/oracle/oci-go-sdk/v65/networkfirewall"
	"github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

const urlFilteringProfileRegressionID = "networkFirewallPolicies/policy-id/profiles/urlFiltering/profile"

func urlFilteringProfileRegressionConfig() map[string]interface{} {
	return map[string]interface{}{
		"name": "profile", "network_firewall_policy_id": "policy-id",
		"actions": []interface{}{map[string]interface{}{"name": "adult", "type": "PRE_DEFINED_CATEGORY", "action": "BLOCK"}},
	}
}

func urlFilteringProfileRegressionContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func urlFilteringProfileRegressionMeta(c *oci_network_firewall.NetworkFirewallClient) *client.OracleClients {
	return &client.OracleClients{SdkClientMap: map[string]interface{}{"oci_network_firewall.NetworkFirewallClient": c}}
}

func urlFilteringProfileRegressionJSON(t *testing.T, value interface{}) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func urlFilteringProfileRegressionBody(t *testing.T, name string, containerOnly bool) string {
	t.Helper()
	return urlFilteringProfileRegressionJSON(t, map[string]interface{}{
		"name": name, "parentResourceId": "policy-id",
		"actions":                urlFilteringProfileRegressionConfig()["actions"],
		"isLogContainerPageOnly": containerOnly, "safeSearchEnabled": false,
	})
}

func urlFilteringProfileRegressionDecode(t *testing.T, req *http.Request) map[string]interface{} {
	t.Helper()
	var body map[string]interface{}
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	return body
}

func assertUrlFilteringProfileNoDiff(t *testing.T, r *schema.Resource, d *schema.ResourceData, config map[string]interface{}) {
	t.Helper()
	diff, err := r.Diff(urlFilteringProfileRegressionContext(t), d.State(), terraform.NewResourceConfigRaw(config), nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff != nil && !diff.Empty() {
		t.Fatalf("unchanged configuration must not plan another update: %#v", diff.Attributes)
	}
}

func TestUnitUrlFilteringProfileRejectHttpHeaderClear(t *testing.T) {
	for _, form := range []string{"empty", "null", "omitted"} {
		t.Run(form, func(t *testing.T) {
			r := NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource()
			before := urlFilteringProfileRegressionConfig()
			before["log_http_headers"] = []interface{}{"Referer"}
			before["description"] = "previous description"
			old := schema.TestResourceDataRaw(t, r.Schema, before)
			old.SetId(urlFilteringProfileRegressionID)
			after := urlFilteringProfileRegressionConfig()
			after["description"] = "proposed description"
			if form == "empty" {
				after["log_http_headers"] = []interface{}{}
			}
			if form == "null" {
				after["log_http_headers"] = nil
			}
			diff, err := r.Diff(urlFilteringProfileRegressionContext(t), old.State(), terraform.NewResourceConfigRaw(after), nil)
			if err != nil {
				t.Fatal(err)
			}
			d, err := schema.InternalMap(r.Schema).Data(old.State(), diff)
			if err != nil {
				t.Fatal(err)
			}
			calls := 0
			c := urlFilteringProfileTestClient(func(req *http.Request) (*http.Response, error) {
				calls++
				return urlFilteringProfileTestResponse(req, http.StatusOK, urlFilteringProfileRegressionBody(t, "profile", true)), nil
			})
			diags := r.UpdateContext(urlFilteringProfileRegressionContext(t), d, urlFilteringProfileRegressionMeta(c))
			if !diags.HasError() || !strings.Contains(diags[0].Summary, "Clearing log_http_headers on an existing URL filtering profile is not supported by the API.") {
				t.Fatalf("expected clear rejection, got %v", diags)
			}
			if calls != 0 {
				t.Fatalf("rejected clear made %d SDK requests", calls)
			}
			if !reflect.DeepEqual(d.State(), old.State()) {
				t.Fatalf("rejected clear changed persisted state: before=%#v after=%#v", old.State(), d.State())
			}
		})
	}
}

func TestUnitUrlFilteringProfileSupportedHeaderUpdates(t *testing.T) {
	for _, tc := range []struct {
		name      string
		old, next []interface{}
	}{
		{"remain_empty", nil, nil},
		{"enable", nil, []interface{}{"Referer"}},
		{"replace", []interface{}{"Referer"}, []interface{}{"User-Agent"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource()
			before := urlFilteringProfileRegressionConfig()
			before["log_http_headers"] = tc.old
			old := schema.TestResourceDataRaw(t, r.Schema, before)
			old.SetId(urlFilteringProfileRegressionID)
			after := urlFilteringProfileRegressionConfig()
			after["log_http_headers"] = tc.next
			after["description"] = "update"
			diff, err := r.Diff(urlFilteringProfileRegressionContext(t), old.State(), terraform.NewResourceConfigRaw(after), nil)
			if err != nil {
				t.Fatal(err)
			}
			d, err := schema.InternalMap(r.Schema).Data(old.State(), diff)
			if err != nil {
				t.Fatal(err)
			}
			calls := 0
			c := urlFilteringProfileTestClient(func(req *http.Request) (*http.Response, error) {
				calls++
				body := urlFilteringProfileRegressionDecode(t, req)
				if (len(tc.next) == 0 && body["logHttpHeaders"] != nil) || (len(tc.next) != 0 && !reflect.DeepEqual(body["logHttpHeaders"], tc.next)) {
					t.Errorf("headers=%#v, want %#v", body["logHttpHeaders"], tc.next)
				}
				body["name"] = "profile"
				body["parentResourceId"] = "policy-id"
				return urlFilteringProfileTestResponse(req, http.StatusOK, urlFilteringProfileRegressionJSON(t, body)), nil
			})
			if diags := r.UpdateContext(urlFilteringProfileRegressionContext(t), d, urlFilteringProfileRegressionMeta(c)); diags.HasError() {
				t.Fatal(diags)
			}
			if calls != 1 {
				t.Fatalf("SDK calls=%d, want 1", calls)
			}
			assertUrlFilteringProfileNoDiff(t, r, d, after)
		})
	}
}

func TestUnitUrlFilteringProfileContainerPageDefault(t *testing.T) {
	for _, tc := range []struct {
		name       string
		configured bool
		value      bool
	}{
		{"omitted", false, true},
		{"explicit_false", true, false},
		{"explicit_true", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource()
			config := urlFilteringProfileRegressionConfig()
			if tc.configured {
				config["is_log_container_page_only"] = tc.value
			}
			d := schema.TestResourceDataRaw(t, r.Schema, config)
			calls := 0
			c := urlFilteringProfileTestClient(func(req *http.Request) (*http.Response, error) {
				calls++
				body := urlFilteringProfileRegressionDecode(t, req)
				if got := body["isLogContainerPageOnly"]; got != tc.value {
					t.Errorf("create isLogContainerPageOnly = %#v, want %t", got, tc.value)
				}
				return urlFilteringProfileTestResponse(req, http.StatusOK, urlFilteringProfileRegressionBody(t, "profile", tc.value)), nil
			})
			if diags := r.CreateContext(urlFilteringProfileRegressionContext(t), d, urlFilteringProfileRegressionMeta(c)); diags.HasError() {
				t.Fatal(diags)
			}
			if calls != 1 || d.Get("is_log_container_page_only") != tc.value {
				t.Fatalf("create calls=%d, container-page-only=%v, want one request and %t", calls, d.Get("is_log_container_page_only"), tc.value)
			}
			assertUrlFilteringProfileNoDiff(t, r, d, config)
		})
	}
}

func TestUnitUrlFilteringProfileContainerPageRemovalRestoresDefault(t *testing.T) {
	for _, previous := range []bool{false, true} {
		name := "previous_false"
		if previous {
			name = "previous_true"
		}
		t.Run(name, func(t *testing.T) {
			r := NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource()
			before := urlFilteringProfileRegressionConfig()
			before["is_log_container_page_only"] = previous
			old := schema.TestResourceDataRaw(t, r.Schema, before)
			old.SetId(urlFilteringProfileRegressionID)
			after := urlFilteringProfileRegressionConfig()
			diff, err := r.Diff(urlFilteringProfileRegressionContext(t), old.State(), terraform.NewResourceConfigRaw(after), nil)
			if err != nil {
				t.Fatal(err)
			}
			if previous {
				if diff != nil && !diff.Empty() {
					t.Fatalf("removing explicit true must retain the true default without an update: %#v", diff.Attributes)
				}
				return
			}
			if diff == nil || diff.Empty() {
				t.Fatal("removing explicit false must plan restoration of the true default")
			}
			d, err := schema.InternalMap(r.Schema).Data(old.State(), diff)
			if err != nil {
				t.Fatal(err)
			}
			calls := 0
			c := urlFilteringProfileTestClient(func(req *http.Request) (*http.Response, error) {
				calls++
				body := urlFilteringProfileRegressionDecode(t, req)
				if body["isLogContainerPageOnly"] != true {
					t.Errorf("removal request must restore true, got %#v", body["isLogContainerPageOnly"])
				}
				if !reflect.DeepEqual(body["actions"], before["actions"]) {
					t.Errorf("removal changed required actions: %#v", body["actions"])
				}
				return urlFilteringProfileTestResponse(req, http.StatusOK, urlFilteringProfileRegressionBody(t, "profile", true)), nil
			})
			if diags := r.UpdateContext(urlFilteringProfileRegressionContext(t), d, urlFilteringProfileRegressionMeta(c)); diags.HasError() {
				t.Fatal(diags)
			}
			if calls != 1 {
				t.Fatalf("update calls=%d, want one", calls)
			}
			assertUrlFilteringProfileNoDiff(t, r, d, after)
		})
	}
}

func TestUnitUrlFilteringProfileRefreshDetectsClearedDescription(t *testing.T) {
	r := NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource()
	config := urlFilteringProfileRegressionConfig()
	config["description"] = "configured description"
	d := schema.TestResourceDataRaw(t, r.Schema, config)
	d.SetId(urlFilteringProfileRegressionID)
	c := urlFilteringProfileTestClient(func(req *http.Request) (*http.Response, error) {
		// Current CP clears an omitted description to null, while returning both bool defaults.
		body := strings.TrimSuffix(urlFilteringProfileRegressionBody(t, "profile", true), "}") + `,"description":null}`
		return urlFilteringProfileTestResponse(req, http.StatusOK, body), nil
	})
	if diags := r.ReadContext(urlFilteringProfileRegressionContext(t), d, urlFilteringProfileRegressionMeta(c)); diags.HasError() {
		t.Fatal(diags)
	}
	if got := d.Get("description"); got != "" {
		t.Fatalf("refresh retained description %#v after API returned null", got)
	}
	diff, err := r.Diff(urlFilteringProfileRegressionContext(t), d.State(), terraform.NewResourceConfigRaw(config), nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil || diff.Attributes["description"] == nil || diff.Attributes["description"].New != config["description"] {
		t.Fatalf("plan must restore the configured description after external clearing: %#v", diff)
	}
}

func TestUnitUrlFilteringProfileDataSourceMissingLookup(t *testing.T) {
	t.Setenv("TF_PRESERVE_STATE_ON_404", "false")
	for _, tc := range []struct {
		name   string
		list   bool
		status int
		body   string
	}{
		{"singular_missing_profile", false, http.StatusNotFound, `{"code":"NotAuthorizedOrNotFound","message":"Requested profile does not exist"}`},
		{"singular_missing_policy", false, http.StatusNotFound, `{"code":"NotAuthorizedOrNotFound","message":"Requested policy does not exist"}`},
		{"list_missing_policy", true, http.StatusNotFound, `{"code":"NotAuthorizedOrNotFound","message":"Requested policy does not exist"}`},
		{"list_existing_policy_no_matches", true, http.StatusOK, `{"items":[]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringDataSource()
			config := map[string]interface{}{"name": "missing-profile", "network_firewall_policy_id": "policy-id"}
			if tc.list {
				r = NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringsDataSource()
				delete(config, "name")
				config["display_name"] = "no-match"
			}
			d := schema.TestResourceDataRaw(t, r.Schema, config)
			calls := 0
			c := urlFilteringProfileTestClient(func(req *http.Request) (*http.Response, error) {
				calls++
				return urlFilteringProfileTestResponse(req, tc.status, tc.body), nil
			})
			diags := r.ReadContext(urlFilteringProfileRegressionContext(t), d, urlFilteringProfileRegressionMeta(c))
			if tc.status == http.StatusNotFound {
				if !diags.HasError() {
					t.Fatalf("missing lookup must report API 404, got diagnostics=%v id=%q", diags, d.Id())
				}
			} else {
				if diags.HasError() {
					t.Fatal(diags)
				}
				items := d.Get("url_filtering_profile_summary_collection").([]interface{})[0].(map[string]interface{})["items"].([]interface{})
				if len(items) != 0 || d.Id() == "" {
					t.Fatalf("valid empty lookup must return an empty collection with a data-source ID: items=%v id=%q", items, d.Id())
				}
			}
			if calls != 1 {
				t.Fatalf("lookup calls=%d, want one", calls)
			}
		})
	}
}

// Exercise actual SDK request construction, not just composite-ID round trips.
// Both environment settings must preserve each logical name exactly once.
func TestUnitUrlFilteringProfileSDKWireIdentity(t *testing.T) {
	for _, mode := range []struct{ name, value string }{{"default", ""}, {"sdk_encoding_enabled", "true"}} {
		for _, tc := range []struct{ label, name string }{
			{"plain", "profile"}, {"spaces", "aurl space"}, {"percent", "aurl space %"},
			{"percent_space_sequence", "aurl%20literal"}, {"percent_slash_sequence", "aurl%2Fliteral"},
			{"slash", "aurl/part"}, {"plus", "aurl+part"}, {"unicode", "aurl_東京"},
			{"embedded_parent_segment", "a/../b"},
			{"embedded_current_segment", "a/./b"}, {"leading_parent_segment", "../ab"},
			{"trailing_parent_segment", "ab/.."}, {"literal_percent_dotdot", "%2e%2e"}, {"literal_percent_dot", "%2e"},
			{"query_fragment", "aurl?#"}, {"ampersand_equals", "aurl&x=y"},
			{"backslash", "aurl\\part"}, {"semicolon_colon", "aurl;part:tail"},
			{"braces", "aurl{part}"}, {"brackets", "aurl[part]"},
			{"nul", "aurl\x00part"}, {"newline", "aurl\npart"},
			{"crlf", "aurl\r\npart"}, {"tab", "aurl\tpart"},
			{"del", "aurl\x7fpart"}, {"encoded_traversal", "aurl%2F..%2Ftail"},
			{"percent_literal", "aurl%00part"}, {"emoji", "aurl_🦊"}, {"empty_looking", "  "},
		} {
			for _, operation := range []string{"create", "refresh", "import", "update", "delete", "data_source"} {
				t.Run(mode.name+"/"+tc.label+"/"+operation, func(t *testing.T) {
					t.Setenv(oci_common.EncodePathParamsEnvVar, mode.value)
					config := urlFilteringProfileRegressionConfig()
					config["name"] = tc.name
					r := NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource()
					d := schema.TestResourceDataRaw(t, r.Schema, config)
					id := GetNetworkFirewallPolicyProfileUrlFilteringCompositeId(tc.name, "policy-id")
					if operation != "create" {
						d.SetId(id)
					}
					if operation == "import" {
						d = schema.TestResourceDataRaw(t, r.Schema, nil)
						d.SetId(id)
						imported, err := r.Importer.State(d, nil)
						if err != nil || len(imported) != 1 {
							t.Fatalf("import: %v %#v", err, imported)
						}
						d = imported[0]
					}
					if operation == "data_source" {
						r = NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringDataSource()
						d = schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{"name": tc.name, "network_firewall_policy_id": "policy-id"})
					}
					calls := 0
					c := urlFilteringProfileTestClient(func(req *http.Request) (*http.Response, error) {
						calls++
						wantPath := "/20230501/networkFirewallPolicies/policy-id/profiles/urlFiltering"
						if operation == "create" {
							if name := urlFilteringProfileRegressionDecode(t, req)["name"]; name != tc.name {
								t.Errorf("create JSON name=%#v, want raw name %q", name, tc.name)
							}
						} else {
							wantPath += "/" + url.PathEscape(tc.name)
						}
						if got := req.URL.EscapedPath(); got != wantPath {
							t.Errorf("wire path=%q, want %q", got, wantPath)
						}
						if operation == "delete" {
							return urlFilteringProfileTestResponse(req, http.StatusNoContent, ""), nil
						}
						return urlFilteringProfileTestResponse(req, http.StatusOK, urlFilteringProfileRegressionBody(t, tc.name, true)), nil
					})
					meta := urlFilteringProfileRegressionMeta(c)
					ctx := urlFilteringProfileRegressionContext(t)
					switch operation {
					case "create":
						if diags := r.CreateContext(ctx, d, meta); diags.HasError() {
							t.Fatal(diags)
						}
					case "refresh", "import", "data_source":
						if diags := r.ReadContext(ctx, d, meta); diags.HasError() {
							t.Fatal(diags)
						}
					case "update":
						if diags := r.UpdateContext(ctx, d, meta); diags.HasError() {
							t.Fatal(diags)
						}
					case "delete":
						if diags := r.DeleteContext(ctx, d, meta); diags.HasError() {
							t.Fatal(diags)
						}
					}
					if calls != 1 {
						t.Fatalf("dispatch count=%d, want one", calls)
					}
					if operation != "data_source" && operation != "delete" {
						if d.Id() != id || d.Get("name") != tc.name {
							t.Errorf("wire escaping changed state identity: id=%q name=%#v", d.Id(), d.Get("name"))
						}
					}
				})
			}
		}
	}
}

// A missing managed object still means removal from state; the data-source fix
// must not change that established resource behavior.
func TestUnitUrlFilteringProfileMissingManagedResource(t *testing.T) {
	t.Setenv("TF_PRESERVE_STATE_ON_404", "false")
	d := schema.TestResourceDataRaw(t, NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource().Schema, urlFilteringProfileRegressionConfig())
	d.SetId(urlFilteringProfileRegressionID)
	crud := &NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceCrud{
		BaseCrud: tfresource.BaseCrud{D: d}, DisableNotFoundRetries: true,
		Client: urlFilteringProfileTestClient(func(req *http.Request) (*http.Response, error) {
			return urlFilteringProfileTestResponse(req, http.StatusNotFound, `{"code":"NotAuthorizedOrNotFound","message":"Requested profile does not exist"}`), nil
		}),
	}
	if err := tfresource.ReadResourceWithContext(urlFilteringProfileRegressionContext(t), crud); err != nil {
		t.Fatal(err)
	}
	if d.Id() != "" {
		t.Fatalf("missing managed resource ID=%q, want empty", d.Id())
	}
}

func TestUnitUrlFilteringProfilesPaginationAndFiltering(t *testing.T) {
	for _, tc := range []struct {
		name   string
		filter interface{}
		want   []string
	}{
		{"all", nil, []string{"alpha", "beta", "gamma"}},
		{"exact", []interface{}{map[string]interface{}{"name": "name", "values": []interface{}{"beta"}}}, []string{"beta"}},
		{"regex", []interface{}{map[string]interface{}{"name": "name", "values": []interface{}{"^(alpha|gamma)$"}, "regex": true}}, []string{"alpha", "gamma"}},
		{"no_match", []interface{}{map[string]interface{}{"name": "name", "values": []interface{}{"none"}}}, []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringsDataSource()
			config := map[string]interface{}{"network_firewall_policy_id": "policy-id"}
			if tc.filter != nil {
				config["filter"] = tc.filter
			}
			d := schema.TestResourceDataRaw(t, r.Schema, config)
			var pages []string
			c := urlFilteringProfileTestClient(func(req *http.Request) (*http.Response, error) {
				assertUrlFilteringProfileRequest(t, req, http.MethodGet, "/20230501/networkFirewallPolicies/policy-id/profiles/urlFiltering")
				page := req.URL.Query().Get("page")
				pages = append(pages, page)
				var body, next string
				switch page {
				case "":
					body, next = `{"items":[{"name":"alpha","parentResourceId":"policy-id"}]}`, "empty-page"
				case "empty-page":
					body, next = `{"items":[]}`, "last-page"
				case "last-page":
					body = `{"items":[{"name":"beta","parentResourceId":"policy-id"},{"name":"gamma","parentResourceId":"policy-id"}]}`
				default:
					t.Fatalf("unexpected page %q", page)
				}
				response := urlFilteringProfileTestResponse(req, http.StatusOK, body)
				if next != "" {
					response.Header.Set("opc-next-page", next)
				}
				return response, nil
			})
			if diags := r.ReadContext(urlFilteringProfileRegressionContext(t), d, urlFilteringProfileRegressionMeta(c)); diags.HasError() {
				t.Fatal(diags)
			}
			if want := []string{"", "empty-page", "last-page"}; !reflect.DeepEqual(pages, want) {
				t.Errorf("page sequence=%v, want %v", pages, want)
			}
			got := []string{}
			for _, item := range d.Get("url_filtering_profile_summary_collection").([]interface{})[0].(map[string]interface{})["items"].([]interface{}) {
				got = append(got, item.(map[string]interface{})["name"].(string))
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("filtered items=%v, want %v", got, tc.want)
			}
		})
	}
}

func TestUnitUrlFilteringProfilesPaginationFailureDoesNotPublishPartialResult(t *testing.T) {
	r := NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringsDataSource()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{"network_firewall_policy_id": "policy-id"})
	calls := 0
	c := urlFilteringProfileTestClient(func(req *http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			response := urlFilteringProfileTestResponse(req, http.StatusOK, `{"items":[{"name":"partial","parentResourceId":"policy-id"}]}`)
			response.Header.Set("opc-next-page", "next")
			return response, nil
		}
		return urlFilteringProfileTestResponse(req, http.StatusForbidden, `{"code":"NotAuthorized","message":"second-page-denied"}`), nil
	})
	diags := r.ReadContext(urlFilteringProfileRegressionContext(t), d, urlFilteringProfileRegressionMeta(c))
	if !diags.HasError() {
		t.Fatal("a failed second page must fail the data-source read")
	}
	if calls != 2 || d.Id() != "" || len(d.Get("url_filtering_profile_summary_collection").([]interface{})) != 0 {
		t.Fatalf("failed pagination published partial results: calls=%d id=%q collection=%#v", calls, d.Id(), d.Get("url_filtering_profile_summary_collection"))
	}
}

func TestUnitUrlFilteringProfileSupportedActionContract(t *testing.T) {
	values := oci_network_firewall.GetUrlFilteringActionTypeEnumStringValues()
	sort.Strings(values)
	if !reflect.DeepEqual(values, []string{"ALERT", "ALLOW", "BLOCK"}) {
		t.Fatalf("unexpected URL filtering action contract: %v", values)
	}
	for _, action := range []string{"WARN", "warn", "Warn"} {
		if _, ok := oci_network_firewall.GetMappingUrlFilteringActionTypeEnum(action); ok {
			t.Errorf("removed action %q is still exposed by the generated SDK", action)
		}
	}
}
