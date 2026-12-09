// Copyright (c) 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package provider

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_common "github.com/oracle/oci-go-sdk/v65/common"
	"github.com/oracle/terraform-provider-oci/internal/globalvar"
	tf_core "github.com/oracle/terraform-provider-oci/internal/service/core"
	tf_load_balancer "github.com/oracle/terraform-provider-oci/internal/service/load_balancer"
	tf_resource "github.com/oracle/terraform-provider-oci/internal/tfresource"
)

// Schema registration stores constructors only. Each construction invokes fresh
// schemas; neither CLI nor Resource Discovery reads mutable global schema maps.
func terraformCLISchemaMaps() (map[string]*schema.Resource, map[string]*schema.Resource) {
	registerProviderAliases()
	return tf_resource.BuildAllResources(), tf_resource.BuildAllDatasources()
}

func terraformCLIResourceSchemas() map[string]*schema.Resource {
	registerProviderAliases()
	return tf_resource.BuildAllResources()
}

func terraformCLIDataSourceSchemas() map[string]*schema.Resource {
	registerProviderAliases()
	return tf_resource.BuildAllDatasources()
}

func registerProviderAliases() {
	for name, factory := range providerAliasResourceFactories() {
		tf_resource.RegisterResource(name, factory)
	}
	for name, factory := range providerAliasDatasourceFactories() {
		tf_resource.RegisterDatasource(name, factory)
	}
}

func providerAliasResourceFactories() map[string]func() *schema.Resource {
	factories := make(map[string]func() *schema.Resource)
	if oci_common.CheckForEnabledServices(globalvar.CoreService) {
		factories["oci_core_virtual_network"] = tf_core.CoreVcnResource
	}
	if oci_common.CheckForEnabledServices(globalvar.LoadBalancerService) {
		factories["oci_load_balancer"] = tf_load_balancer.LoadBalancerLoadBalancerResource
		factories["oci_load_balancer_backendset"] = tf_load_balancer.LoadBalancerBackendSetResource
	}
	return factories
}

func providerAliasDatasourceFactories() map[string]func() *schema.Resource {
	factories := make(map[string]func() *schema.Resource)
	if oci_common.CheckForEnabledServices(globalvar.CoreService) {
		factories["oci_core_listing_resource_version"] = tf_core.CoreAppCatalogListingResourceVersionDataSource
		factories["oci_core_listing_resource_versions"] = tf_core.CoreAppCatalogListingResourceVersionsDataSource
		factories["oci_core_shape"] = tf_core.CoreShapesDataSource
		factories["oci_core_virtual_networks"] = tf_core.CoreVcnsDataSource
	}
	if oci_common.CheckForEnabledServices(globalvar.LoadBalancerService) {
		factories["oci_load_balancers"] = tf_load_balancer.LoadBalancerLoadBalancersDataSource
		factories["oci_load_balancer_backendsets"] = tf_load_balancer.LoadBalancerBackendSetsDataSource
	}
	return factories
}
