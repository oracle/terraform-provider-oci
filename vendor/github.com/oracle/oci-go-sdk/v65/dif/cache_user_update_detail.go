// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// DataIntelligences Control Plane API
//
// Use the DataIntelligences Control Plane API to manage dataIntelligences.
//

package dif

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// CacheUserUpdateDetail Mutable OCI Cache user properties. A new Cache user is created when its instanceId does not exist in the Stack.
type CacheUserUpdateDetail struct {

	// Identifier of the Cache user. It can contain up to 255 characters.
	InstanceId *string `mandatory:"true" json:"instanceId"`

	AuthenticationMode *CacheUserAuthenticationMode `mandatory:"false" json:"authenticationMode"`

	// Redis ACL rules applied to the Cache user.
	AclString *string `mandatory:"false" json:"aclString"`

	// OCI Cache user status.
	Status CacheUserStatusEnum `mandatory:"false" json:"status,omitempty"`
}

func (m CacheUserUpdateDetail) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m CacheUserUpdateDetail) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if _, ok := GetMappingCacheUserStatusEnum(string(m.Status)); !ok && m.Status != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Status: %s. Supported values are: %s.", m.Status, strings.Join(GetCacheUserStatusEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
