// Copyright (c) 2026, Oracle and/or its affiliates.
// Licensed under the Mozilla Public License Version 2.0

package provider

import (
	"crypto/rsa"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/oracle/oci-go-sdk/v65/common/auth"
	"github.com/oracle/terraform-provider-oci/internal/globalvar"
)

// Shared token-source handling for the existing OKEWorkloadIdentity auth mode.
// SDKv2 and Framework use the same SDK exchange provider for files and callbacks.

// InProcessOptions supplies authentication dependencies to one embedded provider.
// Callers own the token provider's lifetime and renewal. Tokens are never copied
// into the Terraform configuration or shared through process-wide settings.
type InProcessOptions struct {
	// OKEWorkloadIdentityTokenProvider supplies renewable tokens for this
	// provider instance only. With nil, provider configuration selects an
	// explicit token file or retains the default pod identity.
	OKEWorkloadIdentityTokenProvider auth.ServiceAccountTokenProvider
}

func firstInProcessOptions(options []InProcessOptions) InProcessOptions {
	if len(options) == 0 {
		return InProcessOptions{}
	}
	return options[0]
}

func (o InProcessOptions) validate(authType string) error {
	if o.OKEWorkloadIdentityTokenProvider != nil {
		value := reflect.ValueOf(o.OKEWorkloadIdentityTokenProvider)
		switch value.Kind() {
		case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
			if value.IsNil() {
				return fmt.Errorf("the custom OKE token provider must not be a typed nil")
			}
		}
	}
	if o.OKEWorkloadIdentityTokenProvider != nil && !strings.EqualFold(authType, globalvar.AuthOKEWorkloadIdentity) {
		return fmt.Errorf("a custom OKE token provider requires auth OKEWorkloadIdentity")
	}
	return nil
}

// withOKETokenPath selects one explicit token source for this configuration.
// CLI callers rotate the file; embedded callers may supply a Go callback.
func (o InProcessOptions) withOKETokenPath(authType, tokenPath string) (InProcessOptions, error) {
	if err := o.validate(authType); err != nil {
		return o, err
	}
	if tokenPath == "" {
		return o, nil
	}
	if !strings.EqualFold(authType, globalvar.AuthOKEWorkloadIdentity) {
		return o, fmt.Errorf("oke_workload_identity_token_path requires auth OKEWorkloadIdentity")
	}
	if o.OKEWorkloadIdentityTokenProvider != nil {
		return o, fmt.Errorf("configure either an OKE token callback or oke_workload_identity_token_path, not both")
	}
	if !filepath.IsAbs(tokenPath) {
		return o, fmt.Errorf("oke_workload_identity_token_path must be an absolute path")
	}
	o.OKEWorkloadIdentityTokenProvider = okeTokenFile{path: tokenPath}
	return o, nil
}

// Token supplier errors may include credentials. Do not expose them through SDK
// logs, Terraform diagnostics or Kubernetes events in the embedding host.
type safeServiceAccountTokenProvider struct {
	auth.ServiceAccountTokenProvider
}

func (p safeServiceAccountTokenProvider) ServiceAccountToken() (string, error) {
	token, err := p.ServiceAccountTokenProvider.ServiceAccountToken()
	if err != nil || strings.TrimSpace(token) == "" {
		return "", fmt.Errorf("cannot obtain the configured ServiceAccount token")
	}
	return token, nil
}

type okeTokenConfigurationProvider struct {
	auth.ConfigurationProviderWithClaimAccess
	region string
}

func (p okeTokenConfigurationProvider) Region() (string, error) {
	if p.region != "" {
		return p.region, nil
	}
	return p.ConfigurationProviderWithClaimAccess.Region()
}

func (p okeTokenConfigurationProvider) Refreshable() bool { return true }

// The SDK's exchange errors can contain remote response bodies. Keep those out
// of host diagnostics as well as errors from the Kubernetes token supplier.
func (p okeTokenConfigurationProvider) KeyID() (string, error) {
	value, err := p.ConfigurationProviderWithClaimAccess.KeyID()
	if err != nil {
		return "", fmt.Errorf("cannot obtain OCI credentials for the configured ServiceAccount")
	}
	return value, nil
}

func (p okeTokenConfigurationProvider) PrivateRSAKey() (*rsa.PrivateKey, error) {
	value, err := p.ConfigurationProviderWithClaimAccess.PrivateRSAKey()
	if err != nil {
		return nil, fmt.Errorf("cannot obtain the OCI signing key for the configured ServiceAccount")
	}
	return value, nil
}

func (p okeTokenConfigurationProvider) TenancyOCID() (string, error) {
	value, err := p.ConfigurationProviderWithClaimAccess.TenancyOCID()
	if err != nil {
		return "", fmt.Errorf("cannot obtain the OCI tenancy for the configured ServiceAccount")
	}
	return value, nil
}

func (p okeTokenConfigurationProvider) GetClaim(claim string) (any, error) {
	value, err := p.ConfigurationProviderWithClaimAccess.GetClaim(claim)
	if err != nil {
		return nil, fmt.Errorf("cannot obtain an OCI credential claim for the configured ServiceAccount")
	}
	return value, nil
}

func (o InProcessOptions) okeConfigurationProvider(region string) (auth.ConfigurationProviderWithClaimAccess, error) {
	if o.OKEWorkloadIdentityTokenProvider == nil {
		return newOKEWorkloadIdentityConfigurationProvider(region)
	}
	p, err := auth.OkeWorkloadIdentityConfigurationProviderWithServiceAccountTokenProvider(
		safeServiceAccountTokenProvider{o.OKEWorkloadIdentityTokenProvider})
	if err != nil {
		return nil, fmt.Errorf("cannot initialize OKE workload identity with the configured ServiceAccount token")
	}
	return okeTokenConfigurationProvider{ConfigurationProviderWithClaimAccess: p, region: region}, nil
}

type okeTokenFile struct{ path string }

// Reopen whenever the SDK requests a JWT so atomic replacement and projected-volume
// symlink rotation are observed. Do not retain a descriptor or the previous JWT.
func (p okeTokenFile) ServiceAccountToken() (string, error) {
	const maxTokenBytes = 128 * 1024
	info, err := os.Stat(p.path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxTokenBytes {
		return "", fmt.Errorf("cannot read the configured OKE ServiceAccount token file")
	}
	f, err := os.Open(p.path)
	if err != nil {
		return "", fmt.Errorf("cannot read the configured OKE ServiceAccount token file")
	}
	data, err := io.ReadAll(io.LimitReader(f, maxTokenBytes+1))
	closeErr := f.Close()
	if err != nil || closeErr != nil || len(data) > maxTokenBytes {
		return "", fmt.Errorf("cannot read the configured OKE ServiceAccount token file")
	}
	token := strings.TrimSpace(string(data))
	if token == "" {
		return "", fmt.Errorf("the configured OKE ServiceAccount token file is empty")
	}
	return token, nil
}
