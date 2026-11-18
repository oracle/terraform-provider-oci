// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package provider

import (
	"crypto/rsa"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/oracle/terraform-provider-oci/internal/globalvar"

	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"runtime"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	sdkMeta "github.com/hashicorp/terraform-plugin-sdk/v2/meta"

	oci_common "github.com/oracle/oci-go-sdk/v65/common"
	oci_common_auth "github.com/oracle/oci-go-sdk/v65/common/auth"

	"github.com/oracle/terraform-provider-oci/httpreplay"
	tf_client "github.com/oracle/terraform-provider-oci/internal/client"
	tf_resource "github.com/oracle/terraform-provider-oci/internal/tfresource"
	"github.com/oracle/terraform-provider-oci/internal/utils"
)

var descriptions map[string]string
var ApiKeyConfigAttributes = [5]string{globalvar.UserOcidAttrName, globalvar.FingerprintAttrName, globalvar.PrivateKeyAttrName, globalvar.PrivateKeyPathAttrName, globalvar.PrivateKeyPasswordAttrName}
var TerraformCLIVersion = globalvar.UnknownTerraformCLIVersion
var schemaMultiEnvDefaultFuncVar = schema.MultiEnvDefaultFunc
var AvoidWaitingForDeleteTarget bool

// creating an interface to aid in unit tests
type schemaResourceData interface {
	GetOkExists(string) (interface{}, bool)
}

// OboTokenProvider interface that wraps information about auth tokens so the sdk client can make calls
// on behalf of a different authorized user
type OboTokenProvider interface {
	OboToken() (string, error)
}

// EmptyOboTokenProvider always provides an empty obo token
type emptyOboTokenProvider struct{}

// OboToken provides the obo token
func (provider emptyOboTokenProvider) OboToken() (string, error) {
	return "", nil
}

type oboTokenProviderFromEnv struct{}

func (p oboTokenProviderFromEnv) OboToken() (string, error) {
	// priority token from path than token from environment
	if path := utils.GetEnvSettingWithBlankDefault(globalvar.OboTokenPath); path != "" {
		token, err := utils.GetTokenFromFile(path)
		if err != nil {
			return "", err
		}
		return token, nil
	}
	return utils.GetEnvSettingWithBlankDefault(globalvar.OboTokenAttrName), nil
}

func tfVarName(attrName string) string {
	return globalvar.TfEnvPrefix + attrName
}

func ociVarName(attrName string) string {
	return globalvar.OciEnvPrefix + strings.ToUpper(attrName)
}

func init() {
	descriptions = map[string]string{
		globalvar.AuthAttrName:                            fmt.Sprintf("(Optional) The type of auth to use. Options are %s. By default, '%s' will be used.", supportedAuthSettingsDescription(), globalvar.AuthAPIKeySetting),
		globalvar.TenancyOcidAttrName:                     fmt.Sprintf("(Optional) The tenancy OCID for a user. The tenancy OCID can be found at the bottom of user settings in the Oracle Cloud Infrastructure console. Required if auth is set to '%s', ignored otherwise.", globalvar.AuthAPIKeySetting),
		globalvar.UserOcidAttrName:                        fmt.Sprintf("(Optional) The user OCID. This can be found in user settings in the Oracle Cloud Infrastructure console. Required if auth is set to '%s', ignored otherwise.", globalvar.AuthAPIKeySetting),
		globalvar.FingerprintAttrName:                     fmt.Sprintf("(Optional) The fingerprint for the user's RSA key. This can be found in user settings in the Oracle Cloud Infrastructure console. Required if auth is set to '%s', ignored otherwise.", globalvar.AuthAPIKeySetting),
		globalvar.RegionAttrName:                          "(Required) The region for API connections (e.g. us-ashburn-1).",
		globalvar.OKEWorkloadIdentityTokenPathAttrName:    "(Optional) Absolute path to a renewable ServiceAccount JWT file for OKEWorkloadIdentity. The token producer must rotate this file before expiration.",
		globalvar.WorkloadIdentityTokenPathAttrName:       fmt.Sprintf("(Optional) Path to the projected Kubernetes service account token. Required if auth is set to '%s', ignored otherwise.", globalvar.AuthWorkloadIdentityFederation),
		globalvar.TokenExchangeDomainUrlAttrName:          fmt.Sprintf("(Optional) OCI IAM identity domain URL for token exchange. Required if auth is set to '%s', ignored otherwise.", globalvar.AuthWorkloadIdentityFederation),
		globalvar.TokenExchangeAuthAttrName:               fmt.Sprintf("(Optional) Authentication method for the token-exchange client. Valid values are '%s' and '%s'. Used only if auth is set to '%s'. Defaults to '%s'.", globalvar.WorkloadIdentityTokenExchangeAuthOAuthClient, globalvar.WorkloadIdentityTokenExchangeAuthInstancePrincipal, globalvar.AuthWorkloadIdentityFederation, globalvar.WorkloadIdentityTokenExchangeAuthOAuthClient),
		globalvar.TokenExchangeClientIdAttrName:           fmt.Sprintf("(Optional) Token-exchange client ID. Required when auth is set to '%s' and token_exchange_auth is '%s', ignored otherwise.", globalvar.AuthWorkloadIdentityFederation, globalvar.WorkloadIdentityTokenExchangeAuthOAuthClient),
		globalvar.TokenExchangeClientSecretAttrName:       fmt.Sprintf("(Optional) Token-exchange client secret. Required when auth is set to '%s' and token_exchange_auth is '%s', ignored otherwise.", globalvar.AuthWorkloadIdentityFederation, globalvar.WorkloadIdentityTokenExchangeAuthOAuthClient),
		globalvar.TokenExchangeRequestedTokenTypeAttrName: fmt.Sprintf("(Optional) Requested token type for token exchange. Required if auth is set to '%s', ignored otherwise.", globalvar.AuthWorkloadIdentityFederation),
		globalvar.TokenExchangeSubjectTokenTypeAttrName:   fmt.Sprintf("(Optional) Subject token type for the Kubernetes service account JWT. Required if auth is set to '%s', ignored otherwise.", globalvar.AuthWorkloadIdentityFederation),
		globalvar.TokenExchangeResourceTypeAttrName:       fmt.Sprintf("(Optional) Resource type used during token exchange. Required if auth is set to '%s', ignored otherwise.", globalvar.AuthWorkloadIdentityFederation),
		globalvar.TokenExchangeRpstExpAttrName:            fmt.Sprintf("(Optional) Requested RPST expiration for token exchange. Used only if auth is set to '%s'.", globalvar.AuthWorkloadIdentityFederation),
		globalvar.TokenExchangePublicKeyAttrName:          fmt.Sprintf("(Optional) Public key used by the token-exchange flow, where applicable. Used only if auth is set to '%s'.", globalvar.AuthWorkloadIdentityFederation),
		globalvar.PrivateKeyAttrName: "(Optional) A PEM formatted RSA private key for the user.\n" +
			fmt.Sprintf("A private_key or a private_key_path must be provided if auth is set to '%s', ignored otherwise.", globalvar.AuthAPIKeySetting),
		globalvar.PrivateKeyPathAttrName: "(Optional) The path to the user's PEM formatted private key.\n" +
			fmt.Sprintf("A private_key or a private_key_path must be provided if auth is set to '%s', ignored otherwise.", globalvar.AuthAPIKeySetting),
		globalvar.PrivateKeyPasswordAttrName: "(Optional) The password used to secure the private key.",
		globalvar.DisableAutoRetriesAttrName: "(Optional) Disable automatic retries for retriable errors.\n" +
			"Automatic retries were introduced to solve some eventual consistency problems but it also introduced performance issues on destroy operations.",
		globalvar.RetryDurationSecondsAttrName: "(Optional) The minimum duration (in seconds) to retry a resource operation in response to an error.\n" +
			"The actual retry duration may be longer due to jittering of retry operations. This value is ignored if the `disable_auto_retries` field is set to true.",
		globalvar.ConfigFileProfileAttrName:                   "(Optional) The profile name to be used from config file, if not set it will be DEFAULT.",
		globalvar.DefinedTagsToIgnore:                         "(Optional) List of defined tags keys that Terraform should ignore when planning creates and updates to the associated remote object",
		globalvar.RealmSpecificServiceEndpointTemplateEnabled: "(Optional) flags to enable realm specific service endpoint.",
		globalvar.DualStackEndpointEnabled:                    "(Optional) flags to enable Dual Stack endpoint.",
		globalvar.RetriesConfigFile:                           "(Optional) Config file which has the configuration for 4xx and 5xx retries in JSON format",
	}
}

func Provider() *schema.Provider {
	return newSDKv2Provider(false)
}

// NewSDKv2ProviderForInProcess returns a fresh SDKv2 provider whose
// configuration path does not mutate Terraform Provider OCI process globals.
// Consumers must use default values for options backed by process-global state.
func NewSDKv2ProviderForInProcess() *schema.Provider {
	return newSDKv2Provider(true)
}

// NewSDKv2ProviderForInProcessResources returns a fresh in-process SDKv2
// provider containing only the requested resource schemas and no data-source
// schemas.
func NewSDKv2ProviderForInProcessResources(resourceNames ...string) (*schema.Provider, error) {
	registerProviderAliases()
	resources, err := tf_resource.BuildResources(resourceNames...)
	if err != nil {
		return nil, err
	}
	return newSDKv2ProviderWithMaps(true, cloneSDKv2ResourceMap(resources), nil), nil
}

// NewSDKv2ProviderForInProcessConfiguration returns a fresh in-process SDKv2
// provider with provider configuration schema but without resource or
// data-source schemas.
func NewSDKv2ProviderForInProcessConfiguration() *schema.Provider {
	return newSDKv2ProviderWithMaps(true, nil, nil)
}

// NewSDKv2ProviderForInProcessConfigurationWithOptions constructs an isolated
// configuration-only provider with optional authentication dependencies.
func NewSDKv2ProviderForInProcessConfigurationWithOptions(options InProcessOptions) *schema.Provider {
	return newSDKv2ProviderWithMaps(true, nil, nil, options)
}

func newSDKv2Provider(inProcess bool) *schema.Provider {
	if inProcess {
		registerProviderAliases()
		return newSDKv2ProviderWithMaps(
			true,
			cloneSDKv2ResourceMap(tf_resource.BuildAllResources()),
			cloneSDKv2ResourceMap(tf_resource.BuildAllDatasources()),
		)
	}
	resources, dataSources := terraformCLISchemaMaps()
	return newSDKv2ProviderWithMaps(false, resources, dataSources)
}

func newSDKv2ProviderWithMaps(inProcess bool, resources, dataSources map[string]*schema.Resource, options ...InProcessOptions) *schema.Provider {
	p := &schema.Provider{
		DataSourcesMap: dataSources,
		Schema:         SchemaMap(),
		ResourcesMap:   resources,
	}
	p.ConfigureFunc = func(d *schema.ResourceData) (any, error) {
		return providerConfig(d, p.TerraformVersion, inProcess, options...)
	}
	return p
}

func SchemaMap() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		globalvar.AuthAttrName: {
			Type:         schema.TypeString,
			Optional:     true,
			Description:  descriptions[globalvar.AuthAttrName],
			DefaultFunc:  schema.MultiEnvDefaultFunc([]string{tfVarName(globalvar.AuthAttrName), ociVarName(globalvar.AuthAttrName)}, globalvar.AuthAPIKeySetting),
			ValidateFunc: validation.StringInSlice(supportedAuthSettings, true),
		},
		globalvar.TenancyOcidAttrName: {
			Type:        schema.TypeString,
			Optional:    true,
			Description: descriptions[globalvar.TenancyOcidAttrName],
			DefaultFunc: schema.MultiEnvDefaultFunc([]string{tfVarName(globalvar.TenancyOcidAttrName), ociVarName(globalvar.TenancyOcidAttrName)}, nil),
		},
		globalvar.UserOcidAttrName: {
			Type:        schema.TypeString,
			Optional:    true,
			Description: descriptions[globalvar.UserOcidAttrName],
			DefaultFunc: schema.MultiEnvDefaultFunc([]string{tfVarName(globalvar.UserOcidAttrName), ociVarName(globalvar.UserOcidAttrName)}, nil),
		},
		globalvar.FingerprintAttrName: {
			Type:        schema.TypeString,
			Optional:    true,
			Description: descriptions[globalvar.FingerprintAttrName],
			DefaultFunc: schema.MultiEnvDefaultFunc([]string{tfVarName(globalvar.FingerprintAttrName), ociVarName(globalvar.FingerprintAttrName)}, nil),
		},
		// Mostly used for testing. Don't put keys in your .tf files
		globalvar.PrivateKeyAttrName: {
			Type:        schema.TypeString,
			Optional:    true,
			Sensitive:   true,
			Description: descriptions[globalvar.PrivateKeyAttrName],
			DefaultFunc: schema.MultiEnvDefaultFunc([]string{tfVarName(globalvar.PrivateKeyAttrName), ociVarName(globalvar.PrivateKeyAttrName)}, nil),
		},
		globalvar.PrivateKeyPathAttrName: {
			Type:        schema.TypeString,
			Optional:    true,
			Description: descriptions[globalvar.PrivateKeyPathAttrName],
			DefaultFunc: schema.MultiEnvDefaultFunc([]string{tfVarName(globalvar.PrivateKeyPathAttrName), ociVarName(globalvar.PrivateKeyPathAttrName)}, ""),
		},
		globalvar.PrivateKeyPasswordAttrName: {
			Type:        schema.TypeString,
			Optional:    true,
			Sensitive:   true,
			Description: descriptions[globalvar.PrivateKeyPasswordAttrName],
			DefaultFunc: schema.MultiEnvDefaultFunc([]string{tfVarName(globalvar.PrivateKeyPasswordAttrName), ociVarName(globalvar.PrivateKeyPasswordAttrName)}, ""),
		},
		globalvar.RegionAttrName: {
			Type:        schema.TypeString,
			Optional:    true,
			Description: descriptions[globalvar.RegionAttrName],
			DefaultFunc: schema.MultiEnvDefaultFunc([]string{tfVarName(globalvar.RegionAttrName), ociVarName(globalvar.RegionAttrName)}, nil),
		},
		globalvar.OKEWorkloadIdentityTokenPathAttrName: {
			Type: schema.TypeString, Optional: true,
			Description: descriptions[globalvar.OKEWorkloadIdentityTokenPathAttrName],
		},
		globalvar.WorkloadIdentityTokenPathAttrName: {
			Type:        schema.TypeString,
			Optional:    true,
			Description: descriptions[globalvar.WorkloadIdentityTokenPathAttrName],
			DefaultFunc: schema.MultiEnvDefaultFunc([]string{tfVarName(globalvar.WorkloadIdentityTokenPathAttrName), ociVarName(globalvar.WorkloadIdentityTokenPathAttrName)}, nil),
		},
		globalvar.TokenExchangeDomainUrlAttrName: {
			Type:        schema.TypeString,
			Optional:    true,
			Description: descriptions[globalvar.TokenExchangeDomainUrlAttrName],
			DefaultFunc: schema.MultiEnvDefaultFunc([]string{tfVarName(globalvar.TokenExchangeDomainUrlAttrName), ociVarName(globalvar.TokenExchangeDomainUrlAttrName)}, nil),
		},
		globalvar.TokenExchangeAuthAttrName: {
			Type:         schema.TypeString,
			Optional:     true,
			Description:  descriptions[globalvar.TokenExchangeAuthAttrName],
			DefaultFunc:  schema.MultiEnvDefaultFunc([]string{tfVarName(globalvar.TokenExchangeAuthAttrName), ociVarName(globalvar.TokenExchangeAuthAttrName)}, globalvar.WorkloadIdentityTokenExchangeAuthOAuthClient),
			ValidateFunc: validation.StringInSlice(supportedTokenExchangeAuthSettings, true),
		},
		globalvar.TokenExchangeClientIdAttrName: {
			Type:        schema.TypeString,
			Optional:    true,
			Description: descriptions[globalvar.TokenExchangeClientIdAttrName],
			DefaultFunc: schema.MultiEnvDefaultFunc([]string{tfVarName(globalvar.TokenExchangeClientIdAttrName), ociVarName(globalvar.TokenExchangeClientIdAttrName)}, nil),
		},
		globalvar.TokenExchangeClientSecretAttrName: {
			Type:        schema.TypeString,
			Optional:    true,
			Sensitive:   true,
			Description: descriptions[globalvar.TokenExchangeClientSecretAttrName],
			DefaultFunc: schema.MultiEnvDefaultFunc([]string{tfVarName(globalvar.TokenExchangeClientSecretAttrName), ociVarName(globalvar.TokenExchangeClientSecretAttrName)}, nil),
		},
		globalvar.TokenExchangeRequestedTokenTypeAttrName: {
			Type:        schema.TypeString,
			Optional:    true,
			Description: descriptions[globalvar.TokenExchangeRequestedTokenTypeAttrName],
			DefaultFunc: schema.MultiEnvDefaultFunc([]string{tfVarName(globalvar.TokenExchangeRequestedTokenTypeAttrName), ociVarName(globalvar.TokenExchangeRequestedTokenTypeAttrName)}, nil),
		},
		globalvar.TokenExchangeSubjectTokenTypeAttrName: {
			Type:        schema.TypeString,
			Optional:    true,
			Description: descriptions[globalvar.TokenExchangeSubjectTokenTypeAttrName],
			DefaultFunc: schema.MultiEnvDefaultFunc([]string{tfVarName(globalvar.TokenExchangeSubjectTokenTypeAttrName), ociVarName(globalvar.TokenExchangeSubjectTokenTypeAttrName)}, globalvar.WorkloadIdentityTokenExchangeSubjectTokenTypeDefault),
		},
		globalvar.TokenExchangeResourceTypeAttrName: {
			Type:        schema.TypeString,
			Optional:    true,
			Description: descriptions[globalvar.TokenExchangeResourceTypeAttrName],
			DefaultFunc: schema.MultiEnvDefaultFunc([]string{tfVarName(globalvar.TokenExchangeResourceTypeAttrName), ociVarName(globalvar.TokenExchangeResourceTypeAttrName)}, nil),
		},
		globalvar.TokenExchangeRpstExpAttrName: {
			Type:        schema.TypeString,
			Optional:    true,
			Description: descriptions[globalvar.TokenExchangeRpstExpAttrName],
			DefaultFunc: schema.MultiEnvDefaultFunc([]string{tfVarName(globalvar.TokenExchangeRpstExpAttrName), ociVarName(globalvar.TokenExchangeRpstExpAttrName)}, nil),
		},
		globalvar.TokenExchangePublicKeyAttrName: {
			Type:        schema.TypeString,
			Optional:    true,
			Description: descriptions[globalvar.TokenExchangePublicKeyAttrName],
			DefaultFunc: schema.MultiEnvDefaultFunc([]string{tfVarName(globalvar.TokenExchangePublicKeyAttrName), ociVarName(globalvar.TokenExchangePublicKeyAttrName)}, nil),
		},
		globalvar.DisableAutoRetriesAttrName: {
			Type:        schema.TypeBool,
			Optional:    true,
			Default:     false,
			Description: descriptions[globalvar.DisableAutoRetriesAttrName],
			DefaultFunc: schema.MultiEnvDefaultFunc([]string{tfVarName(globalvar.DisableAutoRetriesAttrName), ociVarName(globalvar.DisableAutoRetriesAttrName)}, nil),
		},
		globalvar.RetryDurationSecondsAttrName: {
			Type:        schema.TypeInt,
			Optional:    true,
			Description: descriptions[globalvar.RetryDurationSecondsAttrName],
			DefaultFunc: schema.MultiEnvDefaultFunc([]string{tfVarName(globalvar.RetryDurationSecondsAttrName), ociVarName(globalvar.RetryDurationSecondsAttrName)}, nil),
		},
		globalvar.ConfigFileProfileAttrName: {
			Type:        schema.TypeString,
			Optional:    true,
			Description: descriptions[globalvar.ConfigFileProfileAttrName],
			DefaultFunc: schema.MultiEnvDefaultFunc([]string{tfVarName(globalvar.ConfigFileProfileAttrName), ociVarName(globalvar.ConfigFileProfileAttrName)}, nil),
		},
		globalvar.DefinedTagsToIgnore: {
			Type:        schema.TypeList,
			Optional:    true,
			Elem:        &schema.Schema{Type: schema.TypeString},
			Description: descriptions[globalvar.DefinedTagsToIgnore],
			MaxItems:    100,
		},
		globalvar.RealmSpecificServiceEndpointTemplateEnabled: {
			Type:        schema.TypeBool,
			Optional:    true,
			Description: descriptions[globalvar.RealmSpecificServiceEndpointTemplateEnabled],
		},
		// test_time_maintenance_reboot_due is used in few acceptance tests to simulate some scenario
		globalvar.TestTimeMaintenanceRebootDue: {
			Type:     schema.TypeString,
			Optional: true,
		},
		globalvar.DualStackEndpointEnabled: {
			Type:        schema.TypeBool,
			Optional:    true,
			Description: descriptions[globalvar.DualStackEndpointEnabled],
		},
		globalvar.RetriesConfigFile: {
			Type:        schema.TypeString,
			Optional:    true,
			Description: descriptions[globalvar.RetriesConfigFile],
		},
	}
}

// DataSourcesMap returns all data sources registered for the Terraform CLI.
func DataSourcesMap() map[string]*schema.Resource {
	return terraformCLIDataSourceSchemas()
}

// ResourcesMap returns all resources registered for the Terraform CLI.
func ResourcesMap() map[string]*schema.Resource {
	return terraformCLIResourceSchemas()
}

func ProviderConfig(d *schema.ResourceData) (interface{}, error) {
	return providerConfig(d, TerraformCLIVersion, false)
}

func providerConfig(d *schema.ResourceData, terraformVersion string, inProcess bool, options ...InProcessOptions) (any, error) {
	if inProcess {
		if err := validateInProcessProviderConfig(d); err != nil {
			return nil, err
		}
	} else if err := setSDKv2TerraformCLIProcessGlobals(d); err != nil {
		return nil, err
	}
	sdkClientCapacity := len(tf_client.OracleClientRegistrationsVar.RegisteredClients)
	if inProcess {
		// In-process clients are initialized lazily; reserve space only as used.
		sdkClientCapacity = 0
	}
	clients := &tf_client.OracleClients{
		SdkClientMap:  make(map[string]interface{}, sdkClientCapacity),
		Configuration: make(map[string]string),
	}

	sdkConfigProvider, err := getSdkConfigProvider(d, clients, inProcess, options...)
	if err != nil {
		return nil, err
	}

	httpClient := BuildHttpClient()

	configureClient, err := buildConfigureClientFn(sdkConfigProvider, httpClient, terraformVersion)
	if err != nil {
		return nil, err
	}

	createSDKClients := tf_client.CreateSDKClients
	if inProcess {
		createSDKClients = tf_client.CreateSDKClientsLazy
	}
	err = createSDKClients(clients, sdkConfigProvider, configureClient)
	if err != nil {
		return nil, err
	}
	setAvoidWaitingForDeleteTargetFromEnv(inProcess)

	return clients, nil
}

// setSDKv2TerraformCLIProcessGlobals preserves the legacy Terraform CLI
// configuration path. These settings remain process-global and must not be
// applied when multiple provider instances are embedded in the same process.
func setSDKv2TerraformCLIProcessGlobals(d *schema.ResourceData) error {
	tf_resource.DefinedTagsToSuppress = IgnoreDefinedTags(d)
	tf_resource.RealmSpecificServiceEndpointTemplateEnabled = realmSpecificServiceEndpointTemplateEnabled(d)
	tf_resource.DualStackEndpointTemplateEnabled = dualStackEndpointEnabled(d)

	if d.Get(globalvar.DisableAutoRetriesAttrName).(bool) {
		tf_resource.ShortRetryTime = 0
		tf_resource.LongRetryTime = 0
	} else if retryDurationSeconds, exists := d.GetOkExists(globalvar.RetryDurationSecondsAttrName); exists {
		val := time.Duration(retryDurationSeconds.(int)) * time.Second
		if retryDurationSeconds.(int) < 0 {
			// Retry for maximum amount of time, if a negative value was specified
			val = time.Duration(globalvar.MaxInt64)
		}
		tf_resource.ConfiguredRetryDuration = &val
	}

	if retriesConfigFile, exists := d.GetOkExists(globalvar.RetriesConfigFile); exists {
		if err := tf_resource.SetRetriesConfig(retriesConfigFile.(string)); err != nil {
			return err
		}
	}

	return nil
}

func setAvoidWaitingForDeleteTargetFromEnv(inProcess bool) {
	if inProcess {
		return
	}
	AvoidWaitingForDeleteTarget, _ = strconv.ParseBool(utils.GetEnvSettingWithDefault("avoid_waiting_for_delete_target", "false"))
}

func validateInProcessProviderConfig(d *schema.ResourceData) error {
	unsupported := make([]string, 0, 6)
	if len(IgnoreDefinedTags(d)) != 0 {
		unsupported = append(unsupported, globalvar.DefinedTagsToIgnore)
	}
	if realmSpecificServiceEndpointTemplateEnabled(d) != "" {
		unsupported = append(unsupported, globalvar.RealmSpecificServiceEndpointTemplateEnabled)
	}
	if dualStackEndpointEnabled(d) != "" {
		unsupported = append(unsupported, globalvar.DualStackEndpointEnabled)
	}
	if d.Get(globalvar.DisableAutoRetriesAttrName).(bool) {
		unsupported = append(unsupported, globalvar.DisableAutoRetriesAttrName)
	}
	if value, exists := d.GetOkExists(globalvar.RetryDurationSecondsAttrName); exists && value.(int) != 0 {
		unsupported = append(unsupported, globalvar.RetryDurationSecondsAttrName)
	}
	if value, exists := d.GetOkExists(globalvar.RetriesConfigFile); exists && value.(string) != "" {
		unsupported = append(unsupported, globalvar.RetriesConfigFile)
	}
	if len(unsupported) != 0 {
		return fmt.Errorf("provider-global option(s) are not supported for in-process use: %s", strings.Join(unsupported, ", "))
	}
	return nil
}

func GetSdkConfigProvider(d *schema.ResourceData, clients *tf_client.OracleClients) (oci_common.ConfigurationProvider, error) {
	return getSdkConfigProvider(d, clients, false)
}

func getSdkConfigProvider(d *schema.ResourceData, clients *tf_client.OracleClients, inProcess bool, options ...InProcessOptions) (oci_common.ConfigurationProvider, error) {

	auth := strings.ToLower(d.Get(globalvar.AuthAttrName).(string))
	profile := d.Get(globalvar.ConfigFileProfileAttrName).(string)
	clients.Configuration[globalvar.AuthAttrName] = auth

	configProviders, err := getConfigProvidersForMode(d, auth, inProcess, options...)
	if err != nil {
		return nil, err
	}
	resourceDataConfigProvider := ResourceDataConfigProvider{d}
	if region, error := resourceDataConfigProvider.Region(); error == nil {
		clients.Configuration["region"] = region
	}
	if firstInProcessOptions(options).OKEWorkloadIdentityTokenProvider != nil || getStringFromResourceData(d, globalvar.OKEWorkloadIdentityTokenPathAttrName) != "" {
		// Explicit tenant identity must never fall back to config-file or
		// environment credentials if its token exchange fails.
		return configProviders[0], nil
	}

	//In GoSDK, the first step is to check if AuthType exists,
	//for composite provider, we only check the first provider in the list for the AuthType.
	//Then SDK will based on the AuthType to Create the actual provider if it's a valid value.
	//If not, then SDK will base on the order in the composite provider list to check for necessary info (tenancyid, userID, fingerprint, region, keyID).
	configProviders = append(configProviders, resourceDataConfigProvider)
	if inProcess && usesInProcessFileConfiguration(auth) {
		fileProviders, err := inProcessFileConfigurationProviders(profile)
		if err != nil && profile != "" {
			return nil, err
		}
		configProviders = append(configProviders, fileProviders...)
	} else if profile == "" {
		configProviders = append(configProviders, oci_common.DefaultConfigProvider())
	} else {
		defaultPath := path.Join(utils.GetHomeFolder(), globalvar.DefaultConfigDirName, globalvar.DefaultConfigFileName)
		err := utils.CheckProfile(profile, defaultPath)
		if err != nil {
			return nil, err
		}
		configProviders = append(configProviders, oci_common.CustomProfileConfigProvider(defaultPath, profile))
	}
	sdkConfigProvider, err := oci_common.ComposingConfigurationProvider(configProviders)
	if err != nil {
		return nil, err
	}

	return sdkConfigProvider, nil
}

func getConfigProviders(d *schema.ResourceData, auth string) ([]oci_common.ConfigurationProvider, error) {
	return getConfigProvidersForMode(d, auth, false)
}

// SDKv2 string accessors collapse unknown configuration to an empty string.
// Check protocol values first so an unresolved file cannot select pod identity.
func okeTokenPathFromResourceData(d *schema.ResourceData) (string, error) {
	raw := d.GetRawConfig()
	if raw != cty.NilVal && !raw.IsNull() && raw.Type().HasAttribute(globalvar.OKEWorkloadIdentityTokenPathAttrName) {
		if !raw.GetAttr(globalvar.OKEWorkloadIdentityTokenPathAttrName).IsKnown() {
			return "", fmt.Errorf("oke_workload_identity_token_path must be known before configuring the OCI provider")
		}
	}
	return getStringFromResourceData(d, globalvar.OKEWorkloadIdentityTokenPathAttrName), nil
}

func getConfigProvidersForMode(d *schema.ResourceData, auth string, inProcess bool, options ...InProcessOptions) ([]oci_common.ConfigurationProvider, error) {
	tokenPath, err := okeTokenPathFromResourceData(d)
	if err != nil {
		return nil, err
	}
	optionsForInstance, err := firstInProcessOptions(options).withOKETokenPath(auth, tokenPath)
	if err != nil {
		return nil, err
	}
	var configProviders []oci_common.ConfigurationProvider

	switch auth {
	case strings.ToLower(globalvar.AuthAPIKeySetting):
		// No additional config providers needed
	case strings.ToLower(globalvar.AuthInstancePrincipalSetting):
		_, ok := utils.CheckIncompatibleAttrsForApiKeyAuth(d, ApiKeyConfigAttributes)
		if !ok {
			log.Printf("[DEBUG] Ignoring all user credentials for %v authentication", auth)
		}

		region, ok := d.GetOk(globalvar.RegionAttrName)
		if !ok {
			return nil, fmt.Errorf("can not get %s from Terraform configuration (InstancePrincipal)", globalvar.RegionAttrName)
		}

		cfg, err := instancePrincipalConfigurationProviderForRegion(region.(string))
		if err != nil {
			return nil, err
		}
		log.Printf("[DEBUG] Configuration provided by: %s", cfg)

		configProviders = append(configProviders, cfg)
	case strings.ToLower(globalvar.AuthInstancePrincipalWithCertsSetting):
		_, ok := utils.CheckIncompatibleAttrsForApiKeyAuth(d, ApiKeyConfigAttributes)
		if !ok {
			log.Printf("[DEBUG] Ignoring all user credentials for %v authentication", auth)
		}

		region, ok := d.GetOkExists(globalvar.RegionAttrName)
		if !ok {
			return nil, fmt.Errorf("can not get %s from Terraform configuration (InstancePrincipalWithCerts)", globalvar.RegionAttrName)
		}

		defaultCertsDir, err := os.Getwd()
		if err != nil {
			return nil, fmt.Errorf("can not get working directory for current os platform")
		}

		certsDir := filepath.Clean(utils.GetEnvSettingWithDefault("test_certificates_location", defaultCertsDir))
		leafCertificateBytes, err := utils.GetCertificateFileBytes(filepath.Join(certsDir, "ip_cert.pem"))
		if err != nil {
			return nil, fmt.Errorf("can not read leaf certificate from %s", filepath.Join(certsDir, "ip_cert.pem"))
		}

		leafPrivateKeyBytes, err := utils.GetCertificateFileBytes(filepath.Join(certsDir, "ip_key.pem"))
		if err != nil {
			return nil, fmt.Errorf("can not read leaf private key from %s", filepath.Join(certsDir, "ip_key.pem"))
		}

		leafPassphraseBytes := []byte{}
		if _, err := os.Stat(certsDir + "/leaf_passphrase"); !os.IsNotExist(err) {
			leafPassphraseBytes, err = utils.GetCertificateFileBytes(filepath.Join(certsDir + "leaf_passphrase"))
			if err != nil {
				return nil, fmt.Errorf("can not read leafPassphraseBytes from %s", filepath.Join(certsDir+"leaf_passphrase"))
			}
		}

		intermediateCertificateBytes, err := utils.GetCertificateFileBytes(filepath.Join(certsDir, "intermediate.pem"))
		if err != nil {
			return nil, fmt.Errorf("can not read intermediate certificate from %s", filepath.Join(certsDir, "intermediate.pem"))
		}

		intermediateCertificatesBytes := [][]byte{
			intermediateCertificateBytes,
		}

		cfg, err := oci_common_auth.InstancePrincipalConfigurationWithCerts(oci_common.StringToRegion(region.(string)), leafCertificateBytes, leafPassphraseBytes, leafPrivateKeyBytes, intermediateCertificatesBytes)
		if err != nil {
			return nil, err
		}
		log.Printf("[DEBUG] Configuration provided by: %s", cfg)

		configProviders = append(configProviders, cfg)
	case strings.ToLower(globalvar.AuthSecurityToken):
		region, ok := d.GetOk(globalvar.RegionAttrName)
		if !ok {
			return nil, fmt.Errorf("can not get %s from Terraform configuration (SecurityToken)", globalvar.RegionAttrName)
		}
		// if region is part of the provider block make sure it is part of the final configuration too, and overwrites the region in the profile. +
		regionProvider := oci_common.NewRawConfigurationProvider("", "", region.(string), "", "", nil)
		configProviders = append(configProviders, regionProvider)

		profile, ok := d.GetOk(globalvar.ConfigFileProfileAttrName)
		if !ok {
			return nil, fmt.Errorf("missing profile in provider block %v", globalvar.ConfigFileProfileAttrName)
		}
		privateKeyPassword := d.Get(globalvar.PrivateKeyPasswordAttrName)
		privateKeyPasswordString := privateKeyPassword.(string)
		profileString := profile.(string)
		defaultPath := path.Join(utils.GetHomeFolder(), globalvar.DefaultConfigDirName, globalvar.DefaultConfigFileName)
		if err := utils.CheckProfile(profileString, defaultPath); err != nil {
			return nil, err
		}
		var securityTokenBasedAuthConfigProvider oci_common.ConfigurationProvider
		var err error
		if inProcess {
			securityTokenBasedAuthConfigProvider, err = loadSessionTokenCredentialSnapshot(defaultPath, profileString, privateKeyPasswordString)
		} else {
			securityTokenBasedAuthConfigProvider, err = oci_common.ConfigurationProviderForSessionTokenWithProfile(defaultPath, profileString, privateKeyPasswordString)
		}
		if err != nil {
			return nil, fmt.Errorf("could not create security token based auth config provider: %w", err)
		}
		configProviders = append(configProviders, securityTokenBasedAuthConfigProvider)
	case strings.ToLower(globalvar.ResourcePrincipal):
		var err error
		var resourcePrincipalAuthConfigProvider oci_common_auth.ConfigurationProviderWithClaimAccess
		region, ok := d.GetOk(globalvar.RegionAttrName)
		if !ok {
			log.Printf("did not get %s from Terraform configuration (ResourcePrincipal), falling back to environment variable", globalvar.RegionAttrName)
			resourcePrincipalAuthConfigProvider, err = oci_common_auth.ResourcePrincipalConfigurationProvider()
		} else {
			resourcePrincipalAuthConfigProvider, err = oci_common_auth.ResourcePrincipalConfigurationProviderForRegion(oci_common.StringToRegion(region.(string)))
		}
		if err != nil {
			return nil, err
		}
		configProviders = append(configProviders, resourcePrincipalAuthConfigProvider)
	case strings.ToLower(globalvar.AuthOKEWorkloadIdentity):
		okeWorkloadIdentityConfigProvider, err := optionsForInstance.okeConfigurationProvider(getStringFromResourceData(d, globalvar.RegionAttrName))
		if err != nil {
			return nil, fmt.Errorf("can not get oke workload indentity based auth config provider: %w", err)
		}
		configProviders = append(configProviders, okeWorkloadIdentityConfigProvider)
	case strings.ToLower(globalvar.AuthWorkloadIdentityFederation):
		workloadIdentityFederationConfigProvider, err := newWorkloadIdentityFederationConfigurationProvider(workloadIdentityFederationConfigFromResourceData(d))
		if err != nil {
			return nil, err
		}
		configProviders = append(configProviders, workloadIdentityFederationConfigProvider)
	default:
		return nil, fmt.Errorf("auth must be one of %s", supportedAuthSettingsDescription())
	}

	return configProviders, nil
}

type ResourceDataConfigProvider struct {
	D *schema.ResourceData
}

// TODO: The error messages returned by following methods get swallowed up by the ComposingConfigurationProvider,
// since it only checks whether an error exists or not.
// The ComposingConfigurationProvider in SDK should log the errors as debug statements instead.

func (p ResourceDataConfigProvider) AuthType() (oci_common.AuthConfig, error) {
	return oci_common.AuthConfig{
			AuthType:         oci_common.UnknownAuthenticationType,
			IsFromConfigFile: false,
			OboToken:         nil,
		},
		fmt.Errorf("unsupported, keep the interface")
}

func (p ResourceDataConfigProvider) TenancyOCID() (string, error) {
	if boatTenancyOCID := utils.GetEnvSettingWithBlankDefault(globalvar.BoatTenancyOcidAttrName); boatTenancyOCID != "" {
		return boatTenancyOCID, nil
	}
	if tenancyOCID, ok := p.D.GetOkExists(globalvar.TenancyOcidAttrName); ok {
		return tenancyOCID.(string), nil
	}
	return "", fmt.Errorf("can not get %s from Terraform configuration", globalvar.TenancyOcidAttrName)
}

func (p ResourceDataConfigProvider) UserOCID() (string, error) {
	if userOCID, ok := p.D.GetOkExists(globalvar.UserOcidAttrName); ok {
		return userOCID.(string), nil
	}
	return "", fmt.Errorf("can not get %s from Terraform configuration", globalvar.UserOcidAttrName)
}

func (p ResourceDataConfigProvider) KeyFingerprint() (string, error) {
	if fingerprint, ok := p.D.GetOkExists(globalvar.FingerprintAttrName); ok {
		return fingerprint.(string), nil
	}
	return "", fmt.Errorf("can not get %s from Terraform configuration", globalvar.FingerprintAttrName)
}

func (p ResourceDataConfigProvider) Region() (string, error) {
	if region, ok := p.D.GetOkExists(globalvar.RegionAttrName); ok {
		return region.(string), nil
	}
	return "", fmt.Errorf("can not get %s from Terraform configuration", globalvar.RegionAttrName)
}

func IgnoreDefinedTags(d schemaResourceData) []string {
	if ignoreTags, ok := d.GetOkExists(globalvar.DefinedTagsToIgnore); ok {
		var tags []string
		for _, item := range ignoreTags.([]interface{}) {
			tags = append(tags, item.(string))
		}
		return tags
	}
	return nil
}
func dualStackEndpointEnabled(d schemaResourceData) string {
	if flag, ok := d.GetOkExists(globalvar.DualStackEndpointEnabled); ok {
		return strconv.FormatBool(flag.(bool))
	}
	return ""
}

func realmSpecificServiceEndpointTemplateEnabled(d schemaResourceData) string {
	if flag, ok := d.GetOkExists(globalvar.RealmSpecificServiceEndpointTemplateEnabled); ok {
		return strconv.FormatBool(flag.(bool))
	}
	return ""
}

func (p ResourceDataConfigProvider) KeyID() (string, error) {
	tenancy, err := p.TenancyOCID()
	if err != nil {
		return "", err
	}

	user, err := p.UserOCID()
	if err != nil {
		return "", err
	}

	fingerprint, err := p.KeyFingerprint()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s/%s/%s", tenancy, user, fingerprint), nil
}

func (p ResourceDataConfigProvider) PrivateRSAKey() (key *rsa.PrivateKey, err error) {
	password := ""
	if privateKeyPassword, hasPrivateKeyPassword := p.D.GetOkExists(globalvar.PrivateKeyPasswordAttrName); hasPrivateKeyPassword {
		password = privateKeyPassword.(string)
	}

	if privateKey, hasPrivateKey := p.D.GetOk(globalvar.PrivateKeyAttrName); hasPrivateKey {
		keyData := privateKey.(string)
		keyData = strings.ReplaceAll(keyData, "\\n", "\n") // Ensure \n is replaced by actual newlines
		return oci_common.PrivateKeyFromBytesWithPassword([]byte(keyData), []byte(password))
	}

	if privateKeyPath, hasPrivateKeyPath := p.D.GetOkExists(globalvar.PrivateKeyPathAttrName); hasPrivateKeyPath {
		resolvedPath := utils.ExpandPath(privateKeyPath.(string))
		pemFileContent, readFileErr := ioutil.ReadFile(resolvedPath)

		if readFileErr != nil {
			return nil, fmt.Errorf("can not read private key from: '%s', Error: %q", privateKeyPath, readFileErr)
		}
		return oci_common.PrivateKeyFromBytes(pemFileContent, &password)
	}

	return nil, fmt.Errorf("can not get private_key or private_key_path from Terraform configuration")
}

var instancePrincipalConfigurationProviderForRegion = defaultInstancePrincipalConfigurationProviderForRegion

func defaultInstancePrincipalConfigurationProviderForRegion(region string) (oci_common.ConfigurationProvider, error) {
	return oci_common_auth.InstancePrincipalConfigurationForRegionWithCustomClient(oci_common.StringToRegion(region), instancePrincipalAuthClientModifier)
}

// Used to modify InstancePrincipal auth clients so that `accept_local_certs` is honored for auth clients as well.
// These clients are created implicitly by the SDK and are not modified by BuildConfigureClientFn.
func instancePrincipalAuthClientModifier(client oci_common.HTTPRequestDispatcher) (oci_common.HTTPRequestDispatcher, error) {
	if acceptLocalCerts := utils.GetEnvSettingWithBlankDefault(globalvar.AcceptLocalCerts); acceptLocalCerts != "" {
		if bool, err := strconv.ParseBool(acceptLocalCerts); err == nil {
			modifiedClient := BuildHttpClient()
			modifiedClient.Transport.(*http.Transport).TLSClientConfig.InsecureSkipVerify = bool
			return modifiedClient, nil
		}
	}
	return client, nil
}

func BuildHttpClient() (httpClient *http.Client) {
	httpClient = &http.Client{
		Timeout: getFromEnvVar(globalvar.HTTPRequestTimeOut, globalvar.DefaultRequestTimeout),
		Transport: &http.Transport{
			DialContext: (&net.Dialer{
				Timeout: getFromEnvVar(globalvar.DialContextConnectionTimeout, globalvar.DefaultConnectionTimeout),
			}).DialContext,
			TLSHandshakeTimeout: getFromEnvVar(globalvar.TLSHandshakeTimeout, globalvar.DefaultTLSHandshakeTimeout),
			TLSClientConfig:     &tls.Config{MinVersion: tls.VersionTLS12},
			Proxy:               http.ProxyFromEnvironment,
		},
	}
	return
}
func getFromEnvVar(varName string, defaultValue time.Duration) time.Duration {
	valueStr := utils.GetEnvSettingWithDefault(varName, fmt.Sprint(defaultValue))
	duration, err := time.ParseDuration(valueStr)
	if err != nil {
		utils.Debugf("ERROR while parsing env variable %s value: %v", varName, err)
		return defaultValue
	}
	return duration
}
func UserAgentFromEnv() string {

	userAgentFromEnv, err := schemaMultiEnvDefaultFuncVar([]string{globalvar.UserAgentProviderNameEnv, globalvar.UserAgentSDKNameEnv, globalvar.UserAgentTerraformNameEnv}, globalvar.DefaultUserAgentProviderName)()

	if err != nil {
		log.Printf("[ERROR] Error while fetching user agent from env var: %v", err)
		return globalvar.DefaultUserAgentProviderName
	}
	return userAgentFromEnv.(string)
}

func BuildConfigureClientFn(configProvider oci_common.ConfigurationProvider, httpClient *http.Client) (tf_client.ConfigureClient, error) {
	return buildConfigureClientFn(configProvider, httpClient, TerraformCLIVersion)
}

func buildConfigureClientFn(configProvider oci_common.ConfigurationProvider, httpClient *http.Client, terraformVersion string) (tf_client.ConfigureClient, error) {
	userAgentProviderName := UserAgentFromEnv()
	userAgent := fmt.Sprintf(globalvar.UserAgentFormatter, oci_common.Version(), runtime.Version(), runtime.GOOS, runtime.GOARCH, sdkMeta.SDKVersionString(), terraformVersion, userAgentProviderName, globalvar.Version)

	useOboToken, err := strconv.ParseBool(utils.GetEnvSettingWithDefault("use_obo_token", "false"))
	if err != nil {
		return nil, err
	}

	simulateDb, _ := strconv.ParseBool(utils.GetEnvSettingWithDefault("simulate_db", "false"))

	simulateDbForDbSystemUpgrade, _ := strconv.ParseBool(utils.GetEnvSettingWithDefault("simulate_db_db_system_upgrade", "false"))

	OpcDryRun, _ := strconv.ParseBool(utils.GetEnvSettingWithDefault("opc_dry_run", "false"))

	if err := prepareHTTPClient(httpClient); err != nil {
		return nil, err
	}

	requestSigner := oci_common.DefaultRequestSigner(configProvider)
	var oboTokenProvider OboTokenProvider
	oboTokenProvider = emptyOboTokenProvider{}
	if useOboToken {
		// Add Obo token to the default list and Update the signer
		httpHeadersToSign := append(oci_common.DefaultGenericHeaders(), globalvar.RequestHeaderOpcOboToken)
		requestSigner = oci_common.RequestSigner(configProvider, httpHeadersToSign, oci_common.DefaultBodyHeaders())
		oboTokenProvider = oboTokenProviderFromEnv{}
	}

	configureClientFn := func(client *oci_common.BaseClient) error {
		client.HTTPClient = httpClient
		client.UserAgent = userAgent
		client.Signer = requestSigner
		client.Interceptor = func(r *http.Request) error {
			if oboToken, err := oboTokenProvider.OboToken(); err == nil && oboToken != "" {
				r.Header.Set(globalvar.RequestHeaderOpcOboToken, oboToken)
			}

			if simulateDb {
				if r.Method == http.MethodPost && (strings.Contains(r.URL.Path, "/dbSystems") ||
					strings.Contains(r.URL.Path, "/autonomousData") ||
					strings.Contains(r.URL.Path, "/dataGuardAssociations") ||
					strings.Contains(r.URL.Path, "/autonomousExadata") ||
					strings.Contains(r.URL.Path, "/autonomousContainer") ||
					strings.Contains(r.URL.Path, "/backupDestinations") ||
					strings.Contains(r.URL.Path, "/exadataInfrastructures") ||
					strings.Contains(r.URL.Path, "/vmClusters") ||
					strings.Contains(r.URL.Path, "/cloudExadataInfrastructures") ||
					strings.Contains(r.URL.Path, "/cloudVmClusters") ||
					strings.Contains(r.URL.Path, "/exascaleDbStorageVaults") ||
					strings.Contains(r.URL.Path, "/exadbVmClusters") ||
					strings.Contains(r.URL.Path, "/autonomousVmClusters") ||
					strings.Contains(r.URL.Path, "/externalnoncontainerdatabases") ||
					strings.Contains(r.URL.Path, "/externalcontainerdatabases") ||
					strings.Contains(r.URL.Path, "/externalpluggabledatabases") ||
					strings.Contains(r.URL.Path, "/externaldatabaseconnectors")) {
					r.Header.Set(globalvar.RequestHeaderOpcHostSerial, "FAKEHOSTSERIAL")
				}
			}

			if OpcDryRun {
				if r.Method == http.MethodPost || r.Method == http.MethodPut && (strings.Contains(r.URL.Path, "/dbSystems")) {
					r.Header.Set(globalvar.RequestHeaderOpcDryRun, "true")
				}
			}

			if strings.Contains(r.URL.Path, "/reachableIp") {
				log.Printf("[DEBUG] Setting JOB_ID for Terraformer: %v ", os.Getenv("JOB_ID"))
				r.Header.Set(globalvar.JobOCID, os.Getenv("JOB_ID"))
			}

			if simulateDbForDbSystemUpgrade {
				if r.Method == http.MethodPost && (strings.Contains(r.URL.Path, "/dbSystems")) {
					r.Header.Set(globalvar.RequestHeaderOpcHostSerial, "FAKEHOSTSERIALFAKEOL6")
				}
			}

			return nil
		}
		if err := tf_client.SetDualStackEndpointEnabled(client); err != nil {
			return err
		}

		domainNameOverride := utils.GetEnvSettingWithBlankDefault(globalvar.DomainNameOverrideEnv)

		//Example host:https://auth.us-ashburn-1.oraclecloud.com Example DomainOverride value: oraclecloudmars35.com
		//Output Host after Override should be: https://auth.us-ashburn-1.oraclecloudmars35.com
		if domainNameOverride != "" && !strings.HasSuffix(client.Host, domainNameOverride) {
			hasCorrectDomainName := utils.GetEnvSettingWithBlankDefault(globalvar.HasCorrectDomainNameEnv)
			if hasCorrectDomainName == "" || !strings.HasSuffix(client.Host, hasCorrectDomainName) {
				region, _ := configProvider.Region()
				currentRealmDomain := oci_common.StringToRegion(region).SecondLevelDomain()
				if currentRealmDomain != "" && strings.HasSuffix(client.Host, currentRealmDomain) {
					client.Host = strings.TrimSuffix(client.Host, currentRealmDomain) + domainNameOverride
				}
			}
		}

		return nil
	}

	return configureClientFn, nil
}

// prepareHTTPClient applies provider-wide transport settings before the client
// is shared by eager and lazy SDK clients. A tls.Config must not be modified
// after it has been used for a TLS connection.
func prepareHTTPClient(httpClient *http.Client) error {
	if customCertLoc := utils.GetEnvSettingWithBlankDefault(globalvar.CustomCertLocationEnv); customCertLoc != "" {
		cert, err := ioutil.ReadFile(customCertLoc)
		if err != nil {
			return err
		}
		pool := x509.NewCertPool()
		if ok := pool.AppendCertsFromPEM(cert); !ok {
			return fmt.Errorf("failed to append custom cert to the pool")
		}
		tlsConfig, err := httpClientTLSConfig(httpClient)
		if err != nil {
			return err
		}
		tlsConfig.RootCAs = pool
	}

	if acceptLocalCerts := utils.GetEnvSettingWithBlankDefault(globalvar.AcceptLocalCerts); acceptLocalCerts != "" {
		if allowLocalCerts, err := strconv.ParseBool(acceptLocalCerts); err == nil {
			tlsConfig, err := httpClientTLSConfig(httpClient)
			if err != nil {
				return err
			}
			tlsConfig.InsecureSkipVerify = allowLocalCerts
		}
	}

	_, err := httpreplay.InstallRecorder(httpClient)
	return err
}

func httpClientTLSConfig(httpClient *http.Client) (*tls.Config, error) {
	if httpClient == nil {
		return nil, fmt.Errorf("cannot configure TLS on a nil HTTP client")
	}
	transport, ok := httpClient.Transport.(*http.Transport)
	if !ok || transport.TLSClientConfig == nil {
		return nil, fmt.Errorf("cannot configure TLS on HTTP transport %T", httpClient.Transport)
	}
	return transport.TLSClientConfig, nil
}
