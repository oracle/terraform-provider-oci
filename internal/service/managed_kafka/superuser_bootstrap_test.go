package managed_kafka

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/oracle/oci-go-sdk/v65/common"
	"github.com/oracle/oci-go-sdk/v65/managedkafka"
	"github.com/oracle/oci-go-sdk/v65/vault"
)

type bootstrapSigner struct{}

func (bootstrapSigner) Sign(*http.Request) error { return nil }

type bootstrapDispatcher func(*http.Request) (*http.Response, error)

func (d bootstrapDispatcher) Do(req *http.Request) (*http.Response, error) { return d(req) }

func bootstrapHTTP(body string, status int) *http.Response {
	return &http.Response{
		StatusCode: status, Header: http.Header{"Content-Type": []string{"application/json"}},
		Body: io.NopCloser(strings.NewReader(body)),
	}
}

type bootstrapAPIs struct {
	data  *string
	kafka *managedkafka.KafkaClusterClient
	vault *vault.VaultsClient
}

func (a bootstrapAPIs) KafkaClusterClient() *managedkafka.KafkaClusterClient { return a.kafka }
func (a bootstrapAPIs) VaultsClient() *vault.VaultsClient                    { return a.vault }
func (a bootstrapAPIs) LoadKafkaBootstrap(context.Context) (string, error)   { return *a.data, nil }
func (a bootstrapAPIs) SaveKafkaBootstrap(_ context.Context, previous, next string) error {
	if *a.data != previous {
		return errors.New("concurrent checkpoint write")
	}
	*a.data = next
	return nil
}

type fakeKafkaBootstrap struct {
	journal      string
	binding      string
	current      int
	requests     int
	accepted     map[string]bool
	finished     bool
	loseResponse bool
}

func (f *fakeKafkaBootstrap) client(t *testing.T) bootstrapAPIs {
	fake := common.BaseClient{
		Host: "https://mock.invalid", UserAgent: "bootstrap-test", Signer: bootstrapSigner{},
		HTTPClient: bootstrapDispatcher(func(req *http.Request) (*http.Response, error) {
			path := req.URL.Path
			switch {
			case strings.HasSuffix(path, "/actions/enableSuperuser"):
				f.requests++
				token := req.Header.Get("opc-retry-token")
				if token == "" || !strings.Contains(f.journal, token) {
					t.Error("enable sent before saving its retry token")
				}
				if req.Header.Get("if-match") != "original" {
					t.Error("enable did not use the saved ETag")
				}
				f.accepted[token] = true
				if f.loseResponse {
					f.loseResponse = false
					panic("response lost after OCI accepted the enable")
				}
				response := bootstrapHTTP("", http.StatusAccepted)
				response.Header.Set("opc-work-request-id", "work")
				return response, nil
			case strings.HasSuffix(path, "/kafkaClusters/cluster"):
				response := bootstrapHTTP(fmt.Sprintf(`{"secretId":%q,"lifecycleState":"ACTIVE"}`, f.binding), http.StatusOK)
				response.Header.Set("etag", "original")
				return response, nil
			case strings.HasSuffix(path, "/workRequests/work"):
				status := "ACCEPTED"
				if f.finished {
					status = "SUCCEEDED"
				}
				return bootstrapHTTP(fmt.Sprintf(`{"operationType":"ENABLE_SUPERUSER","status":%q,"resources":[{"entityType":"kafkacluster","identifier":"cluster","actionType":"UPDATED"}]}`, status), http.StatusOK), nil
			case strings.HasSuffix(path, "/workRequests"):
				return bootstrapHTTP(`{"items":[{"operationType":"ENABLE_SUPERUSER","status":"SUCCEEDED","timeAccepted":"2026-01-01T00:00:01Z"}]}`, http.StatusOK), nil
			case strings.HasSuffix(path, "/secret/versions"):
				stamp := "2026-01-01T00:00:00Z"
				if f.current > 1 {
					stamp = "2026-01-01T00:00:02Z"
				}
				return bootstrapHTTP(fmt.Sprintf(`[{"versionNumber":%d,"timeCreated":%q,"stages":["CURRENT"]}]`, f.current, stamp), http.StatusOK), nil
			default:
				t.Errorf("unexpected API path %s", path)
				return bootstrapHTTP("", http.StatusBadRequest), nil
			}
		}),
	}
	return bootstrapAPIs{data: &f.journal, kafka: &managedkafka.KafkaClusterClient{BaseClient: fake}, vault: &vault.VaultsClient{BaseClient: fake}}
}

func TestSuperuserBootstrapLostResponse(t *testing.T) {
	fake := &fakeKafkaBootstrap{current: 1, accepted: map[string]bool{}, loseResponse: true}
	ctx := context.Background()
	now := time.Now()
	call := func() error {
		return ensureKafkaSuperuser(ctx, fake.client(t), "cluster", "secret", "compartment", now)
	}
	if err := call(); err == nil || !strings.Contains(err.Error(), "response lost") {
		t.Fatalf("expected loss after OCI acceptance, got %v", err)
	}
	if err := call(); err == nil || !strings.Contains(err.Error(), "waiting") {
		t.Fatalf("expected a pending work request, got %v", err)
	}
	if err := call(); err == nil || !strings.Contains(err.Error(), "waiting") {
		t.Fatalf("expected in-flight recovery, got %v", err)
	}
	if fake.requests != 2 || len(fake.accepted) != 1 {
		t.Fatalf("got %d requests and %d effective enables, want two requests and one enable", fake.requests, len(fake.accepted))
	}
	fake.finished = true
	fake.binding = "secret"
	if err := call(); err == nil || !strings.Contains(err.Error(), "credential to become current") {
		t.Fatalf("placeholder must not count as ready, got %v", err)
	}
	fake.current = 1 + len(fake.accepted)
	for _, clearJournal := range []bool{false, true} {
		if clearJournal {
			fake.journal = ""
		}
		data := schema.TestResourceDataRaw(t, ManagedKafkaKafkaClusterSuperusersManagementResource().Schema, map[string]interface{}{
			"kafka_cluster_id": "cluster", "secret_id": "secret", "compartment_id": "compartment", "enable_superuser": true,
		})
		if diags := createManagedKafkaKafkaClusterSuperusersManagement(ctx, data, fake.client(t)); diags.HasError() || data.Id() == "" {
			t.Fatalf("expected recovery to set Terraform state, diagnostics=%v", diags)
		}
	}
	if fake.requests != 2 || fake.current != 2 {
		t.Fatalf("successful recovery changed requests or credential version")
	}
}

func TestSuperuserBootstrapDoesNotReplayConflictOrExpiredAttempt(t *testing.T) {
	fake := &fakeKafkaBootstrap{current: 1, accepted: map[string]bool{}, binding: "different"}
	ctx := context.Background()
	now := time.Now()
	if err := ensureKafkaSuperuser(ctx, fake.client(t), "cluster", "secret", "compartment", now); err == nil || !strings.Contains(err.Error(), "different") {
		t.Fatalf("expected a conflicting binding, got %v", err)
	}
	fake.binding = ""
	if _, err := persistKafkaBootstrap(ctx, fake.client(t), "", kafkaBootstrapAttempt{
		Cluster: "cluster", Secret: "secret", Compartment: "compartment", Token: "old", Baseline: 1,
		Started: now.Add(-24 * time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	if err := ensureKafkaSuperuser(ctx, fake.client(t), "cluster", "secret", "compartment", now); err == nil || !strings.Contains(err.Error(), "expired") {
		t.Fatalf("expected expired attempt to stop reconciliation, got %v", err)
	}
	if fake.requests != 0 {
		t.Fatal("conflicting or expired attempt called EnableSuperuser")
	}
}

func TestSuperuserBootstrapCompletesFreshAttempt(t *testing.T) {
	fake := &fakeKafkaBootstrap{current: 1, accepted: map[string]bool{}}
	ctx := context.Background()
	now := time.Now()
	call := func() error {
		return ensureKafkaSuperuser(ctx, fake.client(t), "cluster", "secret", "compartment", now)
	}
	if err := call(); err == nil || !strings.Contains(err.Error(), "waiting") {
		t.Fatalf("expected a pending work request, got %v", err)
	}
	fake.finished, fake.binding = true, "secret"
	fake.current = 1 + len(fake.accepted)
	if err := call(); err != nil {
		t.Fatal(err)
	}
	if fake.requests != 1 || fake.current != 2 {
		t.Fatalf("fresh bootstrap got %d requests and secret version %d", fake.requests, fake.current)
	}
}
