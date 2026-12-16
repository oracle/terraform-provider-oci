// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

package capacitymanagement

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"net/http"
	"strings"
)

// ListOccmCapacityMoveRequestsRequest wrapper for the ListOccmCapacityMoveRequests operation
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/ListOccmCapacityMoveRequests.go.html to see an example of how to use ListOccmCapacityMoveRequestsRequest.
type ListOccmCapacityMoveRequestsRequest struct {

	// The OCID of the compartment or tenancy in which movement requests are to be listed.
	// Required unless capacityMoveRequestId is supplied. For an ID-only lookup, authorization uses
	// the request's saved owning compartment. When both filters are supplied, the request must
	// belong to the specified compartment.
	CompartmentId *string `mandatory:"false" contributesTo:"query" name:"compartmentId"`

	// Filter by the saved capacity movement request identifier.
	CapacityMoveRequestId *string `mandatory:"false" contributesTo:"query" name:"capacityMoveRequestId"`

	// Filter by the exact demand signal OCID.
	OccmDemandSignalId *string `mandatory:"false" contributesTo:"query" name:"occmDemandSignalId"`

	// A query parameter to filter the list of demand signal items based on it's OCID.
	OccmDemandSignalItemId *string `mandatory:"false" contributesTo:"query" name:"occmDemandSignalItemId"`

	// Filter by the current capacity movement instruction lifecycle state. Values match OccmCapacityMoveRequestSummary.lifecycleState.
	LifecycleState ListOccmCapacityMoveRequestsLifecycleStateEnum `mandatory:"false" contributesTo:"query" name:"lifecycleState" omitEmpty:"true"`

	// Inclusive lower bound on the original durable movement-request creation time; match timeCreated at or after this instant.
	// Supply an RFC 3339 timestamp with a timezone. Date-only values are invalid. Either bound may be
	// omitted; equal bounds are valid. An invalid timestamp or a From bound after To returns 400.
	// Compare timestamp instants before pagination.
	// An unknown timeCreated does not match an explicit bound. Continuation tokens bind both bounds.
	TimeCreatedFrom *common.SDKTime `mandatory:"false" contributesTo:"query" name:"timeCreatedFrom"`

	// Inclusive upper bound on the original durable movement-request creation time; match timeCreated at or before this instant.
	// Supply an RFC 3339 timestamp with a timezone. Date-only values are invalid. Either bound may be
	// omitted; equal bounds are valid. An invalid timestamp or a From bound after To returns 400.
	// Compare timestamp instants before pagination.
	// An unknown timeCreated does not match an explicit bound. Continuation tokens bind both bounds.
	TimeCreatedTo *common.SDKTime `mandatory:"false" contributesTo:"query" name:"timeCreatedTo"`

	// The maximum number of items to return.
	Limit *int `mandatory:"false" contributesTo:"query" name:"limit"`

	// A token representing the position at which to start retrieving results. This must come from `opc-next-page` header field of a previous response.
	Page *string `mandatory:"false" contributesTo:"query" name:"page"`

	// The sort order to use, either 'ASC' or 'DESC'.
	SortOrder ListOccmCapacityMoveRequestsSortOrderEnum `mandatory:"false" contributesTo:"query" name:"sortOrder" omitEmpty:"true"`

	// Sort by the original record creation time. Equal values use a stable record tie-breaker.
	SortBy ListOccmCapacityMoveRequestsSortByEnum `mandatory:"false" contributesTo:"query" name:"sortBy" omitEmpty:"true"`

	// The client request ID for tracing. The only valid characters for request IDs are letters, numbers,
	// underscore, and dash.
	OpcRequestId *string `mandatory:"false" contributesTo:"header" name:"opc-request-id"`

	// Metadata about the request. This information will not be transmitted to the service, but
	// represents information that the SDK will consume to drive retry behavior.
	RequestMetadata common.RequestMetadata
}

func (request ListOccmCapacityMoveRequestsRequest) String() string {
	return common.PointerString(request)
}

// HTTPRequest implements the OCIRequest interface
func (request ListOccmCapacityMoveRequestsRequest) HTTPRequest(method, path string, binaryRequestBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (http.Request, error) {

	_, err := request.ValidateEnumValue()
	if err != nil {
		return http.Request{}, err
	}
	return common.MakeDefaultHTTPRequestWithTaggedStructAndExtraHeaders(method, path, request, extraHeaders)
}

// BinaryRequestBody implements the OCIRequest interface
func (request ListOccmCapacityMoveRequestsRequest) BinaryRequestBody() (*common.OCIReadSeekCloser, bool) {

	return nil, false

}

// RetryPolicy implements the OCIRetryableRequest interface. This retrieves the specified retry policy.
func (request ListOccmCapacityMoveRequestsRequest) RetryPolicy() *common.RetryPolicy {
	return request.RequestMetadata.RetryPolicy
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (request ListOccmCapacityMoveRequestsRequest) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingListOccmCapacityMoveRequestsLifecycleStateEnum(string(request.LifecycleState)); !ok && request.LifecycleState != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for LifecycleState: %s. Supported values are: %s.", request.LifecycleState, strings.Join(GetListOccmCapacityMoveRequestsLifecycleStateEnumStringValues(), ",")))
	}
	if _, ok := GetMappingListOccmCapacityMoveRequestsSortOrderEnum(string(request.SortOrder)); !ok && request.SortOrder != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for SortOrder: %s. Supported values are: %s.", request.SortOrder, strings.Join(GetListOccmCapacityMoveRequestsSortOrderEnumStringValues(), ",")))
	}
	if _, ok := GetMappingListOccmCapacityMoveRequestsSortByEnum(string(request.SortBy)); !ok && request.SortBy != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for SortBy: %s. Supported values are: %s.", request.SortBy, strings.Join(GetListOccmCapacityMoveRequestsSortByEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// ListOccmCapacityMoveRequestsResponse wrapper for the ListOccmCapacityMoveRequests operation
type ListOccmCapacityMoveRequestsResponse struct {

	// The underlying http response
	RawResponse *http.Response

	// A list of OccmCapacityMoveRequestCollection instances
	OccmCapacityMoveRequestCollection `presentIn:"body"`

	// The request ID for tracing.
	OpcRequestId *string `presentIn:"header" name:"opc-request-id"`

	// The opaque continuation token, present only when another page exists.
	OpcNextPage *string `presentIn:"header" name:"opc-next-page"`
}

func (response ListOccmCapacityMoveRequestsResponse) String() string {
	return common.PointerString(response)
}

// HTTPResponse implements the OCIResponse interface
func (response ListOccmCapacityMoveRequestsResponse) HTTPResponse() *http.Response {
	return response.RawResponse
}

// ListOccmCapacityMoveRequestsLifecycleStateEnum Enum with underlying type: string
type ListOccmCapacityMoveRequestsLifecycleStateEnum string

// Set of constants representing the allowable values for ListOccmCapacityMoveRequestsLifecycleStateEnum
const (
	ListOccmCapacityMoveRequestsLifecycleStateAccepted           ListOccmCapacityMoveRequestsLifecycleStateEnum = "ACCEPTED"
	ListOccmCapacityMoveRequestsLifecycleStateInProgress         ListOccmCapacityMoveRequestsLifecycleStateEnum = "IN_PROGRESS"
	ListOccmCapacityMoveRequestsLifecycleStateSucceeded          ListOccmCapacityMoveRequestsLifecycleStateEnum = "SUCCEEDED"
	ListOccmCapacityMoveRequestsLifecycleStatePartiallySucceeded ListOccmCapacityMoveRequestsLifecycleStateEnum = "PARTIALLY_SUCCEEDED"
	ListOccmCapacityMoveRequestsLifecycleStateFailed             ListOccmCapacityMoveRequestsLifecycleStateEnum = "FAILED"
)

var mappingListOccmCapacityMoveRequestsLifecycleStateEnum = map[string]ListOccmCapacityMoveRequestsLifecycleStateEnum{
	"ACCEPTED":            ListOccmCapacityMoveRequestsLifecycleStateAccepted,
	"IN_PROGRESS":         ListOccmCapacityMoveRequestsLifecycleStateInProgress,
	"SUCCEEDED":           ListOccmCapacityMoveRequestsLifecycleStateSucceeded,
	"PARTIALLY_SUCCEEDED": ListOccmCapacityMoveRequestsLifecycleStatePartiallySucceeded,
	"FAILED":              ListOccmCapacityMoveRequestsLifecycleStateFailed,
}

var mappingListOccmCapacityMoveRequestsLifecycleStateEnumLowerCase = map[string]ListOccmCapacityMoveRequestsLifecycleStateEnum{
	"accepted":            ListOccmCapacityMoveRequestsLifecycleStateAccepted,
	"in_progress":         ListOccmCapacityMoveRequestsLifecycleStateInProgress,
	"succeeded":           ListOccmCapacityMoveRequestsLifecycleStateSucceeded,
	"partially_succeeded": ListOccmCapacityMoveRequestsLifecycleStatePartiallySucceeded,
	"failed":              ListOccmCapacityMoveRequestsLifecycleStateFailed,
}

// GetListOccmCapacityMoveRequestsLifecycleStateEnumValues Enumerates the set of values for ListOccmCapacityMoveRequestsLifecycleStateEnum
func GetListOccmCapacityMoveRequestsLifecycleStateEnumValues() []ListOccmCapacityMoveRequestsLifecycleStateEnum {
	values := make([]ListOccmCapacityMoveRequestsLifecycleStateEnum, 0)
	for _, v := range mappingListOccmCapacityMoveRequestsLifecycleStateEnum {
		values = append(values, v)
	}
	return values
}

// GetListOccmCapacityMoveRequestsLifecycleStateEnumStringValues Enumerates the set of values in String for ListOccmCapacityMoveRequestsLifecycleStateEnum
func GetListOccmCapacityMoveRequestsLifecycleStateEnumStringValues() []string {
	return []string{
		"ACCEPTED",
		"IN_PROGRESS",
		"SUCCEEDED",
		"PARTIALLY_SUCCEEDED",
		"FAILED",
	}
}

// GetMappingListOccmCapacityMoveRequestsLifecycleStateEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingListOccmCapacityMoveRequestsLifecycleStateEnum(val string) (ListOccmCapacityMoveRequestsLifecycleStateEnum, bool) {
	enum, ok := mappingListOccmCapacityMoveRequestsLifecycleStateEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}

// ListOccmCapacityMoveRequestsSortOrderEnum Enum with underlying type: string
type ListOccmCapacityMoveRequestsSortOrderEnum string

// Set of constants representing the allowable values for ListOccmCapacityMoveRequestsSortOrderEnum
const (
	ListOccmCapacityMoveRequestsSortOrderAsc  ListOccmCapacityMoveRequestsSortOrderEnum = "ASC"
	ListOccmCapacityMoveRequestsSortOrderDesc ListOccmCapacityMoveRequestsSortOrderEnum = "DESC"
)

var mappingListOccmCapacityMoveRequestsSortOrderEnum = map[string]ListOccmCapacityMoveRequestsSortOrderEnum{
	"ASC":  ListOccmCapacityMoveRequestsSortOrderAsc,
	"DESC": ListOccmCapacityMoveRequestsSortOrderDesc,
}

var mappingListOccmCapacityMoveRequestsSortOrderEnumLowerCase = map[string]ListOccmCapacityMoveRequestsSortOrderEnum{
	"asc":  ListOccmCapacityMoveRequestsSortOrderAsc,
	"desc": ListOccmCapacityMoveRequestsSortOrderDesc,
}

// GetListOccmCapacityMoveRequestsSortOrderEnumValues Enumerates the set of values for ListOccmCapacityMoveRequestsSortOrderEnum
func GetListOccmCapacityMoveRequestsSortOrderEnumValues() []ListOccmCapacityMoveRequestsSortOrderEnum {
	values := make([]ListOccmCapacityMoveRequestsSortOrderEnum, 0)
	for _, v := range mappingListOccmCapacityMoveRequestsSortOrderEnum {
		values = append(values, v)
	}
	return values
}

// GetListOccmCapacityMoveRequestsSortOrderEnumStringValues Enumerates the set of values in String for ListOccmCapacityMoveRequestsSortOrderEnum
func GetListOccmCapacityMoveRequestsSortOrderEnumStringValues() []string {
	return []string{
		"ASC",
		"DESC",
	}
}

// GetMappingListOccmCapacityMoveRequestsSortOrderEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingListOccmCapacityMoveRequestsSortOrderEnum(val string) (ListOccmCapacityMoveRequestsSortOrderEnum, bool) {
	enum, ok := mappingListOccmCapacityMoveRequestsSortOrderEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}

// ListOccmCapacityMoveRequestsSortByEnum Enum with underlying type: string
type ListOccmCapacityMoveRequestsSortByEnum string

// Set of constants representing the allowable values for ListOccmCapacityMoveRequestsSortByEnum
const (
	ListOccmCapacityMoveRequestsSortByTimecreated ListOccmCapacityMoveRequestsSortByEnum = "timeCreated"
)

var mappingListOccmCapacityMoveRequestsSortByEnum = map[string]ListOccmCapacityMoveRequestsSortByEnum{
	"timeCreated": ListOccmCapacityMoveRequestsSortByTimecreated,
}

var mappingListOccmCapacityMoveRequestsSortByEnumLowerCase = map[string]ListOccmCapacityMoveRequestsSortByEnum{
	"timecreated": ListOccmCapacityMoveRequestsSortByTimecreated,
}

// GetListOccmCapacityMoveRequestsSortByEnumValues Enumerates the set of values for ListOccmCapacityMoveRequestsSortByEnum
func GetListOccmCapacityMoveRequestsSortByEnumValues() []ListOccmCapacityMoveRequestsSortByEnum {
	values := make([]ListOccmCapacityMoveRequestsSortByEnum, 0)
	for _, v := range mappingListOccmCapacityMoveRequestsSortByEnum {
		values = append(values, v)
	}
	return values
}

// GetListOccmCapacityMoveRequestsSortByEnumStringValues Enumerates the set of values in String for ListOccmCapacityMoveRequestsSortByEnum
func GetListOccmCapacityMoveRequestsSortByEnumStringValues() []string {
	return []string{
		"timeCreated",
	}
}

// GetMappingListOccmCapacityMoveRequestsSortByEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingListOccmCapacityMoveRequestsSortByEnum(val string) (ListOccmCapacityMoveRequestsSortByEnum, bool) {
	enum, ok := mappingListOccmCapacityMoveRequestsSortByEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
