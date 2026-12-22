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

// AidpWorkspaceNetworkDetail Network configuration for an AIDP workspace. For `UPDATE`, at least one non-empty field must be present.
type AidpWorkspaceNetworkDetail struct {

	// Subnet OCID. Required for `CREATE` and optional for `UPDATE`.
	SubnetId *string `mandatory:"false" json:"subnetId"`

	// List of NSG OCIDs.
	NsgIds []string `mandatory:"false" json:"nsgIds"`

	// Single Client Access Name details. Optional and used as a proxy of scan details.
	ScanDetails []AidpWorkspaceScanDetail `mandatory:"false" json:"scanDetails"`
}

func (m AidpWorkspaceNetworkDetail) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m AidpWorkspaceNetworkDetail) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
