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

// ScheduledAutoscalingPolicy A point-in-time scheduled autoscaling action. The target capacity remains the active
// scheduled baseline until another valid scheduled action or policy update changes it.
type ScheduledAutoscalingPolicy struct {

	// A user-friendly name for the autoscaling policy.
	DisplayName *string `mandatory:"true" json:"displayName"`

	// Specifies whether this target policy is evaluated. The policy is effective only when
	// both this value and the parent autoscaling policy's isEnabled value are true.
	IsEnabled *bool `mandatory:"true" json:"isEnabled"`

	// The read replica count applied when this policy fires. The value must be within the
	// target's configured minimumCount and maximumCount, inclusive.
	TargetCapacity *int `mandatory:"true" json:"targetCapacity"`

	ExecutionSchedule *AutoscalingExecutionSchedule `mandatory:"true" json:"executionSchedule"`
}

// GetDisplayName returns DisplayName
func (m ScheduledAutoscalingPolicy) GetDisplayName() *string {
	return m.DisplayName
}

// GetIsEnabled returns IsEnabled
func (m ScheduledAutoscalingPolicy) GetIsEnabled() *bool {
	return m.IsEnabled
}

func (m ScheduledAutoscalingPolicy) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m ScheduledAutoscalingPolicy) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// MarshalJSON marshals to json representation
func (m ScheduledAutoscalingPolicy) MarshalJSON() (buff []byte, e error) {
	type MarshalTypeScheduledAutoscalingPolicy ScheduledAutoscalingPolicy
	s := struct {
		DiscriminatorParam string `json:"policyType"`
		MarshalTypeScheduledAutoscalingPolicy
	}{
		"SCHEDULED",
		(MarshalTypeScheduledAutoscalingPolicy)(m),
	}

	return json.Marshal(&s)
}
