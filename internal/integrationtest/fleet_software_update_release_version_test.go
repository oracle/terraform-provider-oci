// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package integrationtest

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/oracle/terraform-provider-oci/httpreplay"
	"github.com/oracle/terraform-provider-oci/internal/acctest"
)

var (
	FleetSoftwareUpdateReleaseVersionDataSourceRepresentation = map[string]interface{}{
		"version_type": acctest.Representation{RepType: acctest.Required, Create: `EXADATA_RELEASE_VERSION`},
		"major_family": acctest.Representation{RepType: acctest.Optional, Create: `EXA_OL_8`},
	}

	FleetSoftwareUpdateReleaseVersionResourceConfig = ""
)

// issue-routing-tag: fleet_software_update/default
func TestFleetSoftwareUpdateReleaseVersionResource_basic(t *testing.T) {
	httpreplay.SetScenario("TestFleetSoftwareUpdateReleaseVersionResource_basic")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()

	datasourceName := "data.oci_fleet_software_update_release_versions.test_release_versions"

	acctest.SaveConfigContent("", "", "", t)

	acctest.ResourceTest(t, nil, []resource.TestStep{
		// verify datasource
		{
			Config: config +
				acctest.GenerateDataSourceFromRepresentationMap("oci_fleet_software_update_release_versions", "test_release_versions", acctest.Optional, acctest.Create, FleetSoftwareUpdateReleaseVersionDataSourceRepresentation) +
				FleetSoftwareUpdateReleaseVersionResourceConfig,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttrSet(datasourceName, "major_family"),
				resource.TestCheckResourceAttrSet(datasourceName, "version_type"),
				resource.TestCheckResourceAttrSet(datasourceName, "release_version_collection.#"),
				resource.TestCheckResourceAttrSet(datasourceName, "release_version_collection.0.items.#"),
				resource.TestCheckResourceAttrSet(datasourceName, "release_version_collection.0.items.0.display_name"),
				resource.TestCheckResourceAttrSet(datasourceName, "release_version_collection.0.items.0.is_latest"),
				resource.TestCheckResourceAttrSet(datasourceName, "release_version_collection.0.items.0.major_family"),
				resource.TestCheckResourceAttrSet(datasourceName, "release_version_collection.0.items.0.release_version_key"),
				resource.TestCheckResourceAttrSet(datasourceName, "release_version_collection.0.items.0.status"),
			),
		},
	})
}
