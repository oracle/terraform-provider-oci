// Copyright (c) 2026, Oracle and/or its affiliates.
// Licensed under the Mozilla Public License Version 2.0

package vault

import (
	"crypto/rand"
	"crypto/rsa"
	"log"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/oracle/oci-go-sdk/v65/common"
	"github.com/oracle/terraform-provider-oci/internal/client"
)

// Unlike io.Discard, this writer keeps the standard logger's formatting path
// enabled. The tests must detect metadata formatting even when logs are hidden.
type metadataTestWriter struct{}

func (metadataTestWriter) Write(b []byte) (int, error) { return len(b), nil }

func enableMetadataTestLogging(t *testing.T) {
	t.Helper()
	previous := log.Writer()
	log.SetOutput(metadataTestWriter{})
	t.Cleanup(func() { log.SetOutput(previous) })
}

type metadataFormatProbe struct{ formatted bool }

func (p *metadataFormatProbe) String() string {
	p.formatted = true
	return "provider metadata must not be formatted"
}

func TestUnitVaultConfigureDoesNotFormatProviderMetadata(t *testing.T) {
	enableMetadataTestLogging(t)
	probe := &metadataFormatProbe{}
	response := &datasource.ConfigureResponse{}
	(&VaultSecretVersionDataSource{}).Configure(t.Context(), datasource.ConfigureRequest{ProviderData: probe}, response)
	if !response.Diagnostics.HasError() {
		t.Fatal("unexpected provider metadata must still return a diagnostic")
	}
	if probe.formatted {
		t.Fatal("Configure formatted provider metadata")
	}
}

// These credentials are entirely synthetic. Constructing the SDK clients does
// not make API calls, and the test never invokes an SDK request method.
type metadataTestCredentials struct{ key *rsa.PrivateKey }

func (p metadataTestCredentials) PrivateRSAKey() (*rsa.PrivateKey, error) { return p.key, nil }
func (metadataTestCredentials) KeyID() (string, error)                    { return "tenancy/user/fingerprint", nil }
func (metadataTestCredentials) TenancyOCID() (string, error)              { return "tenancy", nil }
func (metadataTestCredentials) UserOCID() (string, error)                 { return "user", nil }
func (metadataTestCredentials) KeyFingerprint() (string, error)           { return "fingerprint", nil }
func (metadataTestCredentials) Region() (string, error)                   { return "us-ashburn-1", nil }
func (metadataTestCredentials) AuthType() (common.AuthConfig, error) {
	return common.AuthConfig{AuthType: common.UserPrincipal}, nil
}

func TestUnitVaultConfigureConcurrentClientAccess(t *testing.T) {
	enableMetadataTestLogging(t)
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		create func(*client.OracleClients, common.ConfigurationProvider, client.ConfigureClient) error
	}{
		{"lazy", client.CreateSDKClientsLazy},
		{"eager", client.CreateSDKClients},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clients := &client.OracleClients{SdkClientMap: make(map[string]interface{})}
			if err := tc.create(clients, metadataTestCredentials{key}, func(*common.BaseClient) error { return nil }); err != nil {
				t.Fatal(err)
			}
			start := make(chan struct{})
			var wg sync.WaitGroup
			for range 4 {
				wg.Go(func() {
					<-start
					for range 100 {
						// Framework creates a data source per read, but passes
						// the same provider metadata to each Configure call.
						d := &VaultSecretVersionDataSource{}
						response := &datasource.ConfigureResponse{}
						d.Configure(t.Context(), datasource.ConfigureRequest{ProviderData: clients}, response)
						if response.Diagnostics.HasError() || d.clients != clients {
							t.Error("Configure did not retain the owning provider's clients")
							return
						}
					}
				})
			}
			wg.Go(func() {
				<-start
				for range 100 {
					if _, err := clients.GetClientWithError("oci_vault.VaultsClient"); err != nil {
						t.Errorf("get Vault client: %v", err)
						return
					}
				}
			})
			close(start)
			wg.Wait()
		})
	}
}
