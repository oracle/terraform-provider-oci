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

// DataIntegrationImportConflictResolutionDetail Conflict resolution of DataIntegration application to be imported.
type DataIntegrationImportConflictResolutionDetail struct {

	// Import conflict resolution type. Allowed values are "DUPLICATE", "REPLACE" or "RETAIN"
	ImportConflictResolutionType DataIntegrationImportConflictResolutionTypeEnum `mandatory:"true" json:"importConflictResolutionType"`

	// In case of DUPLICATE mode, prefix will be used to disambiguate the object.
	DuplicatePrefix *string `mandatory:"false" json:"duplicatePrefix"`

	// In case of DUPLICATE mode, suffix will be used to disambiguate the object.
	DuplicateSuffix *string `mandatory:"false" json:"duplicateSuffix"`
}

func (m DataIntegrationImportConflictResolutionDetail) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m DataIntegrationImportConflictResolutionDetail) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingDataIntegrationImportConflictResolutionTypeEnum(string(m.ImportConflictResolutionType)); !ok && m.ImportConflictResolutionType != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for ImportConflictResolutionType: %s. Supported values are: %s.", m.ImportConflictResolutionType, strings.Join(GetDataIntegrationImportConflictResolutionTypeEnumStringValues(), ",")))
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
