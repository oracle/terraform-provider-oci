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

// AutoscalingPolicy Autoscaling configuration for the database system. Autoscaling evaluates only when this
// policy and the applicable target policy are enabled. Disabling this policy preserves the
// configured targets and target policies. The database system reader endpoint must already be
// enabled or be enabled in the same create or update request before autoscaling can be enabled.
// When supplied in an update, this object replaces the existing autoscaling configuration.
type AutoscalingPolicy struct {

	// Specifies whether autoscaling policy evaluation is enabled for the database system.
	IsEnabled *bool `mandatory:"true" json:"isEnabled"`

	// Autoscaling targets configured for the database system. The service supports the
	// READ_REPLICAS scaling target.
	Targets []AutoscalingTarget `mandatory:"true" json:"targets"`
}

func (m AutoscalingPolicy) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m AutoscalingPolicy) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// UnmarshalJSON unmarshals from json
func (m *AutoscalingPolicy) UnmarshalJSON(data []byte) (e error) {
	model := struct {
		IsEnabled *bool               `json:"isEnabled"`
		Targets   []autoscalingtarget `json:"targets"`
	}{}

	e = json.Unmarshal(data, &model)
	if e != nil {
		return
	}
	var nn interface{}
	m.IsEnabled = model.IsEnabled

	m.Targets = make([]AutoscalingTarget, len(model.Targets))
	for i, n := range model.Targets {
		nn, e = n.UnmarshalPolymorphicJSON(n.JsonData)
		if e != nil {
			return e
		}
		if nn != nil {
			m.Targets[i] = nn.(AutoscalingTarget)
		} else {
			m.Targets[i] = nil
		}
	}
	return
}
