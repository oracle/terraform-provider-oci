// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// Data Safe API
//
// APIs for using Oracle Data Safe.
//

package datasafe

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// TrailDeviationSummary Summary of trail deviations for a target database audit trail.
type TrailDeviationSummary struct {

	// The OCID of the target database.
	TargetDatabaseId *string `mandatory:"false" json:"targetDatabaseId"`

	// The OCID of the target database audit trail.
	TargetAuditTrailId *string `mandatory:"false" json:"targetAuditTrailId"`

	// The list of deviations detected for the target database audit trail.
	DeviationItems []TrailDeviationItem `mandatory:"false" json:"deviationItems"`
}

func (m TrailDeviationSummary) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m TrailDeviationSummary) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
