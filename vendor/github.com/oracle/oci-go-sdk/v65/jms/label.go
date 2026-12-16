// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// Java Management Service Fleets API
//
// The APIs for the Fleet Management (https://docs.oracle.com/en-us/iaas/jms/doc/fleet-management.html) feature of Java Management Service to monitor and manage the usage of Java in your enterprise. Use these APIs to manage fleets, configure managed instances to report to fleets, and gain insights into the Java workloads running on these instances by carrying out basic and advanced features.
// The Java Management Service Fleets API provides both IPv4 and dual-stack (IPv4 and IPv6) endpoints.
// Use the IPv4 endpoint if your environment supports IPv4 only.
// Use the dual-stack endpoint if you want to connect over IPv6 while maintaining compatibility with IPv4.
// Dual-stack endpoints are identified by .ds. in the endpoint hostname.
//

package jms

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// Label The details of a label in a fleet.
type Label struct {

	// The UUID unique identifier of the label.
	LabelKey *string `mandatory:"true" json:"labelKey"`

	// The name of the label.
	// The name must be unique within the fleet and must not contain a comma.
	DisplayName *string `mandatory:"true" json:"displayName"`

	// The creation date and time of the label (formatted according to RFC3339).
	TimeCreated *common.SDKTime `mandatory:"true" json:"timeCreated"`

	// The date and time the label was last modified (formatted according to RFC3339).
	TimeLastModified *common.SDKTime `mandatory:"true" json:"timeLastModified"`

	// The OCID (https://docs.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the fleet that contains the label.
	FleetId *string `mandatory:"false" json:"fleetId"`

	// The description of the label.
	Description *string `mandatory:"false" json:"description"`

	// The label matching rule sets.
	// If null, this label is manually assigned.
	RuleSets []LabelRuleSet `mandatory:"false" json:"ruleSets"`

	// The count of applications assigned to the label.
	AssignedApplicationCount *int `mandatory:"false" json:"assignedApplicationCount"`

	// The count of deployed applications assigned to the label.
	AssignedDeployedApplicationCount *int `mandatory:"false" json:"assignedDeployedApplicationCount"`
}

func (m Label) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m Label) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
