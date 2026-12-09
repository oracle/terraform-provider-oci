// Copyright (c) 2026, Oracle and/or its affiliates.
// Licensed under the Mozilla Public License Version 2.0

package vault

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	oci_vault "github.com/oracle/oci-go-sdk/v65/vault"
	"github.com/oracle/terraform-provider-oci/internal/client"
)

func TestReadReturnsLazyClientInitializationError(t *testing.T) {
	dataSource := &VaultSecretVersionDataSource{}
	request := datasource.ConfigureRequest{
		ProviderData: &client.OracleClients{SdkClientMap: make(map[string]interface{})},
	}
	response := &datasource.ConfigureResponse{}

	dataSource.Configure(t.Context(), request, response)
	if response.Diagnostics.HasError() {
		t.Fatalf("Configure returned diagnostics: %v", response.Diagnostics)
	}

	readResponse := &datasource.ReadResponse{}
	dataSource.Read(t.Context(), datasource.ReadRequest{}, readResponse)
	if !readResponse.Diagnostics.HasError() {
		t.Fatal("Read did not return the lazy Vault client initialization error")
	}
}

func TestConfigureRejectsUnexpectedProviderData(t *testing.T) {
	dataSource := &VaultSecretVersionDataSource{}
	request := datasource.ConfigureRequest{ProviderData: "unexpected"}
	response := &datasource.ConfigureResponse{}

	dataSource.Configure(t.Context(), request, response)

	if !response.Diagnostics.HasError() {
		t.Fatal("Configure accepted an unexpected provider data type")
	}
}

func TestReadRejectsUnexpectedVaultClientType(t *testing.T) {
	dataSource := &VaultSecretVersionDataSource{
		clients: &client.OracleClients{
			SdkClientMap: map[string]interface{}{"oci_vault.VaultsClient": "unexpected"},
		},
	}
	response := &datasource.ReadResponse{}

	dataSource.Read(t.Context(), datasource.ReadRequest{}, response)

	if !response.Diagnostics.HasError() {
		t.Fatal("Read accepted an unexpected Vault client type")
	}
}

func TestUnitVaultConfigureClearsStaleClients(t *testing.T) {
	for _, tc := range []struct {
		name               string
		data               any
		wantConfigureError bool
	}{
		{name: "nil provider data"},
		{name: "typed nil provider data", data: (*client.OracleClients)(nil)},
		{name: "wrong provider data type", data: "unexpected", wantConfigureError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dataSource := &VaultSecretVersionDataSource{}
			clients := &client.OracleClients{SdkClientMap: make(map[string]interface{})}
			configured := &datasource.ConfigureResponse{}
			dataSource.Configure(t.Context(), datasource.ConfigureRequest{ProviderData: clients}, configured)
			if configured.Diagnostics.HasError() || dataSource.clients != clients {
				t.Fatal("initial configuration did not retain the provider clients")
			}

			reconfigured := &datasource.ConfigureResponse{}
			dataSource.Configure(t.Context(), datasource.ConfigureRequest{ProviderData: tc.data}, reconfigured)
			if reconfigured.Diagnostics.HasError() != tc.wantConfigureError {
				t.Fatalf("unexpected reconfiguration diagnostics: %v", reconfigured.Diagnostics)
			}
			if dataSource.clients != nil {
				t.Fatal("invalid reconfiguration retained stale provider clients")
			}
			read := &datasource.ReadResponse{}
			dataSource.Read(t.Context(), datasource.ReadRequest{}, read)
			if errors := read.Diagnostics.Errors(); len(errors) != 1 || errors[0].Summary() != "OCI Vault client is not configured" {
				t.Fatalf("Read did not reject the unconfigured client: %v", read.Diagnostics)
			}
		})
	}
}

func TestUnitVaultReadRejectsNilSDKClient(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value any
	}{
		{name: "nil client"},
		{name: "typed nil client", value: (*oci_vault.VaultsClient)(nil)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dataSource := &VaultSecretVersionDataSource{
				clients: &client.OracleClients{SdkClientMap: map[string]interface{}{
					"oci_vault.VaultsClient": tc.value,
				}},
			}
			response := &datasource.ReadResponse{}
			dataSource.Read(t.Context(), datasource.ReadRequest{}, response)
			if errors := response.Diagnostics.Errors(); len(errors) != 1 || errors[0].Summary() != "Unexpected OCI Vault client type" {
				t.Fatalf("Read did not reject the nil SDK client before invoking CRUD: %v", response.Diagnostics)
			}
		})
	}
}
