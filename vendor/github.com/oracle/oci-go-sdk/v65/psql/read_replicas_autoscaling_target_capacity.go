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

// ReadReplicasAutoscalingTargetCapacity Minimum and maximum read replica capacity for an autoscaling target. All read replicas,
// including customer-created replicas, count toward these bounds. The minimum count must not
// exceed the maximum count.
type ReadReplicasAutoscalingTargetCapacity struct {

	// The minimum number of read replicas allowed for this target.
	MinimumCount *int `mandatory:"true" json:"minimumCount"`

	// The maximum read replica capacity used for future autoscaling actions. A database system
	// may already have more read replicas than this value; in that case, autoscaling does not
	// add replicas while the current count is at or above the maximum. Scale-in removes only
	// autoscaling-created replicas and never removes customer-created replicas.
	MaximumCount *int `mandatory:"true" json:"maximumCount"`
}

func (m ReadReplicasAutoscalingTargetCapacity) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m ReadReplicasAutoscalingTargetCapacity) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
