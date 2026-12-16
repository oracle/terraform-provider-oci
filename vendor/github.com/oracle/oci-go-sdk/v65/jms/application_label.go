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

// ApplicationLabel A label assigned to an application or deployed application.
type ApplicationLabel struct {

	// The name of the label.
	DisplayName *string `mandatory:"true" json:"displayName"`

	// Indicates whether the label is manual or rule based.
	Assignment ApplicationLabelAssignmentEnum `mandatory:"true" json:"assignment"`

	// The description of the label.
	Description *string `mandatory:"false" json:"description"`
}

func (m ApplicationLabel) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m ApplicationLabel) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingApplicationLabelAssignmentEnum(string(m.Assignment)); !ok && m.Assignment != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Assignment: %s. Supported values are: %s.", m.Assignment, strings.Join(GetApplicationLabelAssignmentEnumStringValues(), ",")))
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// ApplicationLabelAssignmentEnum Enum with underlying type: string
type ApplicationLabelAssignmentEnum string

// Set of constants representing the allowable values for ApplicationLabelAssignmentEnum
const (
	ApplicationLabelAssignmentManual    ApplicationLabelAssignmentEnum = "MANUAL"
	ApplicationLabelAssignmentRuleBased ApplicationLabelAssignmentEnum = "RULE_BASED"
)

var mappingApplicationLabelAssignmentEnum = map[string]ApplicationLabelAssignmentEnum{
	"MANUAL":     ApplicationLabelAssignmentManual,
	"RULE_BASED": ApplicationLabelAssignmentRuleBased,
}

var mappingApplicationLabelAssignmentEnumLowerCase = map[string]ApplicationLabelAssignmentEnum{
	"manual":     ApplicationLabelAssignmentManual,
	"rule_based": ApplicationLabelAssignmentRuleBased,
}

// GetApplicationLabelAssignmentEnumValues Enumerates the set of values for ApplicationLabelAssignmentEnum
func GetApplicationLabelAssignmentEnumValues() []ApplicationLabelAssignmentEnum {
	values := make([]ApplicationLabelAssignmentEnum, 0)
	for _, v := range mappingApplicationLabelAssignmentEnum {
		values = append(values, v)
	}
	return values
}

// GetApplicationLabelAssignmentEnumStringValues Enumerates the set of values in String for ApplicationLabelAssignmentEnum
func GetApplicationLabelAssignmentEnumStringValues() []string {
	return []string{
		"MANUAL",
		"RULE_BASED",
	}
}

// GetMappingApplicationLabelAssignmentEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingApplicationLabelAssignmentEnum(val string) (ApplicationLabelAssignmentEnum, bool) {
	enum, ok := mappingApplicationLabelAssignmentEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
