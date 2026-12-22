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

// AidpCatalogConnectionProperties Connection properties for the AIDP catalog. For `UPDATE`, at least one of `dbConnectionProfile` or `dbPasswordSecretId` must be provided.
type AidpCatalogConnectionProperties struct {

	// Service connection profile. Required for `CREATE` and optional for `UPDATE`.
	DbConnectionProfile AidpDbConnectionProfileEnum `mandatory:"false" json:"dbConnectionProfile,omitempty"`

	// Database username. Required for `CREATE` and not allowed for `UPDATE`.
	DbUserName *string `mandatory:"false" json:"dbUserName"`

	// Vault secret OCID for the database password. Required for `CREATE` and optional for `UPDATE`.
	DbPasswordSecretId *string `mandatory:"false" json:"dbPasswordSecretId"`

	// Workspace name used to acquire private access. Optional and required only when private access is required.
	PrivateWorkspaceName *string `mandatory:"false" json:"privateWorkspaceName"`
}

func (m AidpCatalogConnectionProperties) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m AidpCatalogConnectionProperties) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if _, ok := GetMappingAidpDbConnectionProfileEnum(string(m.DbConnectionProfile)); !ok && m.DbConnectionProfile != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for DbConnectionProfile: %s. Supported values are: %s.", m.DbConnectionProfile, strings.Join(GetAidpDbConnectionProfileEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
