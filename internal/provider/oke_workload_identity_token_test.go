// Copyright (c) 2026, Oracle and/or its affiliates.
// Licensed under the Mozilla Public License Version 2.0

package provider

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/oracle/oci-go-sdk/v65/common/auth"
	tf_client "github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/globalvar"
)

type serviceAccountTokenFunc func() (string, error)

func (f serviceAccountTokenFunc) ServiceAccountToken() (string, error) { return f() }

func setupOKEEnvironment(t *testing.T) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "ca.crt")
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(auth.ResourcePrincipalVersionEnvVar, "2.2")
	t.Setenv(auth.ResourcePrincipalRegionEnvVar, "us-phoenix-1")
	t.Setenv(auth.KubernetesServiceHostEnvVar, "127.0.0.1")
	t.Setenv(auth.OciKubernetesServiceAccountCertPath, path)
}

func TestUnitInProcessOKEAuthenticationIsolationAndRenewableSupplier(t *testing.T) {
	setupOKEEnvironment(t)
	var first, second atomic.Int64
	makeOptions := func(calls *atomic.Int64) InProcessOptions {
		return InProcessOptions{OKEWorkloadIdentityTokenProvider: serviceAccountTokenFunc(func() (string, error) {
			calls.Add(1)
			return "", fmt.Errorf("sensitive-token-must-not-leak")
		})}
	}
	for _, framework := range []bool{false, true} {
		for i, options := range []InProcessOptions{makeOptions(&first), makeOptions(&second)} {
			var providers []auth.ConfigurationProviderWithClaimAccess
			if framework {
				p := NewFrameworkProviderForInProcessWithOptions(options).(*ociPluginProvider)
				p.auth, p.region = globalvar.AuthOKEWorkloadIdentity, "us-ashburn-1"
				got, err := p._getConfigProviders()
				if err != nil {
					t.Fatal(err)
				}
				providers = append(providers, got[0].(auth.ConfigurationProviderWithClaimAccess))
			} else {
				d := schema.TestResourceDataRaw(t, SchemaMap(), map[string]any{"auth": globalvar.AuthOKEWorkloadIdentity, "region": "us-ashburn-1"})
				got, err := getConfigProvidersForMode(d, strings.ToLower(globalvar.AuthOKEWorkloadIdentity), true, options)
				if err != nil {
					t.Fatal(err)
				}
				providers = append(providers, got[0].(auth.ConfigurationProviderWithClaimAccess))
			}
			p := providers[0]
			if region, err := p.Region(); err != nil || region != "us-ashburn-1" {
				t.Fatalf("region = %q, %v", region, err)
			}
			for range 2 {
				_, err := p.KeyID()
				if err == nil || strings.Contains(err.Error(), "sensitive-token") {
					t.Fatalf("unsafe or missing supplier error: %v", err)
				}
			}
			wantFirst, wantSecond := int64(2), int64(0)
			if framework {
				wantFirst += 2
				wantSecond += 2
			}
			if i == 1 {
				wantSecond += 2
			}
			if first.Load() != wantFirst || second.Load() != wantSecond {
				t.Fatalf("suppliers crossed: first=%d second=%d", first.Load(), second.Load())
			}
		}
	}
}

func TestUnitInProcessOKERejectsIncompatibleAuthentication(t *testing.T) {
	options := InProcessOptions{OKEWorkloadIdentityTokenProvider: serviceAccountTokenFunc(func() (string, error) { t.Fatal("supplier must not be called"); return "", nil })}
	p := NewSDKv2ProviderForInProcessConfigurationWithOptions(options)
	diags := p.Configure(context.Background(), sdkterraform.NewResourceConfigRaw(map[string]any{"auth": "ApiKey"}))
	if !diags.HasError() {
		t.Fatal("SDKv2 accepted custom supplier with ApiKey")
	}
	fw := NewFrameworkProviderForInProcessWithOptions(options).(*ociPluginProvider)
	fw.auth = "ApiKey"
	if _, err := fw._getConfigProviders(); err == nil {
		t.Fatal("Framework accepted custom supplier with ApiKey")
	}
}

func TestUnitInProcessOKEZeroOptionsPreserveDefaultRegionSelection(t *testing.T) {
	setupOKEEnvironment(t)
	for _, test := range []struct {
		name   string
		region string
		want   string
	}{
		{name: "configured region", region: "us-ashburn-1", want: "us-ashburn-1"},
		{name: "workload region fallback", want: "us-phoenix-1"},
	} {
		t.Run(test.name, func(t *testing.T) {
			p, err := (InProcessOptions{}).okeConfigurationProvider(test.region)
			if err != nil {
				t.Fatal(err)
			}
			if region, err := p.Region(); err != nil || region != test.want {
				t.Fatalf("default OKE region = %q, %v; want %q", region, err, test.want)
			}
		})
	}
}

func TestUnitInProcessOKERejectsTypedNilSupplier(t *testing.T) {
	var supplier serviceAccountTokenFunc
	options := InProcessOptions{OKEWorkloadIdentityTokenProvider: supplier}
	for _, authType := range []string{"OKEWorkloadIdentity", "ApiKey"} {
		if err := options.validate(authType); err == nil {
			t.Fatalf("accepted typed nil supplier with %s", authType)
		}
	}
}

func TestUnitInProcessOKEDoesNotFallBackToOtherCredentials(t *testing.T) {
	setupOKEEnvironment(t)
	options := InProcessOptions{OKEWorkloadIdentityTokenProvider: serviceAccountTokenFunc(func() (string, error) { return "", fmt.Errorf("secretJWT") })}
	for _, framework := range []bool{false, true} {
		clients := &tf_client.OracleClients{Configuration: map[string]string{}}
		var configuration auth.ConfigurationProviderWithClaimAccess
		if framework {
			p := NewFrameworkProviderForInProcessWithOptions(options).(*ociPluginProvider)
			p.auth, p.region, p.tenancyOcid = globalvar.AuthOKEWorkloadIdentity, "us-ashburn-1", "fallback-tenancy"
			got, err := p._GetSdkConfigProvider(clients)
			if err != nil {
				t.Fatal(err)
			}
			configuration = got.(auth.ConfigurationProviderWithClaimAccess)
		} else {
			d := schema.TestResourceDataRaw(t, SchemaMap(), map[string]any{"auth": globalvar.AuthOKEWorkloadIdentity, "region": "us-ashburn-1", "tenancy_ocid": "fallback-tenancy"})
			got, err := getSdkConfigProvider(d, clients, true, options)
			if err != nil {
				t.Fatal(err)
			}
			configuration = got.(auth.ConfigurationProviderWithClaimAccess)
		}
		if value, err := configuration.TenancyOCID(); err == nil || value != "" || strings.Contains(err.Error(), "secretJWT") {
			t.Fatalf("fell back to ambient credentials: tenancy=%q error=%v", value, err)
		}
	}
}

type failedExchangeConfiguration struct {
	auth.ConfigurationProviderWithClaimAccess
}

func (failedExchangeConfiguration) KeyID() (string, error) {
	return "secretJWT", fmt.Errorf("secretJWT")
}
func (failedExchangeConfiguration) PrivateRSAKey() (*rsa.PrivateKey, error) {
	return nil, fmt.Errorf("secretJWT")
}
func (failedExchangeConfiguration) TenancyOCID() (string, error) {
	return "secretJWT", fmt.Errorf("secretJWT")
}
func (failedExchangeConfiguration) GetClaim(string) (any, error) {
	return "secretJWT", fmt.Errorf("secretJWT")
}

func TestUnitInProcessOKEExchangeErrorsAreSanitized(t *testing.T) {
	p := okeTokenConfigurationProvider{ConfigurationProviderWithClaimAccess: failedExchangeConfiguration{}}
	for _, call := range []func() (any, error){
		func() (any, error) { value, err := p.KeyID(); return value, err },
		func() (any, error) { value, err := p.PrivateRSAKey(); return value, err },
		func() (any, error) { value, err := p.TenancyOCID(); return value, err },
		func() (any, error) { return p.GetClaim("res_tenant") },
	} {
		value, err := call()
		if err == nil || strings.Contains(fmt.Sprint(value, err), "secretJWT") {
			t.Fatalf("exchange failure exposed credentials: %v %v", value, err)
		}
	}
}

func TestUnitSafeServiceAccountTokenProviderRefreshAndErrors(t *testing.T) {
	value := "first"
	p := safeServiceAccountTokenProvider{serviceAccountTokenFunc(func() (string, error) { return value, nil })}
	for _, want := range []string{"first", "second"} {
		value = want
		if got, err := p.ServiceAccountToken(); err != nil || got != want {
			t.Fatalf("token=%q error=%v", got, err)
		}
	}
	value = " "
	if _, err := p.ServiceAccountToken(); err == nil {
		t.Fatal("accepted empty token")
	}
}

func TestUnitOKETokenFileRotationAndFailures(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "token")
	p := okeTokenFile{path: path}
	for _, token := range []string{"first-jwt", "second-jwt"} {
		next := filepath.Join(dir, "next")
		if err := os.WriteFile(next, []byte(token+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(next, path); err != nil {
			t.Fatal(err)
		}
		if got, err := p.ServiceAccountToken(); err != nil || got != token {
			t.Fatalf("rotation: %q %v", got, err)
		}
	}
	for _, content := range []string{"", strings.Repeat("x", 128*1024+1)} {
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		if got, err := p.ServiceAccountToken(); err == nil || got != "" {
			t.Fatal("accepted invalid file")
		}
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if got, err := p.ServiceAccountToken(); err == nil || got != "" || strings.Contains(err.Error(), path) {
		t.Fatalf("unsafe read failure: %q %v", got, err)
	}
}

func TestUnitOKETokenSourceValidation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "token")
	callback := InProcessOptions{OKEWorkloadIdentityTokenProvider: serviceAccountTokenFunc(func() (string, error) { return "callback", nil })}
	for _, tc := range []struct {
		options    InProcessOptions
		auth, path string
	}{
		{InProcessOptions{}, "ApiKey", path},
		{InProcessOptions{}, "OKEWorkloadIdentity", "relative/token"},
		{callback, "OKEWorkloadIdentity", path},
	} {
		if _, err := tc.options.withOKETokenPath(tc.auth, tc.path); err == nil {
			t.Fatal("accepted incompatible token source")
		}
	}
	if _, err := (InProcessOptions{}).withOKETokenPath("OKEWorkloadIdentity", path); err != nil {
		t.Fatal(err)
	}
}

func TestUnitOKETokenFileRejectsWhitespaceAndDirectory(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "token")
	if err := os.WriteFile(path, []byte(" \n\t"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{path, dir} {
		if token, err := (okeTokenFile{path: path}).ServiceAccountToken(); err == nil || token != "" {
			t.Fatalf("accepted an invalid token file: token=%q error=%v", token, err)
		}
	}
}

func TestUnitOKETokenFileFollowsProjectedVolumeRotation(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"first", "second"} {
		version := filepath.Join(dir, name)
		if err := os.Mkdir(version, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(version, "token"), []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("first", filepath.Join(dir, "..data")); err != nil {
		t.Skipf("symlinks are unavailable: %v", err)
	}
	if err := os.Symlink(filepath.Join("..data", "token"), filepath.Join(dir, "token")); err != nil {
		t.Fatal(err)
	}
	p := okeTokenFile{path: filepath.Join(dir, "token")}
	if token, err := p.ServiceAccountToken(); err != nil || token != "first" {
		t.Fatalf("initial token=%q error=%v", token, err)
	}
	if err := os.Symlink("second", filepath.Join(dir, "..data-next")); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(dir, "..data-next"), filepath.Join(dir, "..data")); err != nil {
		t.Fatal(err)
	}
	if token, err := p.ServiceAccountToken(); err != nil || token != "second" {
		t.Fatalf("rotated token=%q error=%v", token, err)
	}
}

func TestUnitOKECLITokenSourceIsExclusiveForBothProviders(t *testing.T) {
	setupOKEEnvironment(t)
	path := filepath.Join(t.TempDir(), "missing-token")
	for _, framework := range []bool{false, true} {
		clients := &tf_client.OracleClients{Configuration: map[string]string{}}
		var p auth.ConfigurationProviderWithClaimAccess
		if framework {
			fw := New().(*ociPluginProvider) // Normal CLI constructor, not embedded.
			fw.auth, fw.region, fw.okeWorkloadIdentityTokenPath, fw.tenancyOcid = "OKEWorkloadIdentity", "us-ashburn-1", path, "ambient-tenancy"
			got, err := fw._GetSdkConfigProvider(clients)
			if err != nil {
				t.Fatal(err)
			}
			p = got.(auth.ConfigurationProviderWithClaimAccess)
		} else {
			d := schema.TestResourceDataRaw(t, SchemaMap(), map[string]any{"auth": "OKEWorkloadIdentity", "region": "us-ashburn-1", "tenancy_ocid": "ambient-tenancy", globalvar.OKEWorkloadIdentityTokenPathAttrName: path})
			got, err := getSdkConfigProvider(d, clients, false)
			if err != nil {
				t.Fatal(err)
			}
			p = got.(auth.ConfigurationProviderWithClaimAccess)
		}
		if region, _ := p.Region(); region != "us-ashburn-1" {
			t.Fatalf("wrong client region %q", region)
		}
		if value, err := p.TenancyOCID(); err == nil || value != "" || strings.Contains(err.Error(), path) {
			t.Fatalf("unsafe ambient fallback: %q %v", value, err)
		}
	}
}

// Build protocol configuration so unknown values reach the real Configure
// entry points without being reduced to Go zero values by test fixtures.
func okeTokenPathTestConfig(typ tftypes.Type, tokenPath any) tftypes.Value {
	attributes := typ.(tftypes.Object).AttributeTypes
	values := make(map[string]tftypes.Value, len(attributes))
	for name, attrType := range attributes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	values[globalvar.AuthAttrName] = tftypes.NewValue(tftypes.String, globalvar.AuthOKEWorkloadIdentity)
	values[globalvar.RegionAttrName] = tftypes.NewValue(tftypes.String, "us-ashburn-1")
	values[globalvar.OKEWorkloadIdentityTokenPathAttrName] = tftypes.NewValue(tftypes.String, tokenPath)
	return tftypes.NewValue(typ, values)
}

func TestUnitOKETokenPathConfigureValues(t *testing.T) {
	// If a regression selects default pod auth, stop SDK initialization before
	// it can contact OKE. The expected diagnostic must identify the unknown path.
	t.Setenv(auth.OciKubernetesServiceAccountCertPath, filepath.Join(t.TempDir(), "missing-ca.crt"))
	for _, tc := range []struct {
		name       string
		value      any
		diagnostic string
	}{
		{"unknown", tftypes.UnknownValue, "oke_workload_identity_token_path must be known"},
		{"null retains default pod identity", nil, "error getting Kubernetes Service Account Token"},
		{"known selects explicit token source", filepath.Join(t.TempDir(), "test.jwt"), "cannot initialize OKE workload identity with the configured ServiceAccount token"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, inProcess := range []bool{false, true} {
				t.Run(fmt.Sprintf("SDKv2/inProcess=%t", inProcess), func(t *testing.T) {
					p := newSDKv2ProviderWithMaps(inProcess, nil, nil)
					server := p.GRPCProvider()
					schemaResp, err := server.GetProviderSchema(t.Context(), &tfprotov5.GetProviderSchemaRequest{})
					if err != nil {
						t.Fatal(err)
					}
					typ := schemaResp.Provider.ValueType()
					raw, err := tfprotov5.NewDynamicValue(typ, okeTokenPathTestConfig(typ, tc.value))
					if err != nil {
						t.Fatal(err)
					}
					response, err := server.ConfigureProvider(t.Context(), &tfprotov5.ConfigureProviderRequest{TerraformVersion: "1.4.6", Config: &raw})
					if err != nil {
						t.Fatal(err)
					}
					if len(response.Diagnostics) != 1 || response.Diagnostics[0].Severity != tfprotov5.DiagnosticSeverityError || !strings.Contains(response.Diagnostics[0].Summary+response.Diagnostics[0].Detail, tc.diagnostic) {
						t.Fatalf("unexpected Configure diagnostics: %v", response.Diagnostics)
					}
					if p.Meta() != nil {
						t.Fatal("unknown path configured provider clients")
					}
				})
				t.Run(fmt.Sprintf("Framework/inProcess=%t", inProcess), func(t *testing.T) {
					p := &ociPluginProvider{inProcess: inProcess}
					var schemaResp fwprovider.SchemaResponse
					p.Schema(t.Context(), fwprovider.SchemaRequest{}, &schemaResp)
					typ := schemaResp.Schema.Type().TerraformType(t.Context())
					var response fwprovider.ConfigureResponse
					p.Configure(t.Context(), fwprovider.ConfigureRequest{TerraformVersion: "1.4.6", Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: okeTokenPathTestConfig(typ, tc.value)}}, &response)
					if len(response.Diagnostics) != 1 || !response.Diagnostics.HasError() || !strings.Contains(response.Diagnostics[0].Detail(), tc.diagnostic) {
						t.Fatalf("unexpected Configure diagnostics: %v", response.Diagnostics)
					}
					if response.ResourceData != nil || response.DataSourceData != nil {
						t.Fatal("unknown path configured provider clients")
					}
				})
			}
		})
	}
}
