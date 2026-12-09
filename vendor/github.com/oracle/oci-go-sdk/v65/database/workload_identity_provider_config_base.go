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

// WorkloadIdentityProviderConfigBase The Workload Identity Configuration details to enable on the DB layer.
type WorkloadIdentityProviderConfigBase interface {

	// Whether workload identity configuration must be enabled or not.
	GetDesiredState() WorkloadIdentityProviderConfigBaseDesiredStateEnum
}

type workloadidentityproviderconfigbase struct {
	JsonData     []byte
	DesiredState WorkloadIdentityProviderConfigBaseDesiredStateEnum `mandatory:"true" json:"desiredState"`
	Provider     string                                             `json:"provider"`
}

// UnmarshalJSON unmarshals json
func (m *workloadidentityproviderconfigbase) UnmarshalJSON(data []byte) error {
	m.JsonData = data
	type Unmarshalerworkloadidentityproviderconfigbase workloadidentityproviderconfigbase
	s := struct {
		Model Unmarshalerworkloadidentityproviderconfigbase
	}{}
	err := json.Unmarshal(data, &s.Model)
	if err != nil {
		return err
	}
	m.DesiredState = s.Model.DesiredState
	m.Provider = s.Model.Provider

	return err
}

// UnmarshalPolymorphicJSON unmarshals polymorphic json
func (m *workloadidentityproviderconfigbase) UnmarshalPolymorphicJSON(data []byte) (interface{}, error) {

	if data == nil || string(data) == "null" {
		return nil, nil
	}

	var err error
	switch m.Provider {
	case "OCI":
		mm := OciWorkloadIdentityProviderConfig{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	default:
		common.Logf("Received unsupported enum value for WorkloadIdentityProviderConfigBase: %s.", m.Provider)
		return *m, nil
	}
}

// GetDesiredState returns DesiredState
func (m workloadidentityproviderconfigbase) GetDesiredState() WorkloadIdentityProviderConfigBaseDesiredStateEnum {
	return m.DesiredState
}

func (m workloadidentityproviderconfigbase) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m workloadidentityproviderconfigbase) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingWorkloadIdentityProviderConfigBaseDesiredStateEnum(string(m.DesiredState)); !ok && m.DesiredState != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for DesiredState: %s. Supported values are: %s.", m.DesiredState, strings.Join(GetWorkloadIdentityProviderConfigBaseDesiredStateEnumStringValues(), ",")))
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// WorkloadIdentityProviderConfigBaseDesiredStateEnum Enum with underlying type: string
type WorkloadIdentityProviderConfigBaseDesiredStateEnum string

// Set of constants representing the allowable values for WorkloadIdentityProviderConfigBaseDesiredStateEnum
const (
	WorkloadIdentityProviderConfigBaseDesiredStateEnabled  WorkloadIdentityProviderConfigBaseDesiredStateEnum = "ENABLED"
	WorkloadIdentityProviderConfigBaseDesiredStateDisabled WorkloadIdentityProviderConfigBaseDesiredStateEnum = "DISABLED"
)

var mappingWorkloadIdentityProviderConfigBaseDesiredStateEnum = map[string]WorkloadIdentityProviderConfigBaseDesiredStateEnum{
	"ENABLED":  WorkloadIdentityProviderConfigBaseDesiredStateEnabled,
	"DISABLED": WorkloadIdentityProviderConfigBaseDesiredStateDisabled,
}

var mappingWorkloadIdentityProviderConfigBaseDesiredStateEnumLowerCase = map[string]WorkloadIdentityProviderConfigBaseDesiredStateEnum{
	"enabled":  WorkloadIdentityProviderConfigBaseDesiredStateEnabled,
	"disabled": WorkloadIdentityProviderConfigBaseDesiredStateDisabled,
}

// GetWorkloadIdentityProviderConfigBaseDesiredStateEnumValues Enumerates the set of values for WorkloadIdentityProviderConfigBaseDesiredStateEnum
func GetWorkloadIdentityProviderConfigBaseDesiredStateEnumValues() []WorkloadIdentityProviderConfigBaseDesiredStateEnum {
	values := make([]WorkloadIdentityProviderConfigBaseDesiredStateEnum, 0)
	for _, v := range mappingWorkloadIdentityProviderConfigBaseDesiredStateEnum {
		values = append(values, v)
	}
	return values
}

// GetWorkloadIdentityProviderConfigBaseDesiredStateEnumStringValues Enumerates the set of values in String for WorkloadIdentityProviderConfigBaseDesiredStateEnum
func GetWorkloadIdentityProviderConfigBaseDesiredStateEnumStringValues() []string {
	return []string{
		"ENABLED",
		"DISABLED",
	}
}

// GetMappingWorkloadIdentityProviderConfigBaseDesiredStateEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingWorkloadIdentityProviderConfigBaseDesiredStateEnum(val string) (WorkloadIdentityProviderConfigBaseDesiredStateEnum, bool) {
	enum, ok := mappingWorkloadIdentityProviderConfigBaseDesiredStateEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}

// WorkloadIdentityProviderConfigBaseProviderEnum Enum with underlying type: string
type WorkloadIdentityProviderConfigBaseProviderEnum string

// Set of constants representing the allowable values for WorkloadIdentityProviderConfigBaseProviderEnum
const (
	WorkloadIdentityProviderConfigBaseProviderOci WorkloadIdentityProviderConfigBaseProviderEnum = "OCI"
)

var mappingWorkloadIdentityProviderConfigBaseProviderEnum = map[string]WorkloadIdentityProviderConfigBaseProviderEnum{
	"OCI": WorkloadIdentityProviderConfigBaseProviderOci,
}

var mappingWorkloadIdentityProviderConfigBaseProviderEnumLowerCase = map[string]WorkloadIdentityProviderConfigBaseProviderEnum{
	"oci": WorkloadIdentityProviderConfigBaseProviderOci,
}

// GetWorkloadIdentityProviderConfigBaseProviderEnumValues Enumerates the set of values for WorkloadIdentityProviderConfigBaseProviderEnum
func GetWorkloadIdentityProviderConfigBaseProviderEnumValues() []WorkloadIdentityProviderConfigBaseProviderEnum {
	values := make([]WorkloadIdentityProviderConfigBaseProviderEnum, 0)
	for _, v := range mappingWorkloadIdentityProviderConfigBaseProviderEnum {
		values = append(values, v)
	}
	return values
}

// GetWorkloadIdentityProviderConfigBaseProviderEnumStringValues Enumerates the set of values in String for WorkloadIdentityProviderConfigBaseProviderEnum
func GetWorkloadIdentityProviderConfigBaseProviderEnumStringValues() []string {
	return []string{
		"OCI",
	}
}

// GetMappingWorkloadIdentityProviderConfigBaseProviderEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingWorkloadIdentityProviderConfigBaseProviderEnum(val string) (WorkloadIdentityProviderConfigBaseProviderEnum, bool) {
	enum, ok := mappingWorkloadIdentityProviderConfigBaseProviderEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
