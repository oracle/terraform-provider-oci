// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

package datasafe

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"net/http"
	"strings"
)

// ListTrailDeviationsRequest wrapper for the ListTrailDeviations operation
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/datasafe/ListTrailDeviations.go.html to see an example of how to use ListTrailDeviationsRequest.
type ListTrailDeviationsRequest struct {

	// The OCID of the audit trail.
	AuditTrailId *string `mandatory:"true" contributesTo:"path" name:"auditTrailId"`

	// For list pagination. The maximum number of items to return per page in a paginated "List" call. For details about how pagination works, see List Pagination (https://docs.oracle.com/iaas/en-us/iaas/Content/API/Concepts/usingapi.htm#nine).
	Limit *int `mandatory:"false" contributesTo:"query" name:"limit"`

	// For list pagination. The page token representing the page at which to start retrieving results. It is usually retrieved from a previous "List" call. For details about how pagination works, see List Pagination (https://docs.oracle.com/iaas/en-us/iaas/Content/API/Concepts/usingapi.htm#nine).
	Page *string `mandatory:"false" contributesTo:"query" name:"page"`

	// An optional filter to return trail deviations matching the specified deviation type.
	DeviationType ListTrailDeviationsDeviationTypeEnum `mandatory:"false" contributesTo:"query" name:"deviationType" omitEmpty:"true"`

	// An optional filter to return trail deviations for the specified target database.
	TargetDatabaseId *string `mandatory:"false" contributesTo:"query" name:"targetDatabaseId"`

	// Unique identifier for the request.
	OpcRequestId *string `mandatory:"false" contributesTo:"header" name:"opc-request-id"`

	// Metadata about the request. This information will not be transmitted to the service, but
	// represents information that the SDK will consume to drive retry behavior.
	RequestMetadata common.RequestMetadata
}

func (request ListTrailDeviationsRequest) String() string {
	return common.PointerString(request)
}

// HTTPRequest implements the OCIRequest interface
func (request ListTrailDeviationsRequest) HTTPRequest(method, path string, binaryRequestBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (http.Request, error) {

	_, err := request.ValidateEnumValue()
	if err != nil {
		return http.Request{}, err
	}
	return common.MakeDefaultHTTPRequestWithTaggedStructAndExtraHeaders(method, path, request, extraHeaders)
}

// BinaryRequestBody implements the OCIRequest interface
func (request ListTrailDeviationsRequest) BinaryRequestBody() (*common.OCIReadSeekCloser, bool) {

	return nil, false

}

// RetryPolicy implements the OCIRetryableRequest interface. This retrieves the specified retry policy.
func (request ListTrailDeviationsRequest) RetryPolicy() *common.RetryPolicy {
	return request.RequestMetadata.RetryPolicy
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (request ListTrailDeviationsRequest) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingListTrailDeviationsDeviationTypeEnum(string(request.DeviationType)); !ok && request.DeviationType != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for DeviationType: %s. Supported values are: %s.", request.DeviationType, strings.Join(GetListTrailDeviationsDeviationTypeEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// ListTrailDeviationsResponse wrapper for the ListTrailDeviations operation
type ListTrailDeviationsResponse struct {

	// The underlying http response
	RawResponse *http.Response

	// A list of TrailDeviationCollection instances
	TrailDeviationCollection `presentIn:"body"`

	// Unique Oracle-assigned identifier for the request. If you need to contact Oracle about a particular request, please provide the request ID.
	OpcRequestId *string `presentIn:"header" name:"opc-request-id"`

	// For list pagination. When this header appears in the response, additional pages of results remain. Include opc-next-page value as the page parameter for the subsequent GET request to get the next batch of items. For details about how pagination works, see List Pagination (https://docs.oracle.com/iaas/Content/API/Concepts/usingapi.htm#nine).
	OpcNextPage *string `presentIn:"header" name:"opc-next-page"`

	// For pagination of a list of items. When paging through a list, if this header appears in the response,
	// then a partial list might have been returned. Include this value as the `page` parameter for the
	// subsequent GET request to get the previous batch of items.
	OpcPrevPage *string `presentIn:"header" name:"opc-prev-page"`
}

func (response ListTrailDeviationsResponse) String() string {
	return common.PointerString(response)
}

// HTTPResponse implements the OCIResponse interface
func (response ListTrailDeviationsResponse) HTTPResponse() *http.Response {
	return response.RawResponse
}

// ListTrailDeviationsDeviationTypeEnum Enum with underlying type: string
type ListTrailDeviationsDeviationTypeEnum string

// Set of constants representing the allowable values for ListTrailDeviationsDeviationTypeEnum
const (
	ListTrailDeviationsDeviationTypeRetentionWindowExceeded         ListTrailDeviationsDeviationTypeEnum = "RETENTION_WINDOW_EXCEEDED"
	ListTrailDeviationsDeviationTypeStartDateDeviation              ListTrailDeviationsDeviationTypeEnum = "START_DATE_DEVIATION"
	ListTrailDeviationsDeviationTypeStatusDeviation                 ListTrailDeviationsDeviationTypeEnum = "STATUS_DEVIATION"
	ListTrailDeviationsDeviationTypeAutoPurgeDeviation              ListTrailDeviationsDeviationTypeEnum = "AUTO_PURGE_DEVIATION"
	ListTrailDeviationsDeviationTypeUpdateLastArchivalTimeDeviation ListTrailDeviationsDeviationTypeEnum = "UPDATE_LAST_ARCHIVAL_TIME_DEVIATION"
)

var mappingListTrailDeviationsDeviationTypeEnum = map[string]ListTrailDeviationsDeviationTypeEnum{
	"RETENTION_WINDOW_EXCEEDED":           ListTrailDeviationsDeviationTypeRetentionWindowExceeded,
	"START_DATE_DEVIATION":                ListTrailDeviationsDeviationTypeStartDateDeviation,
	"STATUS_DEVIATION":                    ListTrailDeviationsDeviationTypeStatusDeviation,
	"AUTO_PURGE_DEVIATION":                ListTrailDeviationsDeviationTypeAutoPurgeDeviation,
	"UPDATE_LAST_ARCHIVAL_TIME_DEVIATION": ListTrailDeviationsDeviationTypeUpdateLastArchivalTimeDeviation,
}

var mappingListTrailDeviationsDeviationTypeEnumLowerCase = map[string]ListTrailDeviationsDeviationTypeEnum{
	"retention_window_exceeded":           ListTrailDeviationsDeviationTypeRetentionWindowExceeded,
	"start_date_deviation":                ListTrailDeviationsDeviationTypeStartDateDeviation,
	"status_deviation":                    ListTrailDeviationsDeviationTypeStatusDeviation,
	"auto_purge_deviation":                ListTrailDeviationsDeviationTypeAutoPurgeDeviation,
	"update_last_archival_time_deviation": ListTrailDeviationsDeviationTypeUpdateLastArchivalTimeDeviation,
}

// GetListTrailDeviationsDeviationTypeEnumValues Enumerates the set of values for ListTrailDeviationsDeviationTypeEnum
func GetListTrailDeviationsDeviationTypeEnumValues() []ListTrailDeviationsDeviationTypeEnum {
	values := make([]ListTrailDeviationsDeviationTypeEnum, 0)
	for _, v := range mappingListTrailDeviationsDeviationTypeEnum {
		values = append(values, v)
	}
	return values
}

// GetListTrailDeviationsDeviationTypeEnumStringValues Enumerates the set of values in String for ListTrailDeviationsDeviationTypeEnum
func GetListTrailDeviationsDeviationTypeEnumStringValues() []string {
	return []string{
		"RETENTION_WINDOW_EXCEEDED",
		"START_DATE_DEVIATION",
		"STATUS_DEVIATION",
		"AUTO_PURGE_DEVIATION",
		"UPDATE_LAST_ARCHIVAL_TIME_DEVIATION",
	}
}

// GetMappingListTrailDeviationsDeviationTypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingListTrailDeviationsDeviationTypeEnum(val string) (ListTrailDeviationsDeviationTypeEnum, bool) {
	enum, ok := mappingListTrailDeviationsDeviationTypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
