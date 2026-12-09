// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// Oracle Database Autonomous Recovery Service API
//
// Use Oracle Database Autonomous Recovery Service API to manage Protected Databases.
//

package recovery

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// ProtectedDatabaseAnalyticsMetadata Additional protection policy information returned when `groupBy` includes `protectionPolicyId`.
// For example: `{"displayName": "Silver", "retentionDays": 35, "isPredefinedPolicy": true}`.
type ProtectedDatabaseAnalyticsMetadata struct {

	// The display name of the protection policy.
	DisplayName *string `mandatory:"false" json:"displayName"`

	// The number of days the protection policy retains backups.
	RetentionDays *int `mandatory:"false" json:"retentionDays"`

	// Whether the protection policy is Oracle-defined.
	IsPredefinedPolicy *bool `mandatory:"false" json:"isPredefinedPolicy"`
}

func (m ProtectedDatabaseAnalyticsMetadata) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m ProtectedDatabaseAnalyticsMetadata) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
