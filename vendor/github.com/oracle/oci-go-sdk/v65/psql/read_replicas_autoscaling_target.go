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

// ReadReplicasAutoscalingTarget Autoscaling capacity and policies for the read replicas scaling target.
type ReadReplicasAutoscalingTarget struct {
	Capacity *ReadReplicasAutoscalingTargetCapacity `mandatory:"true" json:"capacity"`

	// Threshold and scheduled policies for this target. The target supports at most eight
	// policies: up to one threshold policy for each supported metric (currently CPU_UTILIZATION
	// and DATABASE_CONNECTIONS), and up to six scheduled policies. On update, this list replaces
	// the existing policies. An empty list removes all policies for the target and causes no
	// scaling actions.
	Policies []AutoscalingPolicyDetails `mandatory:"true" json:"policies"`
}

func (m ReadReplicasAutoscalingTarget) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m ReadReplicasAutoscalingTarget) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// MarshalJSON marshals to json representation
func (m ReadReplicasAutoscalingTarget) MarshalJSON() (buff []byte, e error) {
	type MarshalTypeReadReplicasAutoscalingTarget ReadReplicasAutoscalingTarget
	s := struct {
		DiscriminatorParam string `json:"scalingTarget"`
		MarshalTypeReadReplicasAutoscalingTarget
	}{
		"READ_REPLICAS",
		(MarshalTypeReadReplicasAutoscalingTarget)(m),
	}

	return json.Marshal(&s)
}

// UnmarshalJSON unmarshals from json
func (m *ReadReplicasAutoscalingTarget) UnmarshalJSON(data []byte) (e error) {
	model := struct {
		Capacity *ReadReplicasAutoscalingTargetCapacity `json:"capacity"`
		Policies []autoscalingpolicydetails             `json:"policies"`
	}{}

	e = json.Unmarshal(data, &model)
	if e != nil {
		return
	}
	var nn interface{}
	m.Capacity = model.Capacity

	m.Policies = make([]AutoscalingPolicyDetails, len(model.Policies))
	for i, n := range model.Policies {
		nn, e = n.UnmarshalPolymorphicJSON(n.JsonData)
		if e != nil {
			return e
		}
		if nn != nil {
			m.Policies[i] = nn.(AutoscalingPolicyDetails)
		} else {
			m.Policies[i] = nil
		}
	}
	return
}
