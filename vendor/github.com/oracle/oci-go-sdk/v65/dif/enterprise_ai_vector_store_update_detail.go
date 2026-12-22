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

// EnterpriseAiVectorStoreUpdateDetail Vector store configuration to update for Enterprise AI projects. If no vector store exists, this object follows EnterpriseAiVectorStore create validation. If a vector store exists, dataSourceType must be omitted and updates are allowed only for STRUCTURED vector stores. Existing vector store connection IDs are immutable.
type EnterpriseAiVectorStoreUpdateDetail struct {

	// Used only when creating a missing vector store through update. Rejected when a vector store already exists.
	DataSourceType DataSourceTypeEnum `mandatory:"false" json:"dataSourceType,omitempty"`

	// Required for STRUCTURED create-through-update. Cannot be updated for an existing vector store. Not allowed for UNSTRUCTURED create-through-update.
	QueryingConnectionId *string `mandatory:"false" json:"queryingConnectionId"`

	// Required for STRUCTURED create-through-update. Cannot be updated for an existing vector store. Not allowed for UNSTRUCTURED create-through-update.
	EnrichmentConnectionId *string `mandatory:"false" json:"enrichmentConnectionId"`

	// Optional for STRUCTURED create-through-update and existing STRUCTURED updates. Not allowed for UNSTRUCTURED create-through-update.
	RefreshSchedule *string `mandatory:"false" json:"refreshSchedule"`

	// Required for STRUCTURED create-through-update. Optional for existing STRUCTURED updates. Not allowed for UNSTRUCTURED create-through-update.
	Schemas []string `mandatory:"false" json:"schemas"`
}

func (m EnterpriseAiVectorStoreUpdateDetail) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m EnterpriseAiVectorStoreUpdateDetail) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if _, ok := GetMappingDataSourceTypeEnum(string(m.DataSourceType)); !ok && m.DataSourceType != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for DataSourceType: %s. Supported values are: %s.", m.DataSourceType, strings.Join(GetDataSourceTypeEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
