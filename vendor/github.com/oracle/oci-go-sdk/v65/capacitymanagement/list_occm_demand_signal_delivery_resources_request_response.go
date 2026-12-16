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

// ListOccmDemandSignalDeliveryResourcesRequest wrapper for the ListOccmDemandSignalDeliveryResources operation
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/ListOccmDemandSignalDeliveryResources.go.html to see an example of how to use ListOccmDemandSignalDeliveryResourcesRequest.
type ListOccmDemandSignalDeliveryResourcesRequest struct {

	// The ocid of the compartment or tenancy in which resources are to be listed. This will also be used for authorization purposes.
	CompartmentId *string `mandatory:"true" contributesTo:"query" name:"compartmentId"`

	// Filter by the exact saved demand signal OCID, intersecting compartment and all other filters.
	OccmDemandSignalId *string `mandatory:"false" contributesTo:"query" name:"occmDemandSignalId"`

	// A query parameter to filter the list of demand signal items based on it's OCID.
	OccmDemandSignalItemId *string `mandatory:"false" contributesTo:"query" name:"occmDemandSignalItemId"`

	// Filter by the exact demand signal delivery OCID attributed to the supplied resource.
	OccmDemandSignalDeliveryId *string `mandatory:"false" contributesTo:"query" name:"occmDemandSignalDeliveryId"`

	// Filter by the saved capacity movement request identifier.
	CapacityMoveRequestId *string `mandatory:"false" contributesTo:"query" name:"capacityMoveRequestId"`

	// Filter by the exact region where the resource became available to the customer.
	Region *string `mandatory:"false" contributesTo:"query" name:"region"`

	// Filter by the exact customer-visible availability domain of the supplied resource.
	AvailabilityDomain *string `mandatory:"false" contributesTo:"query" name:"availabilityDomain"`

	// Inclusive lower bound on the actual time a resource became available to the customer; match timeSupplied at or after this instant.
	// Supply an RFC 3339 timestamp with a timezone. Date-only values are invalid. Either bound may be
	// omitted; equal bounds are valid. An invalid timestamp or a From bound after To returns 400.
	// Compare timestamp instants before pagination.
	// A missing saved timeSupplied is an internal data error and returns 500. Continuation tokens bind both bounds.
	TimeSuppliedFrom *common.SDKTime `mandatory:"false" contributesTo:"query" name:"timeSuppliedFrom"`

	// Inclusive upper bound on the actual time a resource became available to the customer; match timeSupplied at or before this instant.
	// Supply an RFC 3339 timestamp with a timezone. Date-only values are invalid. Either bound may be
	// omitted; equal bounds are valid. An invalid timestamp or a From bound after To returns 400.
	// Compare timestamp instants before pagination.
	// A missing saved timeSupplied is an internal data error and returns 500. Continuation tokens bind both bounds.
	TimeSuppliedTo *common.SDKTime `mandatory:"false" contributesTo:"query" name:"timeSuppliedTo"`

	// The maximum number of items to return.
	Limit *int `mandatory:"false" contributesTo:"query" name:"limit"`

	// A token representing the position at which to start retrieving results. This must come from `opc-next-page` header field of a previous response.
	Page *string `mandatory:"false" contributesTo:"query" name:"page"`

	// The sort order to use, either 'ASC' or 'DESC'.
	SortOrder ListOccmDemandSignalDeliveryResourcesSortOrderEnum `mandatory:"false" contributesTo:"query" name:"sortOrder" omitEmpty:"true"`

	// Sort by the actual time the resource became available to the customer. Equal values use a stable internal record tie-breaker.
	SortBy ListOccmDemandSignalDeliveryResourcesSortByEnum `mandatory:"false" contributesTo:"query" name:"sortBy" omitEmpty:"true"`

	// The client request ID for tracing. The only valid characters for request IDs are letters, numbers,
	// underscore, and dash.
	OpcRequestId *string `mandatory:"false" contributesTo:"header" name:"opc-request-id"`

	// Metadata about the request. This information will not be transmitted to the service, but
	// represents information that the SDK will consume to drive retry behavior.
	RequestMetadata common.RequestMetadata
}

func (request ListOccmDemandSignalDeliveryResourcesRequest) String() string {
	return common.PointerString(request)
}

// HTTPRequest implements the OCIRequest interface
func (request ListOccmDemandSignalDeliveryResourcesRequest) HTTPRequest(method, path string, binaryRequestBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (http.Request, error) {

	_, err := request.ValidateEnumValue()
	if err != nil {
		return http.Request{}, err
	}
	return common.MakeDefaultHTTPRequestWithTaggedStructAndExtraHeaders(method, path, request, extraHeaders)
}

// BinaryRequestBody implements the OCIRequest interface
func (request ListOccmDemandSignalDeliveryResourcesRequest) BinaryRequestBody() (*common.OCIReadSeekCloser, bool) {

	return nil, false

}

// RetryPolicy implements the OCIRetryableRequest interface. This retrieves the specified retry policy.
func (request ListOccmDemandSignalDeliveryResourcesRequest) RetryPolicy() *common.RetryPolicy {
	return request.RequestMetadata.RetryPolicy
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (request ListOccmDemandSignalDeliveryResourcesRequest) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingListOccmDemandSignalDeliveryResourcesSortOrderEnum(string(request.SortOrder)); !ok && request.SortOrder != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for SortOrder: %s. Supported values are: %s.", request.SortOrder, strings.Join(GetListOccmDemandSignalDeliveryResourcesSortOrderEnumStringValues(), ",")))
	}
	if _, ok := GetMappingListOccmDemandSignalDeliveryResourcesSortByEnum(string(request.SortBy)); !ok && request.SortBy != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for SortBy: %s. Supported values are: %s.", request.SortBy, strings.Join(GetListOccmDemandSignalDeliveryResourcesSortByEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// ListOccmDemandSignalDeliveryResourcesResponse wrapper for the ListOccmDemandSignalDeliveryResources operation
type ListOccmDemandSignalDeliveryResourcesResponse struct {

	// The underlying http response
	RawResponse *http.Response

	// A list of OccmDemandSignalDeliveryResourceCollection instances
	OccmDemandSignalDeliveryResourceCollection `presentIn:"body"`

	// The request ID for tracing.
	OpcRequestId *string `presentIn:"header" name:"opc-request-id"`

	// The opaque continuation token, present only when another page exists.
	OpcNextPage *string `presentIn:"header" name:"opc-next-page"`
}

func (response ListOccmDemandSignalDeliveryResourcesResponse) String() string {
	return common.PointerString(response)
}

// HTTPResponse implements the OCIResponse interface
func (response ListOccmDemandSignalDeliveryResourcesResponse) HTTPResponse() *http.Response {
	return response.RawResponse
}

// ListOccmDemandSignalDeliveryResourcesSortOrderEnum Enum with underlying type: string
type ListOccmDemandSignalDeliveryResourcesSortOrderEnum string

// Set of constants representing the allowable values for ListOccmDemandSignalDeliveryResourcesSortOrderEnum
const (
	ListOccmDemandSignalDeliveryResourcesSortOrderAsc  ListOccmDemandSignalDeliveryResourcesSortOrderEnum = "ASC"
	ListOccmDemandSignalDeliveryResourcesSortOrderDesc ListOccmDemandSignalDeliveryResourcesSortOrderEnum = "DESC"
)

var mappingListOccmDemandSignalDeliveryResourcesSortOrderEnum = map[string]ListOccmDemandSignalDeliveryResourcesSortOrderEnum{
	"ASC":  ListOccmDemandSignalDeliveryResourcesSortOrderAsc,
	"DESC": ListOccmDemandSignalDeliveryResourcesSortOrderDesc,
}

var mappingListOccmDemandSignalDeliveryResourcesSortOrderEnumLowerCase = map[string]ListOccmDemandSignalDeliveryResourcesSortOrderEnum{
	"asc":  ListOccmDemandSignalDeliveryResourcesSortOrderAsc,
	"desc": ListOccmDemandSignalDeliveryResourcesSortOrderDesc,
}

// GetListOccmDemandSignalDeliveryResourcesSortOrderEnumValues Enumerates the set of values for ListOccmDemandSignalDeliveryResourcesSortOrderEnum
func GetListOccmDemandSignalDeliveryResourcesSortOrderEnumValues() []ListOccmDemandSignalDeliveryResourcesSortOrderEnum {
	values := make([]ListOccmDemandSignalDeliveryResourcesSortOrderEnum, 0)
	for _, v := range mappingListOccmDemandSignalDeliveryResourcesSortOrderEnum {
		values = append(values, v)
	}
	return values
}

// GetListOccmDemandSignalDeliveryResourcesSortOrderEnumStringValues Enumerates the set of values in String for ListOccmDemandSignalDeliveryResourcesSortOrderEnum
func GetListOccmDemandSignalDeliveryResourcesSortOrderEnumStringValues() []string {
	return []string{
		"ASC",
		"DESC",
	}
}

// GetMappingListOccmDemandSignalDeliveryResourcesSortOrderEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingListOccmDemandSignalDeliveryResourcesSortOrderEnum(val string) (ListOccmDemandSignalDeliveryResourcesSortOrderEnum, bool) {
	enum, ok := mappingListOccmDemandSignalDeliveryResourcesSortOrderEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}

// ListOccmDemandSignalDeliveryResourcesSortByEnum Enum with underlying type: string
type ListOccmDemandSignalDeliveryResourcesSortByEnum string

// Set of constants representing the allowable values for ListOccmDemandSignalDeliveryResourcesSortByEnum
const (
	ListOccmDemandSignalDeliveryResourcesSortByTimesupplied ListOccmDemandSignalDeliveryResourcesSortByEnum = "timeSupplied"
)

var mappingListOccmDemandSignalDeliveryResourcesSortByEnum = map[string]ListOccmDemandSignalDeliveryResourcesSortByEnum{
	"timeSupplied": ListOccmDemandSignalDeliveryResourcesSortByTimesupplied,
}

var mappingListOccmDemandSignalDeliveryResourcesSortByEnumLowerCase = map[string]ListOccmDemandSignalDeliveryResourcesSortByEnum{
	"timesupplied": ListOccmDemandSignalDeliveryResourcesSortByTimesupplied,
}

// GetListOccmDemandSignalDeliveryResourcesSortByEnumValues Enumerates the set of values for ListOccmDemandSignalDeliveryResourcesSortByEnum
func GetListOccmDemandSignalDeliveryResourcesSortByEnumValues() []ListOccmDemandSignalDeliveryResourcesSortByEnum {
	values := make([]ListOccmDemandSignalDeliveryResourcesSortByEnum, 0)
	for _, v := range mappingListOccmDemandSignalDeliveryResourcesSortByEnum {
		values = append(values, v)
	}
	return values
}

// GetListOccmDemandSignalDeliveryResourcesSortByEnumStringValues Enumerates the set of values in String for ListOccmDemandSignalDeliveryResourcesSortByEnum
func GetListOccmDemandSignalDeliveryResourcesSortByEnumStringValues() []string {
	return []string{
		"timeSupplied",
	}
}

// GetMappingListOccmDemandSignalDeliveryResourcesSortByEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingListOccmDemandSignalDeliveryResourcesSortByEnum(val string) (ListOccmDemandSignalDeliveryResourcesSortByEnum, bool) {
	enum, ok := mappingListOccmDemandSignalDeliveryResourcesSortByEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
