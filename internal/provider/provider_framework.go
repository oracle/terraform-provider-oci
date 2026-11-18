package provider

import (
	"context"
	"crypto/rsa"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	gopath "path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	oci_common "github.com/oracle/oci-go-sdk/v65/common"
	oci_common_auth "github.com/oracle/oci-go-sdk/v65/common/auth"
	tf_client "github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/globalvar"
	tf_resource "github.com/oracle/terraform-provider-oci/internal/tfresource"
	"github.com/oracle/terraform-provider-oci/internal/utils"
)

type ociPluginProvider struct {
	inProcessOptions                            InProcessOptions
	inProcess                                   bool
	terraformVersion                            string
	configured                                  bool
	auth                                        string
	tenancyOcid                                 string
	userOcid                                    string
	fingerprint                                 string
	privateKey                                  string
	privateKeyPath                              string
	privateKeyPassword                          string
	region                                      string
	okeWorkloadIdentityTokenPath                string
	workloadIdentityTokenPath                   string
	tokenExchangeDomainURL                      string
	tokenExchangeAuth                           string
	tokenExchangeClientID                       string
	tokenExchangeClientSecret                   string
	tokenExchangeRequestedTokenType             string
	tokenExchangeSubjectTokenType               string
	tokenExchangeResourceType                   string
	tokenExchangeRpstExp                        string
	tokenExchangePublicKey                      string
	disableAutoRetries                          bool
	retryDurationSeconds                        int64
	configFileProfile                           string
	ignoreDefinedTags                           []string
	realmSpecificServiceEndpointTemplateEnabled string
	dualStackEndpointEnabled                    string
	testTimeMaintenanceRebootDue                string
	retriesConfigFile                           string
}

type ociProviderModel struct {
	Auth                                        types.String `tfsdk:"auth"`
	TenancyOcid                                 types.String `tfsdk:"tenancy_ocid"`
	UserOcid                                    types.String `tfsdk:"user_ocid"`
	Fingerprint                                 types.String `tfsdk:"fingerprint"`
	PrivateKey                                  types.String `tfsdk:"private_key"`
	PrivateKeyPath                              types.String `tfsdk:"private_key_path"`
	PrivateKeyPassword                          types.String `tfsdk:"private_key_password"`
	Region                                      types.String `tfsdk:"region"`
	OKEWorkloadIdentityTokenPath                types.String `tfsdk:"oke_workload_identity_token_path"`
	WorkloadIdentityTokenPath                   types.String `tfsdk:"workload_identity_token_path"`
	TokenExchangeDomainURL                      types.String `tfsdk:"token_exchange_domain_url"`
	TokenExchangeAuth                           types.String `tfsdk:"token_exchange_auth"`
	TokenExchangeClientID                       types.String `tfsdk:"token_exchange_client_id"`
	TokenExchangeClientSecret                   types.String `tfsdk:"token_exchange_client_secret"`
	TokenExchangeRequestedTokenType             types.String `tfsdk:"token_exchange_requested_token_type"`
	TokenExchangeSubjectTokenType               types.String `tfsdk:"token_exchange_subject_token_type"`
	TokenExchangeResourceType                   types.String `tfsdk:"token_exchange_resource_type"`
	TokenExchangeRpstExp                        types.String `tfsdk:"token_exchange_rpst_exp"`
	TokenExchangePublicKey                      types.String `tfsdk:"token_exchange_public_key"`
	DisableAutoRetries                          types.Bool   `tfsdk:"disable_auto_retries"`
	RetryDurationSeconds                        types.Int64  `tfsdk:"retry_duration_seconds"`
	ConfigFileProfile                           types.String `tfsdk:"config_file_profile"`
	IgnoreDefinedTags                           types.List   `tfsdk:"ignore_defined_tags"`
	RealmSpecificServiceEndpointTemplateEnabled types.Bool   `tfsdk:"realm_specific_service_endpoint_template_enabled"`
	DualStackEndpointEnabled                    types.Bool   `tfsdk:"dual_stack_endpoint_enabled"`
	TestTimeMaintenanceRebootDue                types.String `tfsdk:"test_time_maintenance_reboot_due"`
	RetriesConfigFile                           types.String `tfsdk:"retries_config_file"`
}

func New() provider.Provider {
	return &ociPluginProvider{}
}

// NewFrameworkProviderForInProcess returns a fresh Plugin Framework provider
// whose configuration path does not mutate Terraform Provider OCI process
// globals. Consumers must use default values for process-global options.
func NewFrameworkProviderForInProcess() provider.Provider {
	return &ociPluginProvider{inProcess: true}
}

// NewFrameworkProviderForInProcessWithOptions constructs an isolated Framework
// provider with optional authentication dependencies.
func NewFrameworkProviderForInProcessWithOptions(options InProcessOptions) provider.Provider {
	return &ociPluginProvider{inProcess: true, inProcessOptions: options}
}

func (p *ociPluginProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "oci"
}

func (p *ociPluginProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			globalvar.AuthAttrName: schema.StringAttribute{
				Optional:    true,
				Description: descriptions[globalvar.AuthAttrName],
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(supportedAuthSettings...),
				},
			},
			globalvar.TenancyOcidAttrName: schema.StringAttribute{
				Optional:    true,
				Description: descriptions[globalvar.TenancyOcidAttrName],
			},
			globalvar.UserOcidAttrName: schema.StringAttribute{
				Optional:    true,
				Description: descriptions[globalvar.UserOcidAttrName],
			},
			globalvar.FingerprintAttrName: schema.StringAttribute{
				Optional:    true,
				Description: descriptions[globalvar.FingerprintAttrName],
			},
			// Mostly used for testing. Don't put keys in your .tf files
			globalvar.PrivateKeyAttrName: schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: descriptions[globalvar.PrivateKeyAttrName],
			},
			globalvar.PrivateKeyPathAttrName: schema.StringAttribute{
				Optional:    true,
				Description: descriptions[globalvar.PrivateKeyPathAttrName],
			},
			globalvar.PrivateKeyPasswordAttrName: schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: descriptions[globalvar.PrivateKeyPasswordAttrName],
			},
			globalvar.RegionAttrName: schema.StringAttribute{
				Optional:    true,
				Description: descriptions[globalvar.RegionAttrName],
			},
			globalvar.OKEWorkloadIdentityTokenPathAttrName: schema.StringAttribute{
				Optional: true, Description: descriptions[globalvar.OKEWorkloadIdentityTokenPathAttrName],
			},
			globalvar.WorkloadIdentityTokenPathAttrName: schema.StringAttribute{
				Optional:    true,
				Description: descriptions[globalvar.WorkloadIdentityTokenPathAttrName],
			},
			globalvar.TokenExchangeDomainUrlAttrName: schema.StringAttribute{
				Optional:    true,
				Description: descriptions[globalvar.TokenExchangeDomainUrlAttrName],
			},
			globalvar.TokenExchangeAuthAttrName: schema.StringAttribute{
				Optional:    true,
				Description: descriptions[globalvar.TokenExchangeAuthAttrName],
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(supportedTokenExchangeAuthSettings...),
				},
			},
			globalvar.TokenExchangeClientIdAttrName: schema.StringAttribute{
				Optional:    true,
				Description: descriptions[globalvar.TokenExchangeClientIdAttrName],
			},
			globalvar.TokenExchangeClientSecretAttrName: schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: descriptions[globalvar.TokenExchangeClientSecretAttrName],
			},
			globalvar.TokenExchangeRequestedTokenTypeAttrName: schema.StringAttribute{
				Optional:    true,
				Description: descriptions[globalvar.TokenExchangeRequestedTokenTypeAttrName],
			},
			globalvar.TokenExchangeSubjectTokenTypeAttrName: schema.StringAttribute{
				Optional:    true,
				Description: descriptions[globalvar.TokenExchangeSubjectTokenTypeAttrName],
			},
			globalvar.TokenExchangeResourceTypeAttrName: schema.StringAttribute{
				Optional:    true,
				Description: descriptions[globalvar.TokenExchangeResourceTypeAttrName],
			},
			globalvar.TokenExchangeRpstExpAttrName: schema.StringAttribute{
				Optional:    true,
				Description: descriptions[globalvar.TokenExchangeRpstExpAttrName],
			},
			globalvar.TokenExchangePublicKeyAttrName: schema.StringAttribute{
				Optional:    true,
				Description: descriptions[globalvar.TokenExchangePublicKeyAttrName],
			},
			globalvar.DisableAutoRetriesAttrName: schema.BoolAttribute{
				Optional: true,
				//Default:     false,
				Description: descriptions[globalvar.DisableAutoRetriesAttrName],
				//DefaultFunc: schema.MultiEnvDefaultFunc([]string{tfVarName(globalvar.DisableAutoRetriesAttrName), ociVarName(globalvar.DisableAutoRetriesAttrName)}, nil),
			},
			globalvar.RetryDurationSecondsAttrName: schema.Int64Attribute{
				Optional:    true,
				Description: descriptions[globalvar.RetryDurationSecondsAttrName],
				//DefaultFunc: schema.MultiEnvDefaultFunc([]string{tfVarName(globalvar.RetryDurationSecondsAttrName), ociVarName(globalvar.RetryDurationSecondsAttrName)}, nil),
			},
			globalvar.ConfigFileProfileAttrName: schema.StringAttribute{
				Optional:    true,
				Description: descriptions[globalvar.ConfigFileProfileAttrName],
				//DefaultFunc: schema.MultiEnvDefaultFunc([]string{tfVarName(globalvar.ConfigFileProfileAttrName), ociVarName(globalvar.ConfigFileProfileAttrName)}, nil),
			},
			globalvar.DefinedTagsToIgnore: schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: descriptions[globalvar.DefinedTagsToIgnore],
				//MaxItems:    100,
			},
			globalvar.RealmSpecificServiceEndpointTemplateEnabled: schema.BoolAttribute{
				Optional:    true,
				Description: descriptions[globalvar.RealmSpecificServiceEndpointTemplateEnabled],
			},
			globalvar.DualStackEndpointEnabled: schema.BoolAttribute{
				Optional:    true,
				Description: descriptions[globalvar.DualStackEndpointEnabled],
			},
			// test_time_maintenance_reboot_due is used only in some acceptance tests to simulate some scenario
			globalvar.TestTimeMaintenanceRebootDue: schema.StringAttribute{
				Optional: true,
			},
			globalvar.RetriesConfigFile: schema.StringAttribute{
				Optional:    true,
				Description: descriptions[globalvar.RetriesConfigFile],
			},
		},
	}
}

func (p *ociPluginProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	p.terraformVersion = req.TerraformVersion
	var config ociProviderModel
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// An unknown file path is an explicitly selected, unresolved credential
	// source. Do not turn it into an empty string and use the pod's identity.
	if config.OKEWorkloadIdentityTokenPath.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root(globalvar.OKEWorkloadIdentityTokenPathAttrName),
			"Unknown OKE token file path",
			"oke_workload_identity_token_path must be known before configuring the OCI provider",
		)
		return
	}

	// Set Defaults from Env variables, if not provided in tf config
	p.SetDefaults(&config)
	if p.inProcess {
		resp.Diagnostics.Append(p.setIgnoreDefinedTags(ctx, config.IgnoreDefinedTags)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	clients, err := p.SetProviderConfig()
	if err != nil {
		log.Println("PluginProvider Configure err....", err)
		resp.Diagnostics.AddError("Unable to configure OCI provider", err.Error())
		return
	}

	// Set the provider data with custom field value
	resp.DataSourceData = clients
	resp.ResourceData = clients
}

func (p *ociPluginProvider) Resources(_ context.Context) []func() resource.Resource {
	return globalvar.OciFrameworkResources
}

func (p *ociPluginProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return globalvar.OciFrameworkDataSources
}

func (p *ociPluginProvider) SetDefaults(config *ociProviderModel) {
	if config.Auth.IsUnknown() || config.Auth.IsNull() {
		config.Auth = types.StringValue(MultiEnvDefaultFunc([]string{tfVarName(globalvar.AuthAttrName), ociVarName(globalvar.AuthAttrName)}, globalvar.AuthAPIKeySetting))
	}

	if config.TenancyOcid.IsUnknown() || config.TenancyOcid.IsNull() {
		config.TenancyOcid = types.StringValue(MultiEnvDefaultFunc([]string{tfVarName(globalvar.TenancyOcidAttrName), ociVarName(globalvar.TenancyOcidAttrName)}, ""))
	}

	if config.UserOcid.IsUnknown() || config.UserOcid.IsNull() {
		config.UserOcid = types.StringValue(MultiEnvDefaultFunc([]string{tfVarName(globalvar.UserOcidAttrName), ociVarName(globalvar.UserOcidAttrName)}, ""))
	}

	if config.Fingerprint.IsUnknown() || config.Fingerprint.IsNull() {
		config.Fingerprint = types.StringValue(MultiEnvDefaultFunc([]string{tfVarName(globalvar.FingerprintAttrName), ociVarName(globalvar.FingerprintAttrName)}, ""))
	}

	if config.PrivateKey.IsUnknown() || config.PrivateKey.IsNull() {
		config.PrivateKey = types.StringValue(MultiEnvDefaultFunc([]string{tfVarName(globalvar.PrivateKeyAttrName), ociVarName(globalvar.PrivateKeyAttrName)}, ""))
	}

	if config.PrivateKeyPath.IsUnknown() || config.PrivateKeyPath.IsNull() {
		config.PrivateKeyPath = types.StringValue(MultiEnvDefaultFunc([]string{tfVarName(globalvar.PrivateKeyPathAttrName), ociVarName(globalvar.PrivateKeyPathAttrName)}, ""))
	}

	if config.PrivateKeyPassword.IsUnknown() || config.PrivateKeyPath.IsNull() {
		config.PrivateKeyPassword = types.StringValue(MultiEnvDefaultFunc([]string{tfVarName(globalvar.PrivateKeyPasswordAttrName), ociVarName(globalvar.PrivateKeyPasswordAttrName)}, ""))
	}

	if config.Region.IsUnknown() || config.Region.IsNull() {
		config.Region = types.StringValue(MultiEnvDefaultFunc([]string{tfVarName(globalvar.RegionAttrName), ociVarName(globalvar.RegionAttrName)}, ""))
	}

	if config.WorkloadIdentityTokenPath.IsUnknown() || config.WorkloadIdentityTokenPath.IsNull() {
		config.WorkloadIdentityTokenPath = types.StringValue(MultiEnvDefaultFunc([]string{tfVarName(globalvar.WorkloadIdentityTokenPathAttrName), ociVarName(globalvar.WorkloadIdentityTokenPathAttrName)}, ""))
	}

	if config.TokenExchangeDomainURL.IsUnknown() || config.TokenExchangeDomainURL.IsNull() {
		config.TokenExchangeDomainURL = types.StringValue(MultiEnvDefaultFunc([]string{tfVarName(globalvar.TokenExchangeDomainUrlAttrName), ociVarName(globalvar.TokenExchangeDomainUrlAttrName)}, ""))
	}

	if config.TokenExchangeAuth.IsUnknown() || config.TokenExchangeAuth.IsNull() {
		config.TokenExchangeAuth = types.StringValue(MultiEnvDefaultFunc([]string{tfVarName(globalvar.TokenExchangeAuthAttrName), ociVarName(globalvar.TokenExchangeAuthAttrName)}, globalvar.WorkloadIdentityTokenExchangeAuthOAuthClient))
	}

	if config.TokenExchangeClientID.IsUnknown() || config.TokenExchangeClientID.IsNull() {
		config.TokenExchangeClientID = types.StringValue(MultiEnvDefaultFunc([]string{tfVarName(globalvar.TokenExchangeClientIdAttrName), ociVarName(globalvar.TokenExchangeClientIdAttrName)}, ""))
	}

	if config.TokenExchangeClientSecret.IsUnknown() || config.TokenExchangeClientSecret.IsNull() {
		config.TokenExchangeClientSecret = types.StringValue(MultiEnvDefaultFunc([]string{tfVarName(globalvar.TokenExchangeClientSecretAttrName), ociVarName(globalvar.TokenExchangeClientSecretAttrName)}, ""))
	}

	if config.TokenExchangeRequestedTokenType.IsUnknown() || config.TokenExchangeRequestedTokenType.IsNull() {
		config.TokenExchangeRequestedTokenType = types.StringValue(MultiEnvDefaultFunc([]string{tfVarName(globalvar.TokenExchangeRequestedTokenTypeAttrName), ociVarName(globalvar.TokenExchangeRequestedTokenTypeAttrName)}, ""))
	}

	if config.TokenExchangeSubjectTokenType.IsUnknown() || config.TokenExchangeSubjectTokenType.IsNull() {
		config.TokenExchangeSubjectTokenType = types.StringValue(MultiEnvDefaultFunc([]string{tfVarName(globalvar.TokenExchangeSubjectTokenTypeAttrName), ociVarName(globalvar.TokenExchangeSubjectTokenTypeAttrName)}, globalvar.WorkloadIdentityTokenExchangeSubjectTokenTypeDefault))
	}

	if config.TokenExchangeResourceType.IsUnknown() || config.TokenExchangeResourceType.IsNull() {
		config.TokenExchangeResourceType = types.StringValue(MultiEnvDefaultFunc([]string{tfVarName(globalvar.TokenExchangeResourceTypeAttrName), ociVarName(globalvar.TokenExchangeResourceTypeAttrName)}, ""))
	}

	if config.TokenExchangeRpstExp.IsUnknown() || config.TokenExchangeRpstExp.IsNull() {
		config.TokenExchangeRpstExp = types.StringValue(MultiEnvDefaultFunc([]string{tfVarName(globalvar.TokenExchangeRpstExpAttrName), ociVarName(globalvar.TokenExchangeRpstExpAttrName)}, ""))
	}

	if config.TokenExchangePublicKey.IsUnknown() || config.TokenExchangePublicKey.IsNull() {
		config.TokenExchangePublicKey = types.StringValue(MultiEnvDefaultFunc([]string{tfVarName(globalvar.TokenExchangePublicKeyAttrName), ociVarName(globalvar.TokenExchangePublicKeyAttrName)}, ""))
	}

	if config.DisableAutoRetries.IsUnknown() || config.DisableAutoRetries.IsNull() {
		config.DisableAutoRetries = types.BoolValue(MultiEnvDefaultBoolFunc([]string{tfVarName(globalvar.DisableAutoRetriesAttrName), ociVarName(globalvar.DisableAutoRetriesAttrName)}, false))
	}

	if config.RetryDurationSeconds.IsUnknown() || config.RetryDurationSeconds.IsNull() {
		config.RetryDurationSeconds = types.Int64Value(MultiEnvDefaultIntFunc([]string{tfVarName(globalvar.RetryDurationSecondsAttrName), ociVarName(globalvar.RetryDurationSecondsAttrName)}, 0))
	}

	if config.ConfigFileProfile.IsUnknown() || config.ConfigFileProfile.IsNull() {
		config.ConfigFileProfile = types.StringValue(MultiEnvDefaultFunc([]string{tfVarName(globalvar.ConfigFileProfileAttrName), ociVarName(globalvar.ConfigFileProfileAttrName)}, ""))
	}

	if config.RetriesConfigFile.IsUnknown() || config.RetriesConfigFile.IsNull() {
		config.RetriesConfigFile = types.StringValue(MultiEnvDefaultFunc([]string{tfVarName(globalvar.RetriesConfigFile), ociVarName(globalvar.RetriesConfigFile)}, ""))
	}

	p.auth = config.Auth.ValueString()
	p.tenancyOcid = config.TenancyOcid.ValueString()
	p.userOcid = config.UserOcid.ValueString()
	p.fingerprint = config.Fingerprint.ValueString()
	p.privateKey = config.PrivateKey.ValueString()
	p.privateKeyPath = config.PrivateKeyPath.ValueString()
	p.privateKeyPassword = config.PrivateKeyPassword.ValueString()
	p.region = config.Region.ValueString()
	p.okeWorkloadIdentityTokenPath = config.OKEWorkloadIdentityTokenPath.ValueString()
	p.workloadIdentityTokenPath = config.WorkloadIdentityTokenPath.ValueString()
	p.tokenExchangeDomainURL = config.TokenExchangeDomainURL.ValueString()
	p.tokenExchangeAuth = config.TokenExchangeAuth.ValueString()
	p.tokenExchangeClientID = config.TokenExchangeClientID.ValueString()
	p.tokenExchangeClientSecret = config.TokenExchangeClientSecret.ValueString()
	p.tokenExchangeRequestedTokenType = config.TokenExchangeRequestedTokenType.ValueString()
	p.tokenExchangeSubjectTokenType = config.TokenExchangeSubjectTokenType.ValueString()
	p.tokenExchangeResourceType = config.TokenExchangeResourceType.ValueString()
	p.tokenExchangeRpstExp = config.TokenExchangeRpstExp.ValueString()
	p.tokenExchangePublicKey = config.TokenExchangePublicKey.ValueString()
	p.disableAutoRetries = config.DisableAutoRetries.ValueBool()
	p.retryDurationSeconds = config.RetryDurationSeconds.ValueInt64()
	p.configFileProfile = config.ConfigFileProfile.ValueString()
	p.realmSpecificServiceEndpointTemplateEnabled = getStringFromFwBool(config.RealmSpecificServiceEndpointTemplateEnabled)
	p.dualStackEndpointEnabled = getStringFromFwBool(config.DualStackEndpointEnabled)
	p.retriesConfigFile = config.RetriesConfigFile.ValueString()
	p.configured = true

}

func (p *ociPluginProvider) setIgnoreDefinedTags(ctx context.Context, value types.List) diag.Diagnostics {
	p.ignoreDefinedTags = nil
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	return value.ElementsAs(ctx, &p.ignoreDefinedTags, false)
}

func (p *ociPluginProvider) SetProviderConfig() (interface{}, error) {
	if p.inProcess {
		if err := p.validateInProcessProviderConfig(); err != nil {
			return nil, err
		}
	} else if err := p.setTerraformCLIProcessGlobals(); err != nil {
		return nil, err
	}

	clients := &tf_client.OracleClients{
		SdkClientMap:  make(map[string]interface{}, len(tf_client.OracleClientRegistrationsVar.RegisteredClients)),
		Configuration: make(map[string]string),
	}

	sdkConfigProvider, err := p._GetSdkConfigProvider(clients)
	if err != nil {
		return nil, err
	}

	httpClient := BuildHttpClient()

	configureClient, err := buildConfigureClientFn(sdkConfigProvider, httpClient, p.terraformVersion)
	if err != nil {
		return nil, err
	}

	err = tf_client.CreateSDKClients(clients, sdkConfigProvider, configureClient)
	if err != nil {
		return nil, err
	}

	return clients, nil
}

// setTerraformCLIProcessGlobals preserves the legacy Terraform CLI
// configuration path. These settings remain process-global and must not be
// applied when multiple provider instances are embedded in the same process.
func (p *ociPluginProvider) setTerraformCLIProcessGlobals() error {
	tf_resource.RealmSpecificServiceEndpointTemplateEnabled = p.realmSpecificServiceEndpointTemplateEnabled
	tf_resource.DualStackEndpointTemplateEnabled = p.dualStackEndpointEnabled

	disableAutoRetries := p.disableAutoRetries
	retryDurationSeconds := p.retryDurationSeconds
	if disableAutoRetries {
		tf_resource.ShortRetryTime = 0
		tf_resource.LongRetryTime = 0
	} else if retryDurationSeconds > 0 {
		val := time.Duration(retryDurationSeconds) * time.Second
		if retryDurationSeconds < 0 {
			// Retry for maximum amount of time, if a negative value was specified
			val = time.Duration(globalvar.MaxInt64)
		}
		tf_resource.ConfiguredRetryDuration = &val
	}

	if len(p.retriesConfigFile) > 0 {
		if err := tf_resource.SetRetriesConfig(p.retriesConfigFile); err != nil {
			return err
		}
	}

	return nil
}

func (p *ociPluginProvider) validateInProcessProviderConfig() error {
	unsupported := make([]string, 0, 6)
	if len(p.ignoreDefinedTags) != 0 {
		unsupported = append(unsupported, globalvar.DefinedTagsToIgnore)
	}
	if p.realmSpecificServiceEndpointTemplateEnabled != "" {
		unsupported = append(unsupported, globalvar.RealmSpecificServiceEndpointTemplateEnabled)
	}
	if p.dualStackEndpointEnabled != "" {
		unsupported = append(unsupported, globalvar.DualStackEndpointEnabled)
	}
	if p.disableAutoRetries {
		unsupported = append(unsupported, globalvar.DisableAutoRetriesAttrName)
	}
	if p.retryDurationSeconds != 0 {
		unsupported = append(unsupported, globalvar.RetryDurationSecondsAttrName)
	}
	if p.retriesConfigFile != "" {
		unsupported = append(unsupported, globalvar.RetriesConfigFile)
	}
	if len(unsupported) != 0 {
		return fmt.Errorf("provider-global option(s) are not supported for in-process use: %s", strings.Join(unsupported, ", "))
	}
	return nil
}

func (p *ociPluginProvider) _GetSdkConfigProvider(clients *tf_client.OracleClients) (oci_common.ConfigurationProvider, error) {
	auth := strings.ToLower(p.auth)
	profile := p.configFileProfile
	clients.Configuration[globalvar.AuthAttrName] = auth

	configProviders, err := p._getConfigProviders()
	if err != nil {
		return nil, err
	}
	configProvider := ConfigProvider{p}
	if region, error := configProvider.Region(); error == nil {
		clients.Configuration["region"] = region
	}
	if p.inProcessOptions.OKEWorkloadIdentityTokenProvider != nil || p.okeWorkloadIdentityTokenPath != "" {
		// A selected tenant identity is exclusive: do not compose ambient
		// credentials into this authentication path.
		return configProviders[0], nil
	}

	//In GoSDK, the first step is to check if AuthType exists,
	//for composite provider, we only check the first provider in the list for the AuthType.
	//Then SDK will based on the AuthType to Create the actual provider if it's a valid value.
	//If not, then SDK will base on the order in the composite provider list to check for necessary info (tenancyid, userID, fingerprint, region, keyID).
	configProviders = append(configProviders, configProvider)
	if profile == "" {
		configProviders = append(configProviders, oci_common.DefaultConfigProvider())
	} else {
		defaultPath := gopath.Join(utils.GetHomeFolder(), globalvar.DefaultConfigDirName, globalvar.DefaultConfigFileName)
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

func (p *ociPluginProvider) CheckIncompatibleAttrsForApiKeyAuthFw() ([]string, bool) {
	var apiKeyConfigAttributesToUnset []string

	if p.userOcid != "" || utils.GetEnvSettingWithBlankDefault(globalvar.UserOcidAttrName) != "" {
		apiKeyConfigAttributesToUnset = append(apiKeyConfigAttributesToUnset, globalvar.UserOcidAttrName)
	}
	if p.fingerprint != "" || utils.GetEnvSettingWithBlankDefault(globalvar.FingerprintAttrName) != "" {
		apiKeyConfigAttributesToUnset = append(apiKeyConfigAttributesToUnset, globalvar.FingerprintAttrName)
	}
	if p.privateKey != "" || utils.GetEnvSettingWithBlankDefault(globalvar.PrivateKeyAttrName) != "" {
		apiKeyConfigAttributesToUnset = append(apiKeyConfigAttributesToUnset, globalvar.PrivateKeyAttrName)
	}
	if p.privateKeyPath != "" || utils.GetEnvSettingWithBlankDefault(globalvar.PrivateKeyPathAttrName) != "" {
		apiKeyConfigAttributesToUnset = append(apiKeyConfigAttributesToUnset, globalvar.PrivateKeyPathAttrName)
	}
	if p.privateKeyPassword != "" || utils.GetEnvSettingWithBlankDefault(globalvar.PrivateKeyPasswordAttrName) != "" {
		apiKeyConfigAttributesToUnset = append(apiKeyConfigAttributesToUnset, globalvar.PrivateKeyPasswordAttrName)
	}

	return apiKeyConfigAttributesToUnset, len(apiKeyConfigAttributesToUnset) == 0
}

func (p *ociPluginProvider) _getConfigProviders() ([]oci_common.ConfigurationProvider, error) {
	optionsForInstance, err := p.inProcessOptions.withOKETokenPath(p.auth, p.okeWorkloadIdentityTokenPath)
	if err != nil {
		return nil, err
	}
	var configProviders []oci_common.ConfigurationProvider

	auth := strings.ToLower(p.auth)

	switch auth {
	case strings.ToLower(globalvar.AuthAPIKeySetting):
		// No additional config providers needed
	case strings.ToLower(globalvar.AuthInstancePrincipalSetting):
		_, ok := p.CheckIncompatibleAttrsForApiKeyAuthFw()
		if !ok {
			log.Printf("[DEBUG] Ignoring all user credentials for %v authentication", auth)
		}

		region, ok := p.region, p.region != ""
		if !ok {
			return nil, fmt.Errorf("can not get %s from Terraform configuration (InstancePrincipal)", globalvar.RegionAttrName)
		}

		cfg, err := instancePrincipalConfigurationProviderForRegion(region)
		if err != nil {
			return nil, err
		}
		log.Printf("[DEBUG] Configuration provided by: %s", cfg)

		configProviders = append(configProviders, cfg)
	case strings.ToLower(globalvar.AuthInstancePrincipalWithCertsSetting):
		_, ok := p.CheckIncompatibleAttrsForApiKeyAuthFw()
		if !ok {
			log.Printf("[DEBUG] Ignoring all user credentials for %v authentication", auth)
		}

		region, ok := p.region, p.region != ""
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

		cfg, err := oci_common_auth.InstancePrincipalConfigurationWithCerts(oci_common.StringToRegion(region), leafCertificateBytes, leafPassphraseBytes, leafPrivateKeyBytes, intermediateCertificatesBytes)
		if err != nil {
			return nil, err
		}
		log.Printf("[DEBUG] Configuration provided by: %s", cfg)

		configProviders = append(configProviders, cfg)
	case strings.ToLower(globalvar.AuthSecurityToken):
		region, ok := p.region, p.region != ""
		if !ok {
			return nil, fmt.Errorf("can not get %s from Terraform configuration (SecurityToken)", globalvar.RegionAttrName)
		}
		// if region is part of the provider block make sure it is part of the final configuration too, and overwrites the region in the profile. +
		regionProvider := oci_common.NewRawConfigurationProvider("", "", region, "", "", nil)
		configProviders = append(configProviders, regionProvider)

		profile, ok := p.configFileProfile, p.configFileProfile != ""
		if !ok {
			return nil, fmt.Errorf("missing profile in provider block %v", globalvar.ConfigFileProfileAttrName)
		}
		privateKeyPassword := p.privateKeyPassword
		privateKeyPasswordString := privateKeyPassword
		profileString := profile
		defaultPath := gopath.Join(utils.GetHomeFolder(), globalvar.DefaultConfigDirName, globalvar.DefaultConfigFileName)
		if err := utils.CheckProfile(profileString, defaultPath); err != nil {
			return nil, err
		}
		securityTokenBasedAuthConfigProvider, err := oci_common.ConfigurationProviderForSessionTokenWithProfile(defaultPath, profileString, privateKeyPasswordString)
		if err != nil {
			return nil, fmt.Errorf("could not create security token based auth config provider %v", err)
		}
		configProviders = append(configProviders, securityTokenBasedAuthConfigProvider)
	case strings.ToLower(globalvar.ResourcePrincipal):
		var err error
		var resourcePrincipalAuthConfigProvider oci_common_auth.ConfigurationProviderWithClaimAccess
		region, ok := p.region, p.region != ""
		if !ok {
			log.Printf("did not get %s from Terraform configuration (ResourcePrincipal), falling back to environment variable", globalvar.RegionAttrName)
			resourcePrincipalAuthConfigProvider, err = oci_common_auth.ResourcePrincipalConfigurationProvider()
		} else {
			resourcePrincipalAuthConfigProvider, err = oci_common_auth.ResourcePrincipalConfigurationProviderForRegion(oci_common.StringToRegion(region))
		}
		if err != nil {
			return nil, err
		}
		configProviders = append(configProviders, resourcePrincipalAuthConfigProvider)
	case strings.ToLower(globalvar.AuthOKEWorkloadIdentity):
		okeWorkloadIdentityConfigProvider, err := optionsForInstance.okeConfigurationProvider(p.region)
		if err != nil {
			return nil, fmt.Errorf("can not get oke workload indentity based auth config provider: %w", err)
		}
		configProviders = append(configProviders, okeWorkloadIdentityConfigProvider)
	case strings.ToLower(globalvar.AuthWorkloadIdentityFederation):
		workloadIdentityFederationConfigProvider, err := newWorkloadIdentityFederationConfigurationProvider(workloadIdentityFederationConfigFromPluginProvider(p))
		if err != nil {
			return nil, err
		}
		configProviders = append(configProviders, workloadIdentityFederationConfigProvider)
	default:
		return nil, fmt.Errorf("auth must be one of %s", supportedAuthSettingsDescription())
	}

	return configProviders, nil
}

type ConfigProvider struct {
	D *ociPluginProvider
}

// TODO: The error messages returned by following methods get swallowed up by the ComposingConfigurationProvider,
// since it only checks whether an error exists or not.
// The ComposingConfigurationProvider in SDK should log the errors as debug statements instead.

func (p ConfigProvider) AuthType() (oci_common.AuthConfig, error) {
	return oci_common.AuthConfig{
			AuthType:         oci_common.UnknownAuthenticationType,
			IsFromConfigFile: false,
			OboToken:         nil,
		},
		fmt.Errorf("unsupported, keep the interface")
}

func (p ConfigProvider) TenancyOCID() (string, error) {
	if boatTenancyOCID := utils.GetEnvSettingWithBlankDefault(globalvar.BoatTenancyOcidAttrName); boatTenancyOCID != "" {
		return boatTenancyOCID, nil
	}
	tenancyOcid := p.D.tenancyOcid
	if tenancyOcid == "" {
		return "", fmt.Errorf("can not get %s from Terraform configuration", globalvar.TenancyOcidAttrName)
	}
	return tenancyOcid, nil
}

func (p ConfigProvider) UserOCID() (string, error) {
	userOcid := p.D.userOcid
	if userOcid == "" {
		return "", fmt.Errorf("can not get %s from Terraform configuration", globalvar.UserOcidAttrName)
	}
	return userOcid, nil
}

func (p ConfigProvider) KeyFingerprint() (string, error) {
	fingerprint := p.D.fingerprint
	if fingerprint == "" {
		return "", fmt.Errorf("can not get %s from Terraform configuration", globalvar.FingerprintAttrName)
	}
	return fingerprint, nil
}

func (p ConfigProvider) Region() (string, error) {
	region := p.D.region
	if region == "" {
		return "", fmt.Errorf("can not get %s from Terraform configuration", globalvar.RegionAttrName)
	}
	return region, nil
}

func (p ConfigProvider) KeyID() (string, error) {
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

func (p ConfigProvider) PrivateRSAKey() (key *rsa.PrivateKey, err error) {
	password := ""
	privateKeyPassword := p.D.privateKeyPassword
	if privateKeyPassword != "" {
		password = privateKeyPassword
	}

	privateKey := p.D.privateKey
	if privateKey != "" {
		privateKey := strings.ReplaceAll(p.D.privateKey, "\\n", "\n") // Ensure \n is replaced by actual newlines
		return oci_common.PrivateKeyFromBytesWithPassword([]byte(privateKey), []byte(password))
	}

	privateKeyPath := p.D.privateKeyPath
	if privateKeyPath != "" {
		resolvedPath := utils.ExpandPath(privateKeyPath)
		pemFileContent, readFileErr := ioutil.ReadFile(resolvedPath)
		if readFileErr != nil {
			return nil, fmt.Errorf("can not read private key from: '%s', Error: %q", privateKeyPath, readFileErr)
		}
		return oci_common.PrivateKeyFromBytes(pemFileContent, &password)
	}

	return nil, fmt.Errorf("can not get private_key or private_key_path from Terraform configuration")
}

func MultiEnvDefaultFunc(ks []string, dv string) string {
	for _, k := range ks {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return dv
}

func MultiEnvDefaultBoolFunc(ks []string, dv bool) bool {
	for _, k := range ks {
		v := os.Getenv(k)
		if strings.EqualFold(v, "true") {
			return true
		}
	}
	return dv
}

func MultiEnvDefaultIntFunc(ks []string, dv int64) int64 {
	for _, k := range ks {
		if v := os.Getenv(k); v != "" {
			tmpInt64, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				log.Printf("[INFO] Invalid value for the environment variable %s. Given value is %s but expected an integer value\n", k, v)
				return dv
			}
			return tmpInt64
		}
	}
	return dv
}

func getStringFromFwBool(val types.Bool) string {
	if !(val.IsUnknown() || val.IsNull()) {
		return strconv.FormatBool(val.ValueBool())
	}
	return ""
}
