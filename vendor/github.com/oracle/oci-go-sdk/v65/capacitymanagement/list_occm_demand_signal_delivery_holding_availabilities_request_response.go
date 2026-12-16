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

// ListOccmDemandSignalDeliveryHoldingAvailabilitiesRequest wrapper for the ListOccmDemandSignalDeliveryHoldingAvailabilities operation
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/ListOccmDemandSignalDeliveryHoldingAvailabilities.go.html to see an example of how to use ListOccmDemandSignalDeliveryHoldingAvailabilitiesRequest.
type ListOccmDemandSignalDeliveryHoldingAvailabilitiesRequest struct {

	// The ocid of the compartment or tenancy in which resources are to be listed. This will also be used for authorization purposes.
	CompartmentId *string `mandatory:"true" contributesTo:"query" name:"compartmentId"`

	// Filter by the exact saved demand signal OCID. Intersects every other filter.
	OccmDemandSignalId *string `mandatory:"false" contributesTo:"query" name:"occmDemandSignalId"`

	// A query parameter to filter the list of demand signal items based on it's OCID.
	OccmDemandSignalItemId *string `mandatory:"false" contributesTo:"query" name:"occmDemandSignalItemId"`

	// Filter by the exact saved delivery OCID. Intersects every other filter.
	OccmDemandSignalDeliveryId *string `mandatory:"false" contributesTo:"query" name:"occmDemandSignalDeliveryId"`

	// Inclusive lower bound on the actual physical holding arrival time; match timeAvailable at or after this instant.
	// Supply an RFC 3339 timestamp with a timezone. Date-only values are invalid. Either bound may be
	// omitted; equal bounds are valid. An invalid timestamp or a From bound after To returns 400.
	// Compare timestamp instants before pagination.
	// A missing saved timeAvailable is an internal data error and returns 500. Continuation tokens bind both bounds.
	TimeAvailableFrom *common.SDKTime `mandatory:"false" contributesTo:"query" name:"timeAvailableFrom"`

	// Inclusive upper bound on the actual physical holding arrival time; match timeAvailable at or before this instant.
	// Supply an RFC 3339 timestamp with a timezone. Date-only values are invalid. Either bound may be
	// omitted; equal bounds are valid. An invalid timestamp or a From bound after To returns 400.
	// Compare timestamp instants before pagination.
	// A missing saved timeAvailable is an internal data error and returns 500. Continuation tokens bind both bounds.
	TimeAvailableTo *common.SDKTime `mandatory:"false" contributesTo:"query" name:"timeAvailableTo"`

	// Inclusive lower bound on the customer acceptance cutoff; match timeExpires at or after this instant.
	// Supply an RFC 3339 timestamp with a timezone. Date-only values are invalid. Either bound may be
	// omitted; equal bounds are valid. An invalid timestamp or a From bound after To returns 400.
	// Compare timestamp instants before pagination.
	// An unknown timeExpires does not match an explicit bound. Continuation tokens bind both bounds.
	TimeExpiresFrom *common.SDKTime `mandatory:"false" contributesTo:"query" name:"timeExpiresFrom"`

	// Inclusive upper bound on the customer acceptance cutoff; match timeExpires at or before this instant.
	// Supply an RFC 3339 timestamp with a timezone. Date-only values are invalid. Either bound may be
	// omitted; equal bounds are valid. An invalid timestamp or a From bound after To returns 400.
	// Compare timestamp instants before pagination.
	// An unknown timeExpires does not match an explicit bound. Continuation tokens bind both bounds.
	TimeExpiresTo *common.SDKTime `mandatory:"false" contributesTo:"query" name:"timeExpiresTo"`

	// The maximum number of items to return.
	Limit *int `mandatory:"false" contributesTo:"query" name:"limit"`

	// A token representing the position at which to start retrieving results. This must come from `opc-next-page` header field of a previous response.
	Page *string `mandatory:"false" contributesTo:"query" name:"page"`

	// Sort direction. Defaults to ascending so the earliest expirations appear first. Unknown values sort last in both directions.
	SortOrder ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnum `mandatory:"false" contributesTo:"query" name:"sortOrder" omitEmpty:"true"`

	// Sort by a customer-visible holding timestamp or holdingQuantity. Defaults to earliest expiry first.
	// Unknown values sort last in either direction; equal values use a stable internal entry tie-breaker.
	SortBy ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnum `mandatory:"false" contributesTo:"query" name:"sortBy" omitEmpty:"true"`

	// The client request ID for tracing. The only valid characters for request IDs are letters, numbers,
	// underscore, and dash.
	OpcRequestId *string `mandatory:"false" contributesTo:"header" name:"opc-request-id"`

	// Metadata about the request. This information will not be transmitted to the service, but
	// represents information that the SDK will consume to drive retry behavior.
	RequestMetadata common.RequestMetadata
}

func (request ListOccmDemandSignalDeliveryHoldingAvailabilitiesRequest) String() string {
	return common.PointerString(request)
}

// HTTPRequest implements the OCIRequest interface
func (request ListOccmDemandSignalDeliveryHoldingAvailabilitiesRequest) HTTPRequest(method, path string, binaryRequestBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (http.Request, error) {

	_, err := request.ValidateEnumValue()
	if err != nil {
		return http.Request{}, err
	}
	return common.MakeDefaultHTTPRequestWithTaggedStructAndExtraHeaders(method, path, request, extraHeaders)
}

// BinaryRequestBody implements the OCIRequest interface
func (request ListOccmDemandSignalDeliveryHoldingAvailabilitiesRequest) BinaryRequestBody() (*common.OCIReadSeekCloser, bool) {

	return nil, false

}

// RetryPolicy implements the OCIRetryableRequest interface. This retrieves the specified retry policy.
func (request ListOccmDemandSignalDeliveryHoldingAvailabilitiesRequest) RetryPolicy() *common.RetryPolicy {
	return request.RequestMetadata.RetryPolicy
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (request ListOccmDemandSignalDeliveryHoldingAvailabilitiesRequest) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnum(string(request.SortOrder)); !ok && request.SortOrder != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for SortOrder: %s. Supported values are: %s.", request.SortOrder, strings.Join(GetListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnumStringValues(), ",")))
	}
	if _, ok := GetMappingListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnum(string(request.SortBy)); !ok && request.SortBy != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for SortBy: %s. Supported values are: %s.", request.SortBy, strings.Join(GetListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// ListOccmDemandSignalDeliveryHoldingAvailabilitiesResponse wrapper for the ListOccmDemandSignalDeliveryHoldingAvailabilities operation
type ListOccmDemandSignalDeliveryHoldingAvailabilitiesResponse struct {

	// The underlying http response
	RawResponse *http.Response

	// A list of OccmDemandSignalDeliveryHoldingAvailabilityCollection instances
	OccmDemandSignalDeliveryHoldingAvailabilityCollection `presentIn:"body"`

	// The request ID for tracing.
	OpcRequestId *string `presentIn:"header" name:"opc-request-id"`

	// The opaque continuation token, present only when another page exists.
	OpcNextPage *string `presentIn:"header" name:"opc-next-page"`
}

func (response ListOccmDemandSignalDeliveryHoldingAvailabilitiesResponse) String() string {
	return common.PointerString(response)
}

// HTTPResponse implements the OCIResponse interface
func (response ListOccmDemandSignalDeliveryHoldingAvailabilitiesResponse) HTTPResponse() *http.Response {
	return response.RawResponse
}

// ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnum Enum with underlying type: string
type ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnum string

// Set of constants representing the allowable values for ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnum
const (
	ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderAsc  ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnum = "ASC"
	ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderDesc ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnum = "DESC"
)

var mappingListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnum = map[string]ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnum{
	"ASC":  ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderAsc,
	"DESC": ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderDesc,
}

var mappingListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnumLowerCase = map[string]ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnum{
	"asc":  ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderAsc,
	"desc": ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderDesc,
}

// GetListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnumValues Enumerates the set of values for ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnum
func GetListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnumValues() []ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnum {
	values := make([]ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnum, 0)
	for _, v := range mappingListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnum {
		values = append(values, v)
	}
	return values
}

// GetListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnumStringValues Enumerates the set of values in String for ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnum
func GetListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnumStringValues() []string {
	return []string{
		"ASC",
		"DESC",
	}
}

// GetMappingListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnum(val string) (ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnum, bool) {
	enum, ok := mappingListOccmDemandSignalDeliveryHoldingAvailabilitiesSortOrderEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}

// ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnum Enum with underlying type: string
type ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnum string

// Set of constants representing the allowable values for ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnum
const (
	ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByTimeavailable    ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnum = "timeAvailable"
	ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByTimeexpires      ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnum = "timeExpires"
	ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByTimeupdated      ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnum = "timeUpdated"
	ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByTimeocicommitted ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnum = "timeOciCommitted"
	ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByHoldingquantity  ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnum = "holdingQuantity"
)

var mappingListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnum = map[string]ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnum{
	"timeAvailable":    ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByTimeavailable,
	"timeExpires":      ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByTimeexpires,
	"timeUpdated":      ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByTimeupdated,
	"timeOciCommitted": ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByTimeocicommitted,
	"holdingQuantity":  ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByHoldingquantity,
}

var mappingListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnumLowerCase = map[string]ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnum{
	"timeavailable":    ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByTimeavailable,
	"timeexpires":      ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByTimeexpires,
	"timeupdated":      ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByTimeupdated,
	"timeocicommitted": ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByTimeocicommitted,
	"holdingquantity":  ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByHoldingquantity,
}

// GetListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnumValues Enumerates the set of values for ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnum
func GetListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnumValues() []ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnum {
	values := make([]ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnum, 0)
	for _, v := range mappingListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnum {
		values = append(values, v)
	}
	return values
}

// GetListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnumStringValues Enumerates the set of values in String for ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnum
func GetListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnumStringValues() []string {
	return []string{
		"timeAvailable",
		"timeExpires",
		"timeUpdated",
		"timeOciCommitted",
		"holdingQuantity",
	}
}

// GetMappingListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnum(val string) (ListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnum, bool) {
	enum, ok := mappingListOccmDemandSignalDeliveryHoldingAvailabilitiesSortByEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
