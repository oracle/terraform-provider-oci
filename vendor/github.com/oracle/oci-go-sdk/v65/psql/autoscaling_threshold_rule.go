// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// PGSQL Control Plane API
//
// Use the OCI Database with PostgreSQL API to manage resources such as database systems, database nodes, backups, and configurations.
// For information, see the user guide documentation for the service (https://docs.oracle.com/iaas/Content/postgresql/home.htm).
//

package psql

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// AutoscalingThresholdRule A direction-specific threshold rule. SCALE_OUT rules must use GTE and SCALE_IN rules must use
// LTE. The service validates threshold values against the configured metric.
type AutoscalingThresholdRule struct {

	// The direction in which read replica capacity changes when this rule fires.
	Direction AutoscalingThresholdRuleDirectionEnum `mandatory:"true" json:"direction"`

	// The comparison applied between the metric value and threshold.
	Operator AutoscalingThresholdRuleOperatorEnum `mandatory:"true" json:"operator"`

	// The metric value at which this rule becomes eligible to fire.
	Threshold *float64 `mandatory:"true" json:"threshold"`

	// The number of read replicas to add or remove when this rule fires.
	AdjustmentCount *int `mandatory:"true" json:"adjustmentCount"`

	// The duration for which the threshold condition must remain true before the rule is
	// eligible to fire. This duration maps to the OCI Monitoring alarm pending duration.
	EvaluationWindowInSeconds *int `mandatory:"false" json:"evaluationWindowInSeconds"`

	// The direction-specific interval after a successful scaling workflow during which this
	// rule cannot trigger another action. Cooldown in one direction does not block the other
	// direction, and scheduled policies do not use cooldown.
	CoolDownInSeconds *int `mandatory:"false" json:"coolDownInSeconds"`
}

func (m AutoscalingThresholdRule) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m AutoscalingThresholdRule) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingAutoscalingThresholdRuleDirectionEnum(string(m.Direction)); !ok && m.Direction != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Direction: %s. Supported values are: %s.", m.Direction, strings.Join(GetAutoscalingThresholdRuleDirectionEnumStringValues(), ",")))
	}
	if _, ok := GetMappingAutoscalingThresholdRuleOperatorEnum(string(m.Operator)); !ok && m.Operator != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Operator: %s. Supported values are: %s.", m.Operator, strings.Join(GetAutoscalingThresholdRuleOperatorEnumStringValues(), ",")))
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// AutoscalingThresholdRuleDirectionEnum Enum with underlying type: string
type AutoscalingThresholdRuleDirectionEnum string

// Set of constants representing the allowable values for AutoscalingThresholdRuleDirectionEnum
const (
	AutoscalingThresholdRuleDirectionOut AutoscalingThresholdRuleDirectionEnum = "SCALE_OUT"
	AutoscalingThresholdRuleDirectionIn  AutoscalingThresholdRuleDirectionEnum = "SCALE_IN"
)

var mappingAutoscalingThresholdRuleDirectionEnum = map[string]AutoscalingThresholdRuleDirectionEnum{
	"SCALE_OUT": AutoscalingThresholdRuleDirectionOut,
	"SCALE_IN":  AutoscalingThresholdRuleDirectionIn,
}

var mappingAutoscalingThresholdRuleDirectionEnumLowerCase = map[string]AutoscalingThresholdRuleDirectionEnum{
	"scale_out": AutoscalingThresholdRuleDirectionOut,
	"scale_in":  AutoscalingThresholdRuleDirectionIn,
}

// GetAutoscalingThresholdRuleDirectionEnumValues Enumerates the set of values for AutoscalingThresholdRuleDirectionEnum
func GetAutoscalingThresholdRuleDirectionEnumValues() []AutoscalingThresholdRuleDirectionEnum {
	values := make([]AutoscalingThresholdRuleDirectionEnum, 0)
	for _, v := range mappingAutoscalingThresholdRuleDirectionEnum {
		values = append(values, v)
	}
	return values
}

// GetAutoscalingThresholdRuleDirectionEnumStringValues Enumerates the set of values in String for AutoscalingThresholdRuleDirectionEnum
func GetAutoscalingThresholdRuleDirectionEnumStringValues() []string {
	return []string{
		"SCALE_OUT",
		"SCALE_IN",
	}
}

// GetMappingAutoscalingThresholdRuleDirectionEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingAutoscalingThresholdRuleDirectionEnum(val string) (AutoscalingThresholdRuleDirectionEnum, bool) {
	enum, ok := mappingAutoscalingThresholdRuleDirectionEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}

// AutoscalingThresholdRuleOperatorEnum Enum with underlying type: string
type AutoscalingThresholdRuleOperatorEnum string

// Set of constants representing the allowable values for AutoscalingThresholdRuleOperatorEnum
const (
	AutoscalingThresholdRuleOperatorGte AutoscalingThresholdRuleOperatorEnum = "GTE"
	AutoscalingThresholdRuleOperatorLte AutoscalingThresholdRuleOperatorEnum = "LTE"
)

var mappingAutoscalingThresholdRuleOperatorEnum = map[string]AutoscalingThresholdRuleOperatorEnum{
	"GTE": AutoscalingThresholdRuleOperatorGte,
	"LTE": AutoscalingThresholdRuleOperatorLte,
}

var mappingAutoscalingThresholdRuleOperatorEnumLowerCase = map[string]AutoscalingThresholdRuleOperatorEnum{
	"gte": AutoscalingThresholdRuleOperatorGte,
	"lte": AutoscalingThresholdRuleOperatorLte,
}

// GetAutoscalingThresholdRuleOperatorEnumValues Enumerates the set of values for AutoscalingThresholdRuleOperatorEnum
func GetAutoscalingThresholdRuleOperatorEnumValues() []AutoscalingThresholdRuleOperatorEnum {
	values := make([]AutoscalingThresholdRuleOperatorEnum, 0)
	for _, v := range mappingAutoscalingThresholdRuleOperatorEnum {
		values = append(values, v)
	}
	return values
}

// GetAutoscalingThresholdRuleOperatorEnumStringValues Enumerates the set of values in String for AutoscalingThresholdRuleOperatorEnum
func GetAutoscalingThresholdRuleOperatorEnumStringValues() []string {
	return []string{
		"GTE",
		"LTE",
	}
}

// GetMappingAutoscalingThresholdRuleOperatorEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingAutoscalingThresholdRuleOperatorEnum(val string) (AutoscalingThresholdRuleOperatorEnum, bool) {
	enum, ok := mappingAutoscalingThresholdRuleOperatorEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
