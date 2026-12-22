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

// AdbConnectionDetails The ADB connections details
type AdbConnectionDetails struct {

	// The ADB Connection Identifier. Value can only contain upper case letters, underscore, and numbers. It should begin with upper case letter or underscore.
	ConnectionIdentifier *string `mandatory:"false" json:"connectionIdentifier"`

	// The user name for the connection.
	Username *string `mandatory:"false" json:"username"`

	// The OCI vault secret OCID for the username password.
	PasswordId *string `mandatory:"false" json:"passwordId"`

	// The ADB instance service name.
	TnsAlias *string `mandatory:"false" json:"tnsAlias"`
}

func (m AdbConnectionDetails) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m AdbConnectionDetails) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
