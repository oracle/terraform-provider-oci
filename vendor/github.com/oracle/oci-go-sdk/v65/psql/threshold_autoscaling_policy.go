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
	"encoding/json"
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// ThresholdAutoscalingPolicy An autoscaling policy that evaluates one predefined read replica metric. The service permits at
// most one threshold policy for each predefined metric.
type ThresholdAutoscalingPolicy struct {

	// A user-friendly name for the autoscaling policy.
	DisplayName *string `mandatory:"true" json:"displayName"`

	// Specifies whether this target policy is evaluated. The policy is effective only when
	// both this value and the parent autoscaling policy's isEnabled value are true.
	IsEnabled *bool `mandatory:"true" json:"isEnabled"`

	Metric *AutoscalingMetric `mandatory:"true" json:"metric"`

	// Direction-specific threshold rules for this policy. Exactly one SCALE_OUT rule is
	// required and one SCALE_IN rule is optional. Duplicate directions are not allowed.
	// When both rules are present, the SCALE_IN threshold must be strictly less than the
	// SCALE_OUT threshold.
	// Scheduled policies do not use rules.
	Rules []AutoscalingThresholdRule `mandatory:"true" json:"rules"`
}

// GetDisplayName returns DisplayName
func (m ThresholdAutoscalingPolicy) GetDisplayName() *string {
	return m.DisplayName
}

// GetIsEnabled returns IsEnabled
func (m ThresholdAutoscalingPolicy) GetIsEnabled() *bool {
	return m.IsEnabled
}

func (m ThresholdAutoscalingPolicy) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m ThresholdAutoscalingPolicy) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// MarshalJSON marshals to json representation
func (m ThresholdAutoscalingPolicy) MarshalJSON() (buff []byte, e error) {
	type MarshalTypeThresholdAutoscalingPolicy ThresholdAutoscalingPolicy
	s := struct {
		DiscriminatorParam string `json:"policyType"`
		MarshalTypeThresholdAutoscalingPolicy
	}{
		"THRESHOLD",
		(MarshalTypeThresholdAutoscalingPolicy)(m),
	}

	return json.Marshal(&s)
}
