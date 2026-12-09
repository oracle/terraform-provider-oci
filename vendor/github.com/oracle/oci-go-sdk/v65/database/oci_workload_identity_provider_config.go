// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// Database Service API
//
// The API for the Database Service. Use this API to manage resources such as databases and DB Systems. For more information, see Overview of the Database Service (https://docs.oracle.com/iaas/Content/Database/Concepts/databaseoverview.htm).
//

package database

import (
	"encoding/json"
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// OciWorkloadIdentityProviderConfig The Workload Identity Configuration for OCI details to enable on the DB layer.
type OciWorkloadIdentityProviderConfig struct {

	// Whether workload identity configuration must be enabled or not.
	DesiredState WorkloadIdentityProviderConfigBaseDesiredStateEnum `mandatory:"true" json:"desiredState"`
}

// GetDesiredState returns DesiredState
func (m OciWorkloadIdentityProviderConfig) GetDesiredState() WorkloadIdentityProviderConfigBaseDesiredStateEnum {
	return m.DesiredState
}

func (m OciWorkloadIdentityProviderConfig) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m OciWorkloadIdentityProviderConfig) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if _, ok := GetMappingWorkloadIdentityProviderConfigBaseDesiredStateEnum(string(m.DesiredState)); !ok && m.DesiredState != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for DesiredState: %s. Supported values are: %s.", m.DesiredState, strings.Join(GetWorkloadIdentityProviderConfigBaseDesiredStateEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// MarshalJSON marshals to json representation
func (m OciWorkloadIdentityProviderConfig) MarshalJSON() (buff []byte, e error) {
	type MarshalTypeOciWorkloadIdentityProviderConfig OciWorkloadIdentityProviderConfig
	s := struct {
		DiscriminatorParam string `json:"provider"`
		MarshalTypeOciWorkloadIdentityProviderConfig
	}{
		"OCI",
		(MarshalTypeOciWorkloadIdentityProviderConfig)(m),
	}

	return json.Marshal(&s)
}
