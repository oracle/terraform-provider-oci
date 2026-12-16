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

// ListOccmDemandSignalDeliveryFulfillmentsRequest wrapper for the ListOccmDemandSignalDeliveryFulfillments operation
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/ListOccmDemandSignalDeliveryFulfillments.go.html to see an example of how to use ListOccmDemandSignalDeliveryFulfillmentsRequest.
type ListOccmDemandSignalDeliveryFulfillmentsRequest struct {

	// The owning compartment or tenancy OCID. Required unless occmDemandSignalDeliveryId is supplied.
	// For an ID-only lookup, resolve and authorize the saved owning compartment internally using
	// DELIVERY_INSPECT; the caller does not need DELIVERY_READ. Other filters do not replace this
	// scope requirement. When both parameters are supplied, the resource must belong to this compartment.
	CompartmentId *string `mandatory:"false" contributesTo:"query" name:"compartmentId"`

	// Filter by the exact saved demand signal version OCID.
	OccmDemandSignalId *string `mandatory:"false" contributesTo:"query" name:"occmDemandSignalId"`

	// A query parameter to filter the list of demand signal items based on it's OCID.
	OccmDemandSignalItemId *string `mandatory:"false" contributesTo:"query" name:"occmDemandSignalItemId"`

	// Filter by the exact saved demand signal delivery OCID.
	OccmDemandSignalDeliveryId *string `mandatory:"false" contributesTo:"query" name:"occmDemandSignalDeliveryId"`

	// Filter by the current fulfillment status. Unknown status matches only when this filter is omitted.
	Status ListOccmDemandSignalDeliveryFulfillmentsStatusEnum `mandatory:"false" contributesTo:"query" name:"status" omitEmpty:"true"`

	// Include commitments on or after this inclusive UTC calendar date (YYYY-MM-DD).
	// Compare against the latest saved delivery timeDelivered. Either bound may be omitted;
	// when both are supplied, ociCommittedDateFrom must not be after ociCommittedDateTo.
	// Item lists match when at least one nondeleted delivery is within the complete range;
	// returned item quantities still cover all deliveries. Unknown or invalid saved dates do not
	// match an active date filter. Delivery lists compare the selected delivery's date.
	OciCommittedDateFrom *string `mandatory:"false" contributesTo:"query" name:"ociCommittedDateFrom"`

	// Include commitments on or before this inclusive UTC calendar date (YYYY-MM-DD).
	// Compare against the latest saved delivery timeDelivered. Either bound may be omitted;
	// when both are supplied, ociCommittedDateFrom must not be after ociCommittedDateTo.
	// Item lists match when at least one nondeleted delivery is within the complete range;
	// returned item quantities still cover all deliveries. Unknown or invalid saved dates do not
	// match an active date filter. Delivery lists compare the selected delivery's date.
	OciCommittedDateTo *string `mandatory:"false" contributesTo:"query" name:"ociCommittedDateTo"`

	// The maximum number of items to return.
	Limit *int `mandatory:"false" contributesTo:"query" name:"limit"`

	// A token representing the position at which to start retrieving results. This must come from `opc-next-page` header field of a previous response.
	Page *string `mandatory:"false" contributesTo:"query" name:"page"`

	// The sort order to use, either 'ASC' or 'DESC'.
	SortOrder ListOccmDemandSignalDeliveryFulfillmentsSortOrderEnum `mandatory:"false" contributesTo:"query" name:"sortOrder" omitEmpty:"true"`

	// Sort by the selected resource OCID or a fulfillment quantity. Quantity sorts use numeric
	// order, place unknown values last for ASC and DESC, and break ties by resource OCID ascending.
	// Quantity sorts calculate the full matching result on each page; prefer ID sorting for lower latency.
	// The default sort order is DESC.
	SortBy ListOccmDemandSignalDeliveryFulfillmentsSortByEnum `mandatory:"false" contributesTo:"query" name:"sortBy" omitEmpty:"true"`

	// The client request ID for tracing. The only valid characters for request IDs are letters, numbers,
	// underscore, and dash.
	OpcRequestId *string `mandatory:"false" contributesTo:"header" name:"opc-request-id"`

	// Metadata about the request. This information will not be transmitted to the service, but
	// represents information that the SDK will consume to drive retry behavior.
	RequestMetadata common.RequestMetadata
}

func (request ListOccmDemandSignalDeliveryFulfillmentsRequest) String() string {
	return common.PointerString(request)
}

// HTTPRequest implements the OCIRequest interface
func (request ListOccmDemandSignalDeliveryFulfillmentsRequest) HTTPRequest(method, path string, binaryRequestBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (http.Request, error) {

	_, err := request.ValidateEnumValue()
	if err != nil {
		return http.Request{}, err
	}
	return common.MakeDefaultHTTPRequestWithTaggedStructAndExtraHeaders(method, path, request, extraHeaders)
}

// BinaryRequestBody implements the OCIRequest interface
func (request ListOccmDemandSignalDeliveryFulfillmentsRequest) BinaryRequestBody() (*common.OCIReadSeekCloser, bool) {

	return nil, false

}

// RetryPolicy implements the OCIRetryableRequest interface. This retrieves the specified retry policy.
func (request ListOccmDemandSignalDeliveryFulfillmentsRequest) RetryPolicy() *common.RetryPolicy {
	return request.RequestMetadata.RetryPolicy
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (request ListOccmDemandSignalDeliveryFulfillmentsRequest) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingListOccmDemandSignalDeliveryFulfillmentsStatusEnum(string(request.Status)); !ok && request.Status != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Status: %s. Supported values are: %s.", request.Status, strings.Join(GetListOccmDemandSignalDeliveryFulfillmentsStatusEnumStringValues(), ",")))
	}
	if _, ok := GetMappingListOccmDemandSignalDeliveryFulfillmentsSortOrderEnum(string(request.SortOrder)); !ok && request.SortOrder != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for SortOrder: %s. Supported values are: %s.", request.SortOrder, strings.Join(GetListOccmDemandSignalDeliveryFulfillmentsSortOrderEnumStringValues(), ",")))
	}
	if _, ok := GetMappingListOccmDemandSignalDeliveryFulfillmentsSortByEnum(string(request.SortBy)); !ok && request.SortBy != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for SortBy: %s. Supported values are: %s.", request.SortBy, strings.Join(GetListOccmDemandSignalDeliveryFulfillmentsSortByEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// ListOccmDemandSignalDeliveryFulfillmentsResponse wrapper for the ListOccmDemandSignalDeliveryFulfillments operation
type ListOccmDemandSignalDeliveryFulfillmentsResponse struct {

	// The underlying http response
	RawResponse *http.Response

	// A list of OccmDemandSignalDeliveryFulfillmentCollection instances
	OccmDemandSignalDeliveryFulfillmentCollection `presentIn:"body"`

	// The request ID for tracing.
	OpcRequestId *string `presentIn:"header" name:"opc-request-id"`

	// The opaque continuation token, present only when another page exists.
	OpcNextPage *string `presentIn:"header" name:"opc-next-page"`
}

func (response ListOccmDemandSignalDeliveryFulfillmentsResponse) String() string {
	return common.PointerString(response)
}

// HTTPResponse implements the OCIResponse interface
func (response ListOccmDemandSignalDeliveryFulfillmentsResponse) HTTPResponse() *http.Response {
	return response.RawResponse
}

// ListOccmDemandSignalDeliveryFulfillmentsStatusEnum Enum with underlying type: string
type ListOccmDemandSignalDeliveryFulfillmentsStatusEnum string

// Set of constants representing the allowable values for ListOccmDemandSignalDeliveryFulfillmentsStatusEnum
const (
	ListOccmDemandSignalDeliveryFulfillmentsStatusNotCommitted      ListOccmDemandSignalDeliveryFulfillmentsStatusEnum = "NOT_COMMITTED"
	ListOccmDemandSignalDeliveryFulfillmentsStatusNotSupplied       ListOccmDemandSignalDeliveryFulfillmentsStatusEnum = "NOT_SUPPLIED"
	ListOccmDemandSignalDeliveryFulfillmentsStatusPartiallySupplied ListOccmDemandSignalDeliveryFulfillmentsStatusEnum = "PARTIALLY_SUPPLIED"
	ListOccmDemandSignalDeliveryFulfillmentsStatusSupplied          ListOccmDemandSignalDeliveryFulfillmentsStatusEnum = "SUPPLIED"
)

var mappingListOccmDemandSignalDeliveryFulfillmentsStatusEnum = map[string]ListOccmDemandSignalDeliveryFulfillmentsStatusEnum{
	"NOT_COMMITTED":      ListOccmDemandSignalDeliveryFulfillmentsStatusNotCommitted,
	"NOT_SUPPLIED":       ListOccmDemandSignalDeliveryFulfillmentsStatusNotSupplied,
	"PARTIALLY_SUPPLIED": ListOccmDemandSignalDeliveryFulfillmentsStatusPartiallySupplied,
	"SUPPLIED":           ListOccmDemandSignalDeliveryFulfillmentsStatusSupplied,
}

var mappingListOccmDemandSignalDeliveryFulfillmentsStatusEnumLowerCase = map[string]ListOccmDemandSignalDeliveryFulfillmentsStatusEnum{
	"not_committed":      ListOccmDemandSignalDeliveryFulfillmentsStatusNotCommitted,
	"not_supplied":       ListOccmDemandSignalDeliveryFulfillmentsStatusNotSupplied,
	"partially_supplied": ListOccmDemandSignalDeliveryFulfillmentsStatusPartiallySupplied,
	"supplied":           ListOccmDemandSignalDeliveryFulfillmentsStatusSupplied,
}

// GetListOccmDemandSignalDeliveryFulfillmentsStatusEnumValues Enumerates the set of values for ListOccmDemandSignalDeliveryFulfillmentsStatusEnum
func GetListOccmDemandSignalDeliveryFulfillmentsStatusEnumValues() []ListOccmDemandSignalDeliveryFulfillmentsStatusEnum {
	values := make([]ListOccmDemandSignalDeliveryFulfillmentsStatusEnum, 0)
	for _, v := range mappingListOccmDemandSignalDeliveryFulfillmentsStatusEnum {
		values = append(values, v)
	}
	return values
}

// GetListOccmDemandSignalDeliveryFulfillmentsStatusEnumStringValues Enumerates the set of values in String for ListOccmDemandSignalDeliveryFulfillmentsStatusEnum
func GetListOccmDemandSignalDeliveryFulfillmentsStatusEnumStringValues() []string {
	return []string{
		"NOT_COMMITTED",
		"NOT_SUPPLIED",
		"PARTIALLY_SUPPLIED",
		"SUPPLIED",
	}
}

// GetMappingListOccmDemandSignalDeliveryFulfillmentsStatusEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingListOccmDemandSignalDeliveryFulfillmentsStatusEnum(val string) (ListOccmDemandSignalDeliveryFulfillmentsStatusEnum, bool) {
	enum, ok := mappingListOccmDemandSignalDeliveryFulfillmentsStatusEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}

// ListOccmDemandSignalDeliveryFulfillmentsSortOrderEnum Enum with underlying type: string
type ListOccmDemandSignalDeliveryFulfillmentsSortOrderEnum string

// Set of constants representing the allowable values for ListOccmDemandSignalDeliveryFulfillmentsSortOrderEnum
const (
	ListOccmDemandSignalDeliveryFulfillmentsSortOrderAsc  ListOccmDemandSignalDeliveryFulfillmentsSortOrderEnum = "ASC"
	ListOccmDemandSignalDeliveryFulfillmentsSortOrderDesc ListOccmDemandSignalDeliveryFulfillmentsSortOrderEnum = "DESC"
)

var mappingListOccmDemandSignalDeliveryFulfillmentsSortOrderEnum = map[string]ListOccmDemandSignalDeliveryFulfillmentsSortOrderEnum{
	"ASC":  ListOccmDemandSignalDeliveryFulfillmentsSortOrderAsc,
	"DESC": ListOccmDemandSignalDeliveryFulfillmentsSortOrderDesc,
}

var mappingListOccmDemandSignalDeliveryFulfillmentsSortOrderEnumLowerCase = map[string]ListOccmDemandSignalDeliveryFulfillmentsSortOrderEnum{
	"asc":  ListOccmDemandSignalDeliveryFulfillmentsSortOrderAsc,
	"desc": ListOccmDemandSignalDeliveryFulfillmentsSortOrderDesc,
}

// GetListOccmDemandSignalDeliveryFulfillmentsSortOrderEnumValues Enumerates the set of values for ListOccmDemandSignalDeliveryFulfillmentsSortOrderEnum
func GetListOccmDemandSignalDeliveryFulfillmentsSortOrderEnumValues() []ListOccmDemandSignalDeliveryFulfillmentsSortOrderEnum {
	values := make([]ListOccmDemandSignalDeliveryFulfillmentsSortOrderEnum, 0)
	for _, v := range mappingListOccmDemandSignalDeliveryFulfillmentsSortOrderEnum {
		values = append(values, v)
	}
	return values
}

// GetListOccmDemandSignalDeliveryFulfillmentsSortOrderEnumStringValues Enumerates the set of values in String for ListOccmDemandSignalDeliveryFulfillmentsSortOrderEnum
func GetListOccmDemandSignalDeliveryFulfillmentsSortOrderEnumStringValues() []string {
	return []string{
		"ASC",
		"DESC",
	}
}

// GetMappingListOccmDemandSignalDeliveryFulfillmentsSortOrderEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingListOccmDemandSignalDeliveryFulfillmentsSortOrderEnum(val string) (ListOccmDemandSignalDeliveryFulfillmentsSortOrderEnum, bool) {
	enum, ok := mappingListOccmDemandSignalDeliveryFulfillmentsSortOrderEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}

// ListOccmDemandSignalDeliveryFulfillmentsSortByEnum Enum with underlying type: string
type ListOccmDemandSignalDeliveryFulfillmentsSortByEnum string

// Set of constants representing the allowable values for ListOccmDemandSignalDeliveryFulfillmentsSortByEnum
const (
	ListOccmDemandSignalDeliveryFulfillmentsSortByDemandsignaldeliveryid ListOccmDemandSignalDeliveryFulfillmentsSortByEnum = "demandSignalDeliveryId"
	ListOccmDemandSignalDeliveryFulfillmentsSortByOcicommittedquantity   ListOccmDemandSignalDeliveryFulfillmentsSortByEnum = "ociCommittedQuantity"
	ListOccmDemandSignalDeliveryFulfillmentsSortByRequestablequantity    ListOccmDemandSignalDeliveryFulfillmentsSortByEnum = "requestableQuantity"
	ListOccmDemandSignalDeliveryFulfillmentsSortByPendingsupplyquantity  ListOccmDemandSignalDeliveryFulfillmentsSortByEnum = "pendingSupplyQuantity"
	ListOccmDemandSignalDeliveryFulfillmentsSortBySuppliedquantity       ListOccmDemandSignalDeliveryFulfillmentsSortByEnum = "suppliedQuantity"
	ListOccmDemandSignalDeliveryFulfillmentsSortByRemainingquantity      ListOccmDemandSignalDeliveryFulfillmentsSortByEnum = "remainingQuantity"
	ListOccmDemandSignalDeliveryFulfillmentsSortByDelayedquantity        ListOccmDemandSignalDeliveryFulfillmentsSortByEnum = "delayedQuantity"
	ListOccmDemandSignalDeliveryFulfillmentsSortByOverduequantity        ListOccmDemandSignalDeliveryFulfillmentsSortByEnum = "overdueQuantity"
)

var mappingListOccmDemandSignalDeliveryFulfillmentsSortByEnum = map[string]ListOccmDemandSignalDeliveryFulfillmentsSortByEnum{
	"demandSignalDeliveryId": ListOccmDemandSignalDeliveryFulfillmentsSortByDemandsignaldeliveryid,
	"ociCommittedQuantity":   ListOccmDemandSignalDeliveryFulfillmentsSortByOcicommittedquantity,
	"requestableQuantity":    ListOccmDemandSignalDeliveryFulfillmentsSortByRequestablequantity,
	"pendingSupplyQuantity":  ListOccmDemandSignalDeliveryFulfillmentsSortByPendingsupplyquantity,
	"suppliedQuantity":       ListOccmDemandSignalDeliveryFulfillmentsSortBySuppliedquantity,
	"remainingQuantity":      ListOccmDemandSignalDeliveryFulfillmentsSortByRemainingquantity,
	"delayedQuantity":        ListOccmDemandSignalDeliveryFulfillmentsSortByDelayedquantity,
	"overdueQuantity":        ListOccmDemandSignalDeliveryFulfillmentsSortByOverduequantity,
}

var mappingListOccmDemandSignalDeliveryFulfillmentsSortByEnumLowerCase = map[string]ListOccmDemandSignalDeliveryFulfillmentsSortByEnum{
	"demandsignaldeliveryid": ListOccmDemandSignalDeliveryFulfillmentsSortByDemandsignaldeliveryid,
	"ocicommittedquantity":   ListOccmDemandSignalDeliveryFulfillmentsSortByOcicommittedquantity,
	"requestablequantity":    ListOccmDemandSignalDeliveryFulfillmentsSortByRequestablequantity,
	"pendingsupplyquantity":  ListOccmDemandSignalDeliveryFulfillmentsSortByPendingsupplyquantity,
	"suppliedquantity":       ListOccmDemandSignalDeliveryFulfillmentsSortBySuppliedquantity,
	"remainingquantity":      ListOccmDemandSignalDeliveryFulfillmentsSortByRemainingquantity,
	"delayedquantity":        ListOccmDemandSignalDeliveryFulfillmentsSortByDelayedquantity,
	"overduequantity":        ListOccmDemandSignalDeliveryFulfillmentsSortByOverduequantity,
}

// GetListOccmDemandSignalDeliveryFulfillmentsSortByEnumValues Enumerates the set of values for ListOccmDemandSignalDeliveryFulfillmentsSortByEnum
func GetListOccmDemandSignalDeliveryFulfillmentsSortByEnumValues() []ListOccmDemandSignalDeliveryFulfillmentsSortByEnum {
	values := make([]ListOccmDemandSignalDeliveryFulfillmentsSortByEnum, 0)
	for _, v := range mappingListOccmDemandSignalDeliveryFulfillmentsSortByEnum {
		values = append(values, v)
	}
	return values
}

// GetListOccmDemandSignalDeliveryFulfillmentsSortByEnumStringValues Enumerates the set of values in String for ListOccmDemandSignalDeliveryFulfillmentsSortByEnum
func GetListOccmDemandSignalDeliveryFulfillmentsSortByEnumStringValues() []string {
	return []string{
		"demandSignalDeliveryId",
		"ociCommittedQuantity",
		"requestableQuantity",
		"pendingSupplyQuantity",
		"suppliedQuantity",
		"remainingQuantity",
		"delayedQuantity",
		"overdueQuantity",
	}
}

// GetMappingListOccmDemandSignalDeliveryFulfillmentsSortByEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingListOccmDemandSignalDeliveryFulfillmentsSortByEnum(val string) (ListOccmDemandSignalDeliveryFulfillmentsSortByEnum, bool) {
	enum, ok := mappingListOccmDemandSignalDeliveryFulfillmentsSortByEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
