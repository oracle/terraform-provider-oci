// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// Load Balancing API
//
// API for the Load Balancing service. Use this API to manage load balancers, backend sets, and related items. For more
// information, see Overview of Load Balancing (https://docs.oracle.com/iaas/Content/Balance/Concepts/balanceoverview.htm).
//

package loadbalancer

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// UpdateIcmpConfigDetails Configuration details for updating the backend set that controls whether the load balancer
// responds to ICMP echo (ping) requests.
type UpdateIcmpConfigDetails struct {

	// The list of backend set names that control whether the load balancer responds to ICMP
	// echo (ping) requests. Ping requests are commonly used to verify that a network endpoint
	// is reachable.
	// The current API supports specifying at most one backend set name.
	// A non-empty list configures or replaces the backend set used to control ping response
	// behavior. The backend set must exist on the load balancer and be reachable through the
	// effective data path of at least one listener. The effective data path includes a listener's
	// default backend set, path route set, or routing policy.
	// If this field is omitted or null, the existing ICMP backend set configuration is preserved.
	// Specify an empty list (`[]`) to clear the configuration. After the configuration is cleared,
	// the load balancer uses its default ping response behavior.
	// Clearing the configuration does not require backend set existence or listener reachability
	// validation.
	// After the configuration is accepted, the Load Balancer service evaluates backend health at
	// runtime to determine whether to respond to ping requests.
	// Example: `["example_backend_set"]`
	IcmpBackendSetNames []string `mandatory:"false" json:"icmpBackendSetNames"`
}

func (m UpdateIcmpConfigDetails) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m UpdateIcmpConfigDetails) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
