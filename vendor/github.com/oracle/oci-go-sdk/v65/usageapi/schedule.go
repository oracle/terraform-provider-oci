// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// Usage API
//
// Use the Usage API to view your Oracle Cloud usage and costs. The API allows you to request data that meets the specified filter criteria, and to group that data by the chosen dimension. The Usage API is used by Cost Analysis (https://docs.oracle.com/iaas/Content/Billing/Concepts/costanalysisoverview.htm), Scheduled Reports (https://docs.oracle.com/iaas/Content/Billing/Concepts/scheduledreportoverview.htm), and Carbon Emissions Analysis (https://docs.oracle.com/iaas/Content/General/Concepts/emissions-management.htm) in the Console. Also see Using the Usage API (https://docs.oracle.com/iaas/Content/Billing/Concepts/costanalysisoverview.htm#cost_analysis_using_the_api) for more information.
//

package usageapi

import (
	"encoding/json"
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// Schedule The schedule.
type Schedule struct {

	// The OCID representing a unique schedule.
	Id *string `mandatory:"true" json:"id"`

	// The unique name of the schedule created by the user.
	Name *string `mandatory:"true" json:"name"`

	// The customer tenancy.
	CompartmentId *string `mandatory:"true" json:"compartmentId"`

	ResultLocation ResultLocation `mandatory:"true" json:"resultLocation"`

	// Specifies the frequency according to when the schedule will be run,
	// in the x-obmcs-recurring-time format described in RFC 5545 section 3.3.10 (https://datatracker.ietf.org/doc/html/rfc5545#section-3.3.10).
	// Supported values are: ONETIME, DAILY, WEEKLY, MONTHLY for COST_ANALYSIS report type. ONETIME and EVERY_INVOICE for INVOICE_RECONCILIATION report type.
	ScheduleRecurrences *string `mandatory:"true" json:"scheduleRecurrences"`

	// The date and time of the first time job execution.
	TimeScheduled *common.SDKTime `mandatory:"true" json:"timeScheduled"`

	// The date and time the schedule was created.
	TimeCreated *common.SDKTime `mandatory:"true" json:"timeCreated"`

	// The schedule lifecycle state.
	LifecycleState ScheduleLifecycleStateEnum `mandatory:"true" json:"lifecycleState"`

	// The description of the schedule.
	Description *string `mandatory:"false" json:"description"`

	// The date and time of the next job execution.
	TimeNextRun *common.SDKTime `mandatory:"false" json:"timeNextRun"`

	// The scheduled report type.
	// COST_ANALYSIS generates reports from a saved Cost Analysis report
	// or inline query properties.
	// INVOICE_RECONCILIATION generates reports using invoice-aware usage data.
	ReportType ScheduleReportTypeEnum `mandatory:"false" json:"reportType,omitempty"`

	// The date and time after which no new scheduled runs are created. Defaults to one year after timeScheduled when omitted.
	TimeScheduleEnded *common.SDKTime `mandatory:"false" json:"timeScheduleEnded"`

	// Specifies the supported output file format.
	OutputFileFormat ScheduleOutputFileFormatEnum `mandatory:"false" json:"outputFileFormat,omitempty"`

	OutputOptions *OutputOptions `mandatory:"false" json:"outputOptions"`

	// The identifier of the saved Cost Analysis report used by this schedule.
	// Populated only for schedules created using a saved report.
	SavedReportId *string `mandatory:"false" json:"savedReportId"`

	// The OCID of the billing invoice associated with this schedule.
	// Populated only for INVOICE_RECONCILIATION schedules with ONETIME recurrence.
	InvoiceId *string `mandatory:"false" json:"invoiceId"`

	QueryProperties *QueryProperties `mandatory:"false" json:"queryProperties"`

	// Simple key-value pair that is applied without any predefined name, type or scope. Exists for cross-compatibility only.
	// See Resource Tags (https://docs.oracle.com/iaas/Content/General/Concepts/resourcetags.htm). Example: `{"bar-key": "value"}`
	FreeformTags map[string]string `mandatory:"false" json:"freeformTags"`

	// Defined tags for this resource. Each key is predefined and scoped to a namespace. See Resource Tags (https://docs.oracle.com/iaas/Content/General/Concepts/resourcetags.htm). Example: `{"foo-namespace": {"bar-key": "value"}}`
	DefinedTags map[string]map[string]interface{} `mandatory:"false" json:"definedTags"`

	// Usage of system tag keys. These predefined keys are scoped to namespaces. See Resource Tags (https://docs.oracle.com/iaas/Content/General/Concepts/resourcetags.htm). Example: `{"orcl-cloud": {"free-tier-retained": "true"}}`
	SystemTags map[string]map[string]interface{} `mandatory:"false" json:"systemTags"`
}

func (m Schedule) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m Schedule) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingScheduleLifecycleStateEnum(string(m.LifecycleState)); !ok && m.LifecycleState != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for LifecycleState: %s. Supported values are: %s.", m.LifecycleState, strings.Join(GetScheduleLifecycleStateEnumStringValues(), ",")))
	}

	if _, ok := GetMappingScheduleReportTypeEnum(string(m.ReportType)); !ok && m.ReportType != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for ReportType: %s. Supported values are: %s.", m.ReportType, strings.Join(GetScheduleReportTypeEnumStringValues(), ",")))
	}
	if _, ok := GetMappingScheduleOutputFileFormatEnum(string(m.OutputFileFormat)); !ok && m.OutputFileFormat != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for OutputFileFormat: %s. Supported values are: %s.", m.OutputFileFormat, strings.Join(GetScheduleOutputFileFormatEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// UnmarshalJSON unmarshals from json
func (m *Schedule) UnmarshalJSON(data []byte) (e error) {
	model := struct {
		Description         *string                           `json:"description"`
		TimeNextRun         *common.SDKTime                   `json:"timeNextRun"`
		ReportType          ScheduleReportTypeEnum            `json:"reportType"`
		TimeScheduleEnded   *common.SDKTime                   `json:"timeScheduleEnded"`
		OutputFileFormat    ScheduleOutputFileFormatEnum      `json:"outputFileFormat"`
		OutputOptions       *OutputOptions                    `json:"outputOptions"`
		SavedReportId       *string                           `json:"savedReportId"`
		InvoiceId           *string                           `json:"invoiceId"`
		QueryProperties     *QueryProperties                  `json:"queryProperties"`
		FreeformTags        map[string]string                 `json:"freeformTags"`
		DefinedTags         map[string]map[string]interface{} `json:"definedTags"`
		SystemTags          map[string]map[string]interface{} `json:"systemTags"`
		Id                  *string                           `json:"id"`
		Name                *string                           `json:"name"`
		CompartmentId       *string                           `json:"compartmentId"`
		ResultLocation      resultlocation                    `json:"resultLocation"`
		ScheduleRecurrences *string                           `json:"scheduleRecurrences"`
		TimeScheduled       *common.SDKTime                   `json:"timeScheduled"`
		TimeCreated         *common.SDKTime                   `json:"timeCreated"`
		LifecycleState      ScheduleLifecycleStateEnum        `json:"lifecycleState"`
	}{}

	e = json.Unmarshal(data, &model)
	if e != nil {
		return
	}
	var nn interface{}
	m.Description = model.Description

	m.TimeNextRun = model.TimeNextRun

	m.ReportType = model.ReportType

	m.TimeScheduleEnded = model.TimeScheduleEnded

	m.OutputFileFormat = model.OutputFileFormat

	m.OutputOptions = model.OutputOptions

	m.SavedReportId = model.SavedReportId

	m.InvoiceId = model.InvoiceId

	m.QueryProperties = model.QueryProperties

	m.FreeformTags = model.FreeformTags

	m.DefinedTags = model.DefinedTags

	m.SystemTags = model.SystemTags

	m.Id = model.Id

	m.Name = model.Name

	m.CompartmentId = model.CompartmentId

	nn, e = model.ResultLocation.UnmarshalPolymorphicJSON(model.ResultLocation.JsonData)
	if e != nil {
		return
	}
	if nn != nil {
		m.ResultLocation = nn.(ResultLocation)
	} else {
		m.ResultLocation = nil
	}

	m.ScheduleRecurrences = model.ScheduleRecurrences

	m.TimeScheduled = model.TimeScheduled

	m.TimeCreated = model.TimeCreated

	m.LifecycleState = model.LifecycleState

	return
}

// ScheduleReportTypeEnum Enum with underlying type: string
type ScheduleReportTypeEnum string

// Set of constants representing the allowable values for ScheduleReportTypeEnum
const (
	ScheduleReportTypeCostAnalysis          ScheduleReportTypeEnum = "COST_ANALYSIS"
	ScheduleReportTypeInvoiceReconciliation ScheduleReportTypeEnum = "INVOICE_RECONCILIATION"
)

var mappingScheduleReportTypeEnum = map[string]ScheduleReportTypeEnum{
	"COST_ANALYSIS":          ScheduleReportTypeCostAnalysis,
	"INVOICE_RECONCILIATION": ScheduleReportTypeInvoiceReconciliation,
}

var mappingScheduleReportTypeEnumLowerCase = map[string]ScheduleReportTypeEnum{
	"cost_analysis":          ScheduleReportTypeCostAnalysis,
	"invoice_reconciliation": ScheduleReportTypeInvoiceReconciliation,
}

// GetScheduleReportTypeEnumValues Enumerates the set of values for ScheduleReportTypeEnum
func GetScheduleReportTypeEnumValues() []ScheduleReportTypeEnum {
	values := make([]ScheduleReportTypeEnum, 0)
	for _, v := range mappingScheduleReportTypeEnum {
		values = append(values, v)
	}
	return values
}

// GetScheduleReportTypeEnumStringValues Enumerates the set of values in String for ScheduleReportTypeEnum
func GetScheduleReportTypeEnumStringValues() []string {
	return []string{
		"COST_ANALYSIS",
		"INVOICE_RECONCILIATION",
	}
}

// GetMappingScheduleReportTypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingScheduleReportTypeEnum(val string) (ScheduleReportTypeEnum, bool) {
	enum, ok := mappingScheduleReportTypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}

// ScheduleOutputFileFormatEnum Enum with underlying type: string
type ScheduleOutputFileFormatEnum string

// Set of constants representing the allowable values for ScheduleOutputFileFormatEnum
const (
	ScheduleOutputFileFormatCsv     ScheduleOutputFileFormatEnum = "CSV"
	ScheduleOutputFileFormatPdf     ScheduleOutputFileFormatEnum = "PDF"
	ScheduleOutputFileFormatParquet ScheduleOutputFileFormatEnum = "PARQUET"
)

var mappingScheduleOutputFileFormatEnum = map[string]ScheduleOutputFileFormatEnum{
	"CSV":     ScheduleOutputFileFormatCsv,
	"PDF":     ScheduleOutputFileFormatPdf,
	"PARQUET": ScheduleOutputFileFormatParquet,
}

var mappingScheduleOutputFileFormatEnumLowerCase = map[string]ScheduleOutputFileFormatEnum{
	"csv":     ScheduleOutputFileFormatCsv,
	"pdf":     ScheduleOutputFileFormatPdf,
	"parquet": ScheduleOutputFileFormatParquet,
}

// GetScheduleOutputFileFormatEnumValues Enumerates the set of values for ScheduleOutputFileFormatEnum
func GetScheduleOutputFileFormatEnumValues() []ScheduleOutputFileFormatEnum {
	values := make([]ScheduleOutputFileFormatEnum, 0)
	for _, v := range mappingScheduleOutputFileFormatEnum {
		values = append(values, v)
	}
	return values
}

// GetScheduleOutputFileFormatEnumStringValues Enumerates the set of values in String for ScheduleOutputFileFormatEnum
func GetScheduleOutputFileFormatEnumStringValues() []string {
	return []string{
		"CSV",
		"PDF",
		"PARQUET",
	}
}

// GetMappingScheduleOutputFileFormatEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingScheduleOutputFileFormatEnum(val string) (ScheduleOutputFileFormatEnum, bool) {
	enum, ok := mappingScheduleOutputFileFormatEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}

// ScheduleLifecycleStateEnum Enum with underlying type: string
type ScheduleLifecycleStateEnum string

// Set of constants representing the allowable values for ScheduleLifecycleStateEnum
const (
	ScheduleLifecycleStateActive   ScheduleLifecycleStateEnum = "ACTIVE"
	ScheduleLifecycleStateInactive ScheduleLifecycleStateEnum = "INACTIVE"
)

var mappingScheduleLifecycleStateEnum = map[string]ScheduleLifecycleStateEnum{
	"ACTIVE":   ScheduleLifecycleStateActive,
	"INACTIVE": ScheduleLifecycleStateInactive,
}

var mappingScheduleLifecycleStateEnumLowerCase = map[string]ScheduleLifecycleStateEnum{
	"active":   ScheduleLifecycleStateActive,
	"inactive": ScheduleLifecycleStateInactive,
}

// GetScheduleLifecycleStateEnumValues Enumerates the set of values for ScheduleLifecycleStateEnum
func GetScheduleLifecycleStateEnumValues() []ScheduleLifecycleStateEnum {
	values := make([]ScheduleLifecycleStateEnum, 0)
	for _, v := range mappingScheduleLifecycleStateEnum {
		values = append(values, v)
	}
	return values
}

// GetScheduleLifecycleStateEnumStringValues Enumerates the set of values in String for ScheduleLifecycleStateEnum
func GetScheduleLifecycleStateEnumStringValues() []string {
	return []string{
		"ACTIVE",
		"INACTIVE",
	}
}

// GetMappingScheduleLifecycleStateEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingScheduleLifecycleStateEnum(val string) (ScheduleLifecycleStateEnum, bool) {
	enum, ok := mappingScheduleLifecycleStateEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
