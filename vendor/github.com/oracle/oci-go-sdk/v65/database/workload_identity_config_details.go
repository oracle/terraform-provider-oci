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

// WorkloadIdentityConfigDetails The Workload Identity Configuration details to enable on the DB layer.
type WorkloadIdentityConfigDetails struct {

	// Zero or more cloud provider workload identity configurations for this PDB.
	ProviderConfigs []WorkloadIdentityProviderConfigBase `mandatory:"false" json:"providerConfigs"`
}

func (m WorkloadIdentityConfigDetails) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m WorkloadIdentityConfigDetails) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// UnmarshalJSON unmarshals from json
func (m *WorkloadIdentityConfigDetails) UnmarshalJSON(data []byte) (e error) {
	model := struct {
		ProviderConfigs []workloadidentityproviderconfigbase `json:"providerConfigs"`
	}{}

	e = json.Unmarshal(data, &model)
	if e != nil {
		return
	}
	var nn interface{}
	m.ProviderConfigs = make([]WorkloadIdentityProviderConfigBase, len(model.ProviderConfigs))
	for i, n := range model.ProviderConfigs {
		nn, e = n.UnmarshalPolymorphicJSON(n.JsonData)
		if e != nil {
			return e
		}
		if nn != nil {
			m.ProviderConfigs[i] = nn.(WorkloadIdentityProviderConfigBase)
		} else {
			m.ProviderConfigs[i] = nil
		}
	}
	return
}
