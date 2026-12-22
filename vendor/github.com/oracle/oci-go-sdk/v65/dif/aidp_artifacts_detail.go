// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// DataIntelligences Control Plane API
//
// Use the DataIntelligences Control Plane API to manage dataIntelligences.
//

package dif

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// AidpArtifactsDetail Details required to upload artifacts and configure AIDP resources.
type AidpArtifactsDetail struct {

	// Instance id of the AI Data Platform Workbench instance. Should match the instance id given during stack creation.
	InstanceId *string `mandatory:"true" json:"instanceId"`

	// Path to the manifest file in object storage. Format is `oci://<bucket_name>@<namespace>/<manifest file path>/<name>.json`.
	ManifestObjectStoragePath *string `mandatory:"true" json:"manifestObjectStoragePath"`

	// List of workspaces to be created or updated. This field is required when `catalog` is not provided.
	Workspaces []AidpWorkspaceDetail `mandatory:"false" json:"workspaces"`

	// List of catalogs to configure. This field is required when `workspaces` is not provided.
	Catalogs []AidpCatalogDetail `mandatory:"false" json:"catalogs"`
}

func (m AidpArtifactsDetail) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m AidpArtifactsDetail) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
