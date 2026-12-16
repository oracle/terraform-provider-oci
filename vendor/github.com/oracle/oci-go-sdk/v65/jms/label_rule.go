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

// LabelRule A single rule used to match applications to a label.
type LabelRule struct {

	// The application attribute used by the rule.
	Attribute LabelRuleAttributeEnum `mandatory:"true" json:"attribute"`

	// The operator used by the rule.
	// `GLOB` supports the following wildcards:
	// * `*` matches one or more characters.
	// * `?` matches exactly one character.
	Operator LabelRuleOperatorEnum `mandatory:"true" json:"operator"`

	// The value compared by the rule.
	Value *string `mandatory:"true" json:"value"`
}

func (m LabelRule) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m LabelRule) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingLabelRuleAttributeEnum(string(m.Attribute)); !ok && m.Attribute != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Attribute: %s. Supported values are: %s.", m.Attribute, strings.Join(GetLabelRuleAttributeEnumStringValues(), ",")))
	}
	if _, ok := GetMappingLabelRuleOperatorEnum(string(m.Operator)); !ok && m.Operator != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Operator: %s. Supported values are: %s.", m.Operator, strings.Join(GetLabelRuleOperatorEnumStringValues(), ",")))
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// LabelRuleAttributeEnum Enum with underlying type: string
type LabelRuleAttributeEnum string

// Set of constants representing the allowable values for LabelRuleAttributeEnum
const (
	LabelRuleAttributeName LabelRuleAttributeEnum = "NAME"
)

var mappingLabelRuleAttributeEnum = map[string]LabelRuleAttributeEnum{
	"NAME": LabelRuleAttributeName,
}

var mappingLabelRuleAttributeEnumLowerCase = map[string]LabelRuleAttributeEnum{
	"name": LabelRuleAttributeName,
}

// GetLabelRuleAttributeEnumValues Enumerates the set of values for LabelRuleAttributeEnum
func GetLabelRuleAttributeEnumValues() []LabelRuleAttributeEnum {
	values := make([]LabelRuleAttributeEnum, 0)
	for _, v := range mappingLabelRuleAttributeEnum {
		values = append(values, v)
	}
	return values
}

// GetLabelRuleAttributeEnumStringValues Enumerates the set of values in String for LabelRuleAttributeEnum
func GetLabelRuleAttributeEnumStringValues() []string {
	return []string{
		"NAME",
	}
}

// GetMappingLabelRuleAttributeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingLabelRuleAttributeEnum(val string) (LabelRuleAttributeEnum, bool) {
	enum, ok := mappingLabelRuleAttributeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}

// LabelRuleOperatorEnum Enum with underlying type: string
type LabelRuleOperatorEnum string

// Set of constants representing the allowable values for LabelRuleOperatorEnum
const (
	LabelRuleOperatorEquals     LabelRuleOperatorEnum = "EQUALS"
	LabelRuleOperatorStartsWith LabelRuleOperatorEnum = "STARTS_WITH"
	LabelRuleOperatorContains   LabelRuleOperatorEnum = "CONTAINS"
	LabelRuleOperatorGlob       LabelRuleOperatorEnum = "GLOB"
)

var mappingLabelRuleOperatorEnum = map[string]LabelRuleOperatorEnum{
	"EQUALS":      LabelRuleOperatorEquals,
	"STARTS_WITH": LabelRuleOperatorStartsWith,
	"CONTAINS":    LabelRuleOperatorContains,
	"GLOB":        LabelRuleOperatorGlob,
}

var mappingLabelRuleOperatorEnumLowerCase = map[string]LabelRuleOperatorEnum{
	"equals":      LabelRuleOperatorEquals,
	"starts_with": LabelRuleOperatorStartsWith,
	"contains":    LabelRuleOperatorContains,
	"glob":        LabelRuleOperatorGlob,
}

// GetLabelRuleOperatorEnumValues Enumerates the set of values for LabelRuleOperatorEnum
func GetLabelRuleOperatorEnumValues() []LabelRuleOperatorEnum {
	values := make([]LabelRuleOperatorEnum, 0)
	for _, v := range mappingLabelRuleOperatorEnum {
		values = append(values, v)
	}
	return values
}

// GetLabelRuleOperatorEnumStringValues Enumerates the set of values in String for LabelRuleOperatorEnum
func GetLabelRuleOperatorEnumStringValues() []string {
	return []string{
		"EQUALS",
		"STARTS_WITH",
		"CONTAINS",
		"GLOB",
	}
}

// GetMappingLabelRuleOperatorEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingLabelRuleOperatorEnum(val string) (LabelRuleOperatorEnum, bool) {
	enum, ok := mappingLabelRuleOperatorEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
