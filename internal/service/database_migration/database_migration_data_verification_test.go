package database_migration

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_common "github.com/oracle/oci-go-sdk/v65/common"
	oci_database_migration "github.com/oracle/oci-go-sdk/v65/databasemigration"
)

type dataVerificationTestSigner struct{}

func (dataVerificationTestSigner) Sign(*http.Request) error { return nil }

type dataVerificationTestTransport func(*http.Request) (*http.Response, error)

func (f dataVerificationTestTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestRunDataVerificationRequestAndResult(t *testing.T) {
	for _, tc := range []struct {
		state     string
		wantError bool
		poll      bool
	}{
		{state: "SUCCEEDED"},
		{state: "FAILED", wantError: true},
		{state: "ACCEPTED", poll: true},
	} {
		t.Run(tc.state, func(t *testing.T) {
			var called bool
			transport := dataVerificationTestTransport(func(r *http.Request) (*http.Response, error) {
				called = true
				if tc.poll && r.Method == http.MethodGet {
					if !strings.HasSuffix(r.URL.Path, "/migrations/test-migration/dataVerification/detail") {
						t.Errorf("unexpected polling path %s", r.URL.Path)
					}
					return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"lifecycleState":"SUCCEEDED"}`))}, nil
				}
				if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/migrations/test-migration/actions/runDataVerification") {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				var body map[string]interface{}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["type"] != "DEFAULT" {
					t.Errorf("request body = %v, decode error = %v; want type DEFAULT", body, err)
				}
				return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(fmt.Sprintf(`{"lifecycleState":%q}`, tc.state)))}, nil
			})
			client := oci_database_migration.DatabaseMigrationClient{BaseClient: oci_common.BaseClient{
				HTTPClient: &http.Client{Transport: transport}, Signer: dataVerificationTestSigner{}, Host: "https://example.invalid", BasePath: "20230518", UserAgent: "terraform-provider-test",
			}}
			data := schema.TestResourceDataRaw(t, DatabaseMigrationMigrationResource().Schema, nil)
			data.SetId("test-migration")
			crud := DatabaseMigrationMigrationResourceCrud{Client: &client}
			crud.D = data
			err := crud.RunDataVerification(context.Background())
			if !called || (err != nil) != tc.wantError {
				t.Fatalf("called = %v, error = %v; want error = %v", called, err, tc.wantError)
			}
		})
	}
}
