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

// TrailDeviationItem Details of a trail deviations for a target database audit trail.
type TrailDeviationItem struct {

	// The type of deviation detected for the target database audit trail.
	DeviationType TrailDeviationTypeEnum `mandatory:"false" json:"deviationType,omitempty"`

	// Details about the deviation.
	DeviationDetails *string `mandatory:"false" json:"deviationDetails"`

	// The effective audit collection start time on the target database audit trail, in the format defined by RFC3339.
	AuditCollectionStartTime *common.SDKTime `mandatory:"false" json:"auditCollectionStartTime"`

	// The OCIDs of the target database group audit trails whose intent matches the effective audit collection start time.
	AuditCollectionStartTimeSources []string `mandatory:"false" json:"auditCollectionStartTimeSources"`

	// The effective status of the target database audit trail.
	Status AuditTrailStatusEnum `mandatory:"false" json:"status,omitempty"`

	// The OCIDs of the target database group audit trails whose intent matches the effective audit trail status.
	StatusSources []string `mandatory:"false" json:"statusSources"`

	// Indicates whether auto purge is enabled on the target database audit trail.
	IsAutoPurgeEnabled *bool `mandatory:"false" json:"isAutoPurgeEnabled"`

	// The OCIDs of the target database group audit trails whose intent matches the effective auto purge setting.
	AutoPurgeSources []string `mandatory:"false" json:"autoPurgeSources"`

	// Indicates whether Data Safe updates the last archive time on the target database.
	CanUpdateLastArchiveTimeOnTarget *bool `mandatory:"false" json:"canUpdateLastArchiveTimeOnTarget"`

	// The OCIDs of the target database group audit trails whose intent matches the effective last archive time update setting.
	UpdateLastArchiveTimeSources []string `mandatory:"false" json:"updateLastArchiveTimeSources"`
}

func (m TrailDeviationItem) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m TrailDeviationItem) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if _, ok := GetMappingTrailDeviationTypeEnum(string(m.DeviationType)); !ok && m.DeviationType != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for DeviationType: %s. Supported values are: %s.", m.DeviationType, strings.Join(GetTrailDeviationTypeEnumStringValues(), ",")))
	}
	if _, ok := GetMappingAuditTrailStatusEnum(string(m.Status)); !ok && m.Status != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Status: %s. Supported values are: %s.", m.Status, strings.Join(GetAuditTrailStatusEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
