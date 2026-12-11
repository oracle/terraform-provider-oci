// Copyright (c) 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package network_firewall

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	oci_network_firewall "github.com/oracle/oci-go-sdk/v65/networkfirewall"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

var urlFilteringProfileFailureOperations = []string{
	"create", "read", "update", "delete", "singular", "list", "singular_cached", "list_cached",
}

type urlFilteringProfileFailureOperation struct {
	d            *schema.ResourceData
	before       *terraform.InstanceState
	beforeValues map[string]interface{}
	run          func(context.Context, *oci_network_firewall.NetworkFirewallClient) diag.Diagnostics
}

func newUrlFilteringProfileFailureOperation(t *testing.T, operation string) urlFilteringProfileFailureOperation {
	t.Helper()
	r := NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource()
	config := urlFilteringProfileRegressionConfig()
	config["description"] = "previous description"
	if strings.HasPrefix(operation, "singular") {
		r = NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringDataSource()
		config = map[string]interface{}{"name": "profile", "network_firewall_policy_id": "policy-id"}
	} else if strings.HasPrefix(operation, "list") {
		r = NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringsDataSource()
		config = map[string]interface{}{"network_firewall_policy_id": "policy-id"}
	}
	d := schema.TestResourceDataRaw(t, r.Schema, config)
	if operation == "read" || operation == "update" || operation == "delete" {
		d.SetId(urlFilteringProfileRegressionID)
	}
	if strings.HasSuffix(operation, "_cached") {
		d.SetId("previous-data-source-id")
		if strings.HasPrefix(operation, "list") {
			if err := d.Set("url_filtering_profile_summary_collection", []interface{}{map[string]interface{}{
				"items": []interface{}{map[string]interface{}{"name": "previous", "parent_resource_id": "policy-id"}},
			}}); err != nil {
				t.Fatal(err)
			}
		} else {
			if err := d.Set("description", "previous description"); err != nil {
				t.Fatal(err)
			}
			if err := d.Set("actions", urlFilteringProfileRegressionConfig()["actions"]); err != nil {
				t.Fatal(err)
			}
		}
	}
	before := d.State()
	if operation == "update" {
		// Model an actual planned update: a failed PUT must keep the prior state,
		// rather than recording the proposed configuration as already applied.
		config["description"] = "proposed description"
		diff, err := r.Diff(urlFilteringProfileRegressionContext(t), before, terraform.NewResourceConfigRaw(config), nil)
		if err != nil {
			t.Fatal(err)
		}
		d, err = schema.InternalMap(r.Schema).Data(before, diff)
		if err != nil {
			t.Fatal(err)
		}
	}
	values := make(map[string]interface{}, len(r.Schema))
	for key := range r.Schema {
		values[key] = d.Get(key)
	}
	return urlFilteringProfileFailureOperation{
		d: d, before: before, beforeValues: values,
		run: func(ctx context.Context, c *oci_network_firewall.NetworkFirewallClient) diag.Diagnostics {
			meta := urlFilteringProfileRegressionMeta(c)
			switch operation {
			case "create":
				return r.CreateContext(ctx, d, meta)
			case "update":
				return r.UpdateContext(ctx, d, meta)
			case "delete":
				return r.DeleteContext(ctx, d, meta)
			default:
				return r.ReadContext(ctx, d, meta)
			}
		},
	}
}

func (operation urlFilteringProfileFailureOperation) assertUnchanged(t *testing.T) {
	t.Helper()
	after := operation.d.State()
	if operation.before == nil {
		if after != nil || operation.d.Id() != "" {
			t.Fatalf("failed operation published an ID/state: id=%q state=%#v", operation.d.Id(), after)
		}
	} else if after == nil || operation.before.ID != after.ID || !reflect.DeepEqual(operation.before.Attributes, after.Attributes) {
		t.Fatalf("failed operation changed persisted state: before=%#v after=%#v", operation.before, after)
	}
	for key, value := range operation.beforeValues {
		got := operation.d.Get(key)
		if beforeSet, ok := value.(*schema.Set); ok {
			if afterSet, ok := got.(*schema.Set); ok && beforeSet.Equal(afterSet) {
				continue
			}
		}
		if !reflect.DeepEqual(got, value) {
			t.Errorf("failed operation changed %s: before=%#v after=%#v", key, value, got)
		}
	}
}

// These tests intentionally run serially because the provider retry config is
// process-wide. Restore it after each test; production request policies and SDK
// marshalling remain in use. Retry-After: 0 removes jitter for 429 and 503.
func urlFilteringProfileFailureRetryLimit(t *testing.T, attempts int) {
	t.Helper()
	previous := tfresource.RetryConfigData
	tfresource.RetryConfigData = tfresource.RetryConfig{MaxAttempts: &attempts}
	t.Cleanup(func() { tfresource.RetryConfigData = previous })
}

func urlFilteringProfileFailureResponse(req *http.Request, status int, message string) *http.Response {
	response := urlFilteringProfileTestResponse(req, status, fmt.Sprintf(`{"code":"InjectedFailure","message":%q}`, message))
	response.Header.Set("Retry-After", "0")
	return response
}

func urlFilteringProfileFailureSuccess(t *testing.T, req *http.Request, operation string) *http.Response {
	t.Helper()
	if operation == "delete" {
		return urlFilteringProfileTestResponse(req, http.StatusNoContent, "")
	}
	if strings.HasPrefix(operation, "list") {
		return urlFilteringProfileTestResponse(req, http.StatusOK, `{"items":[{"name":"recovered","parentResourceId":"policy-id"}]}`)
	}
	body := strings.TrimSuffix(urlFilteringProfileRegressionBody(t, "profile", true), "}") + `,"description":"recovered description"}`
	return urlFilteringProfileTestResponse(req, http.StatusOK, body)
}

func TestUnitUrlFilteringProfileFailurePreservesState(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusPreconditionFailed} {
		for _, name := range urlFilteringProfileFailureOperations {
			t.Run(fmt.Sprintf("%d/%s", status, name), func(t *testing.T) {
				operation := newUrlFilteringProfileFailureOperation(t, name)
				calls := 0
				c := urlFilteringProfileTestClient(func(req *http.Request) (*http.Response, error) {
					calls++
					return urlFilteringProfileFailureResponse(req, status, "injected-permanent-denial"), nil
				})
				diags := operation.run(urlFilteringProfileRegressionContext(t), c)
				if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), "injected-permanent-denial") {
					t.Fatalf("API failure must reach Terraform diagnostics: %v", diags)
				}
				if calls != 1 {
					t.Fatalf("nonretryable failure dispatched %d requests, want one", calls)
				}
				operation.assertUnchanged(t)
			})
		}
	}
}

func TestUnitUrlFilteringProfileFailureMalformedResponsePreservesState(t *testing.T) {
	for _, name := range urlFilteringProfileFailureOperations {
		t.Run(name, func(t *testing.T) {
			operation := newUrlFilteringProfileFailureOperation(t, name)
			calls := 0
			c := urlFilteringProfileTestClient(func(req *http.Request) (*http.Response, error) {
				calls++
				body := `{"name":"profile","description":"partial response","safeSearchEnabled":"invalid boolean"}`
				if strings.HasPrefix(name, "list") {
					body = `{"items":[{"name":"partial response"}],`
				}
				// DELETE has no response model to decode. Its fault is a broken
				// response transport, which must still preserve the managed ID.
				if name == "delete" {
					return nil, fmt.Errorf("injected transport failure")
				}
				return urlFilteringProfileTestResponse(req, http.StatusOK, body), nil
			})
			if diags := operation.run(urlFilteringProfileRegressionContext(t), c); !diags.HasError() {
				t.Fatal("invalid response must fail without publishing partially decoded values")
			}
			if calls != 1 {
				t.Fatalf("invalid success response dispatched %d requests, want one", calls)
			}
			operation.assertUnchanged(t)
		})
	}
}

func TestUnitUrlFilteringProfileRetryRecoveryAndExhaustion(t *testing.T) {
	urlFilteringProfileFailureRetryLimit(t, 3)
	for _, status := range []int{http.StatusTooManyRequests, http.StatusServiceUnavailable} {
		for _, name := range urlFilteringProfileFailureOperations {
			for _, recover := range []bool{true, false} {
				t.Run(fmt.Sprintf("%d/%s/recover_%t", status, name, recover), func(t *testing.T) {
					operation := newUrlFilteringProfileFailureOperation(t, name)
					calls := 0
					var bodies, paths, methods, tokens []string
					c := urlFilteringProfileTestClient(func(req *http.Request) (*http.Response, error) {
						calls++
						body := []byte(nil)
						if req.Body != nil {
							var err error
							body, err = io.ReadAll(req.Body)
							if err != nil {
								t.Error(err)
							}
						}
						bodies = append(bodies, string(body))
						paths = append(paths, req.URL.EscapedPath())
						methods = append(methods, req.Method)
						tokens = append(tokens, req.Header.Get("opc-retry-token"))
						if recover && calls == 3 {
							return urlFilteringProfileFailureSuccess(t, req, name), nil
						}
						return urlFilteringProfileFailureResponse(req, status, "injected-retryable-failure"), nil
					})
					diags := operation.run(urlFilteringProfileRegressionContext(t), c)
					if calls != 3 {
						t.Fatalf("retry calls=%d, want exactly the configured three attempts: %v", calls, diags)
					}
					for i := 1; i < calls; i++ {
						if bodies[i] != bodies[0] || paths[i] != paths[0] || methods[i] != methods[0] || tokens[i] != tokens[0] {
							t.Errorf("retry %d changed request body, identity, method, or idempotency token", i+1)
						}
					}
					if name == "create" && tokens[0] == "" {
						t.Error("create retries require a stable, nonempty idempotency token")
					}
					if !recover {
						if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), "injected-retryable-failure") {
							t.Fatalf("retry exhaustion must report the final API failure: %v", diags)
						}
						operation.assertUnchanged(t)
						return
					}
					if diags.HasError() {
						t.Fatal(diags)
					}
					if name == "delete" {
						if operation.d.Id() != "" {
							t.Fatalf("successful delete retained ID %q", operation.d.Id())
						}
					} else if operation.d.Id() == "" {
						t.Fatal("recovered operation did not publish an ID")
					} else if strings.HasPrefix(name, "list") {
						items := operation.d.Get("url_filtering_profile_summary_collection").([]interface{})[0].(map[string]interface{})["items"].([]interface{})
						if len(items) != 1 || items[0].(map[string]interface{})["name"] != "recovered" {
							t.Fatalf("recovered list contains stale/partial items: %#v", items)
						}
					} else if operation.d.State().Attributes["description"] != "recovered description" {
						t.Fatalf("recovered operation did not commit server state: %#v", operation.d.State())
					}
				})
			}
		}
	}
}

func TestUnitUrlFilteringProfileFailureContextCancellationAndDeadline(t *testing.T) {
	for _, name := range urlFilteringProfileFailureOperations {
		for _, deadline := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/deadline_%t", name, deadline), func(t *testing.T) {
				operation := newUrlFilteringProfileFailureOperation(t, name)
				ctx, cancel := context.WithCancel(context.Background())
				wantError := context.Canceled.Error()
				if deadline {
					cancel()
					ctx, cancel = context.WithTimeout(context.Background(), 250*time.Millisecond)
					wantError = context.DeadlineExceeded.Error()
				}
				defer cancel()
				entered, release, exited := make(chan struct{}), make(chan struct{}), make(chan struct{})
				var calls atomic.Int32
				c := urlFilteringProfileTestClient(func(req *http.Request) (*http.Response, error) {
					if calls.Add(1) != 1 {
						return nil, fmt.Errorf("unexpected dispatch after canceled operation")
					}
					close(entered)
					// Keep the HTTP operation pending until the provider has returned.
					// This proves cancellation is propagated without waiting for HTTP,
					// and avoids racing the SDK worker's response with its caller.
					<-release
					defer close(exited)
					return nil, req.Context().Err()
				})
				result := make(chan diag.Diagnostics, 1)
				go func() { result <- operation.run(ctx, c) }()
				select {
				case <-entered:
				case <-time.After(3 * time.Second):
					close(release)
					t.Fatal("SDK did not dispatch request")
				}
				if !deadline {
					cancel()
				}
				select {
				case diags := <-result:
					if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), wantError) {
						t.Errorf("canceled operation diagnostics=%v, want %q", diags, wantError)
					}
				case <-time.After(3 * time.Second):
					close(release)
					t.Fatal("provider did not return promptly after cancellation")
				}
				operation.assertUnchanged(t)
				close(release)
				select {
				case <-exited:
				case <-time.After(3 * time.Second):
					t.Fatal("mock transport did not exit")
				}
				if got := calls.Load(); got != 1 {
					t.Fatalf("canceled operation dispatched %d requests, want one", got)
				}
			})
		}
	}
}

func TestUnitUrlFilteringProfileFailureRetryBackoffRespectsDeadline(t *testing.T) {
	for _, status := range []int{http.StatusInternalServerError, http.StatusBadGateway, http.StatusGatewayTimeout} {
		for _, name := range urlFilteringProfileFailureOperations {
			t.Run(fmt.Sprintf("%d/%s", status, name), func(t *testing.T) {
				operation := newUrlFilteringProfileFailureOperation(t, name)
				calls := 0
				c := urlFilteringProfileTestClient(func(req *http.Request) (*http.Response, error) {
					calls++
					return urlFilteringProfileFailureResponse(req, status, "injected-server-failure"), nil
				})
				// These statuses use at least one second of ordinary backoff.
				// A shorter deadline must prevent a second request, promptly.
				ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
				defer cancel()
				diags := operation.run(ctx, c)
				if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), "deadline") {
					t.Fatalf("retry exceeding the context budget must report its deadline: %v", diags)
				}
				if calls != 1 {
					t.Fatalf("retry budget allowed %d requests, want one", calls)
				}
				operation.assertUnchanged(t)
			})
		}
	}
}

func TestUnitUrlFilteringProfilesRetryPaginationPublishesOnlyCompleteResult(t *testing.T) {
	urlFilteringProfileFailureRetryLimit(t, 3)
	for _, name := range []string{"list", "list_cached"} {
		for _, recover := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/recover_%t", name, recover), func(t *testing.T) {
				operation := newUrlFilteringProfileFailureOperation(t, name)
				var pages []string
				c := urlFilteringProfileTestClient(func(req *http.Request) (*http.Response, error) {
					page := req.URL.Query().Get("page")
					pages = append(pages, page)
					if page == "" {
						response := urlFilteringProfileTestResponse(req, http.StatusOK, `{"items":[{"name":"first","parentResourceId":"policy-id"}]}`)
						response.Header.Set("opc-next-page", "second-page")
						return response, nil
					}
					if recover && len(pages) == 4 {
						return urlFilteringProfileTestResponse(req, http.StatusOK, `{"items":[{"name":"second","parentResourceId":"policy-id"}]}`), nil
					}
					return urlFilteringProfileFailureResponse(req, http.StatusServiceUnavailable, "injected-second-page-failure"), nil
				})
				diags := operation.run(urlFilteringProfileRegressionContext(t), c)
				if want := []string{"", "second-page", "second-page", "second-page"}; !reflect.DeepEqual(pages, want) {
					t.Fatalf("retry must preserve the failing page without restarting pagination: got=%v want=%v", pages, want)
				}
				if !recover {
					if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), "injected-second-page-failure") {
						t.Fatalf("failed page must fail the complete read: %v", diags)
					}
					operation.assertUnchanged(t)
					return
				}
				if diags.HasError() {
					t.Fatal(diags)
				}
				items := operation.d.Get("url_filtering_profile_summary_collection").([]interface{})[0].(map[string]interface{})["items"].([]interface{})
				var names []string
				for _, item := range items {
					names = append(names, item.(map[string]interface{})["name"].(string))
				}
				if !reflect.DeepEqual(names, []string{"first", "second"}) {
					t.Fatalf("recovered pagination published duplicate, stale, or missing items: %v", names)
				}
			})
		}
	}
}
