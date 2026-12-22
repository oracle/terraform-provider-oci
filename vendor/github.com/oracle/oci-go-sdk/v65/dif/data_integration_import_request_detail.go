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

// DataIntegrationImportRequestDetail DataIntegration object configuration for import.
type DataIntegrationImportRequestDetail struct {

	// Unique identifier of the DataIntegration object to be imported.
	Identifier *string `mandatory:"true" json:"identifier"`

	// Type of DataIntegration object to import. Allowed values are "APPLICATION" or "PROJECT".
	ObjectType DataIntegrationObjectTypeEnum `mandatory:"true" json:"objectType"`

	// Name of the Object Storage bucket where the object will be imported from.
	BucketName *string `mandatory:"true" json:"bucketName"`

	// Name of the zip file to be imported.
	FileName *string `mandatory:"true" json:"fileName"`

	ImportConflictResolution *DataIntegrationImportConflictResolutionDetail `mandatory:"false" json:"importConflictResolution"`

	// Boolean value to control if the data asset references should be included during import.
	AreDataAssetReferencesIncluded *bool `mandatory:"false" json:"areDataAssetReferencesIncluded"`

	// Name of the Object Storage bucket where backup of the DataIntegration object can be saved.
	BackupBucketId *string `mandatory:"false" json:"backupBucketId"`
}

func (m DataIntegrationImportRequestDetail) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m DataIntegrationImportRequestDetail) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingDataIntegrationObjectTypeEnum(string(m.ObjectType)); !ok && m.ObjectType != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for ObjectType: %s. Supported values are: %s.", m.ObjectType, strings.Join(GetDataIntegrationObjectTypeEnumStringValues(), ",")))
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
