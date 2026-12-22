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

// EnterpriseAiVectorStore Vector store configuration for Enterprise AI projects.
type EnterpriseAiVectorStore struct {

	// Defines the data source that the semantic model connects to.
	DataSourceType DataSourceTypeEnum `mandatory:"true" json:"dataSourceType"`

	// Required when dataSourceType is STRUCTURED. Not allowed when dataSourceType is UNSTRUCTURED.
	QueryingConnectionId *string `mandatory:"false" json:"queryingConnectionId"`

	// Required when dataSourceType is STRUCTURED. Not allowed when dataSourceType is UNSTRUCTURED.
	EnrichmentConnectionId *string `mandatory:"false" json:"enrichmentConnectionId"`

	// Optional when dataSourceType is STRUCTURED. Not allowed when dataSourceType is UNSTRUCTURED.
	RefreshSchedule *string `mandatory:"false" json:"refreshSchedule"`

	// Required when dataSourceType is STRUCTURED. Not allowed when dataSourceType is UNSTRUCTURED.
	Schemas []string `mandatory:"false" json:"schemas"`
}

func (m EnterpriseAiVectorStore) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m EnterpriseAiVectorStore) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingDataSourceTypeEnum(string(m.DataSourceType)); !ok && m.DataSourceType != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for DataSourceType: %s. Supported values are: %s.", m.DataSourceType, strings.Join(GetDataSourceTypeEnumStringValues(), ",")))
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
