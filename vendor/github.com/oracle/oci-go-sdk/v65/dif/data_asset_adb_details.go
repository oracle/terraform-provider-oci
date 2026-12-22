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

// DataAssetAdbDetails Details for the Autonomous Data Warehouse / Autonomous Transaction Processing Data Asset type.
type DataAssetAdbDetails struct {

	// Autonomous Data Base Data Asset type identifier. Value can only contain upper case letters, underscore, and numbers. It should begin with upper case letter or underscore.
	Identifier *string `mandatory:"false" json:"identifier"`

	// Autonomous Data Base Data Asset type. Allowed values are ADW/ATP.
	Type DataIntegrationDataAssetAdbTypeEnum `mandatory:"false" json:"type,omitempty"`

	// Vault Secret Id for Autonomous Data Base wallet.
	WalletId *string `mandatory:"false" json:"walletId"`

	// Vault Secret Id for Autonomous Data Base wallet password.
	WalletPasswordId *string `mandatory:"false" json:"walletPasswordId"`

	// Default connection identifier.
	DefaultConnection *string `mandatory:"false" json:"defaultConnection"`

	// The ADB connections details.
	Connections []AdbConnectionDetails `mandatory:"false" json:"connections"`

	// List of DIF Service Dependency Details required for ADB Data Asset creation.
	DifDependencies []DiDifDependencyDetails `mandatory:"false" json:"difDependencies"`
}

func (m DataAssetAdbDetails) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m DataAssetAdbDetails) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if _, ok := GetMappingDataIntegrationDataAssetAdbTypeEnum(string(m.Type)); !ok && m.Type != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Type: %s. Supported values are: %s.", m.Type, strings.Join(GetDataIntegrationDataAssetAdbTypeEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
