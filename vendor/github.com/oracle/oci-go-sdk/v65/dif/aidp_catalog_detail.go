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

// AidpCatalogDetail Catalog configuration to create or update an AIDP catalog.
type AidpCatalogDetail struct {

	// Name of the catalog. Only catalogs created as part of the stack can be updated.
	CatalogName *string `mandatory:"true" json:"catalogName"`

	// Catalog action.
	Action WorkflowActionEnum `mandatory:"true" json:"action"`

	// Catalog type. Defaults to `EXTERNAL`.
	CatalogType AidpCatalogTypeEnum `mandatory:"false" json:"catalogType,omitempty"`

	// Catalog source type. Defaults to `ALH`.
	SourceType AidpCatalogSourceTypeEnum `mandatory:"false" json:"sourceType,omitempty"`

	ConnectionDetails *AidpCatalogConnectionDetail `mandatory:"false" json:"connectionDetails"`
}

func (m AidpCatalogDetail) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m AidpCatalogDetail) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingWorkflowActionEnum(string(m.Action)); !ok && m.Action != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Action: %s. Supported values are: %s.", m.Action, strings.Join(GetWorkflowActionEnumStringValues(), ",")))
	}

	if _, ok := GetMappingAidpCatalogTypeEnum(string(m.CatalogType)); !ok && m.CatalogType != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for CatalogType: %s. Supported values are: %s.", m.CatalogType, strings.Join(GetAidpCatalogTypeEnumStringValues(), ",")))
	}
	if _, ok := GetMappingAidpCatalogSourceTypeEnum(string(m.SourceType)); !ok && m.SourceType != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for SourceType: %s. Supported values are: %s.", m.SourceType, strings.Join(GetAidpCatalogSourceTypeEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
