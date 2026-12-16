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

// ListOccmDemandSignalItemFulfillmentsRequest wrapper for the ListOccmDemandSignalItemFulfillments operation
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/ListOccmDemandSignalItemFulfillments.go.html to see an example of how to use ListOccmDemandSignalItemFulfillmentsRequest.
type ListOccmDemandSignalItemFulfillmentsRequest struct {

	// The owning compartment or tenancy OCID. Required unless occmDemandSignalItemId is supplied.
	// For an ID-only lookup, resolve and authorize the saved owning compartment internally using
	// DELIVERY_INSPECT; the caller does not need DELIVERY_READ. Other filters do not replace this
	// scope requirement. When both parameters are supplied, the resource must belong to this compartment.
	CompartmentId *string `mandatory:"false" contributesTo:"query" name:"compartmentId"`

	// Filter by the exact saved demand signal version OCID.
	OccmDemandSignalId *string `mandatory:"false" contributesTo:"query" name:"occmDemandSignalId"`

	// A query parameter to filter the list of demand signal items based on it's OCID.
	OccmDemandSignalItemId *string `mandatory:"false" contributesTo:"query" name:"occmDemandSignalItemId"`

	// Filter by the current fulfillment status. Unknown status matches only when this filter is omitted.
	Status ListOccmDemandSignalItemFulfillmentsStatusEnum `mandatory:"false" contributesTo:"query" name:"status" omitEmpty:"true"`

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
	SortOrder ListOccmDemandSignalItemFulfillmentsSortOrderEnum `mandatory:"false" contributesTo:"query" name:"sortOrder" omitEmpty:"true"`

	// Sort by the selected resource OCID or a fulfillment quantity. Quantity sorts use numeric
	// order, place unknown values last for ASC and DESC, and break ties by resource OCID ascending.
	// Quantity sorts calculate the full matching result on each page; prefer ID sorting for lower latency.
	// The default sort order is DESC.
	SortBy ListOccmDemandSignalItemFulfillmentsSortByEnum `mandatory:"false" contributesTo:"query" name:"sortBy" omitEmpty:"true"`

	// The client request ID for tracing. The only valid characters for request IDs are letters, numbers,
	// underscore, and dash.
	OpcRequestId *string `mandatory:"false" contributesTo:"header" name:"opc-request-id"`

	// Metadata about the request. This information will not be transmitted to the service, but
	// represents information that the SDK will consume to drive retry behavior.
	RequestMetadata common.RequestMetadata
}

func (request ListOccmDemandSignalItemFulfillmentsRequest) String() string {
	return common.PointerString(request)
}

// HTTPRequest implements the OCIRequest interface
func (request ListOccmDemandSignalItemFulfillmentsRequest) HTTPRequest(method, path string, binaryRequestBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (http.Request, error) {

	_, err := request.ValidateEnumValue()
	if err != nil {
		return http.Request{}, err
	}
	return common.MakeDefaultHTTPRequestWithTaggedStructAndExtraHeaders(method, path, request, extraHeaders)
}

// BinaryRequestBody implements the OCIRequest interface
func (request ListOccmDemandSignalItemFulfillmentsRequest) BinaryRequestBody() (*common.OCIReadSeekCloser, bool) {

	return nil, false

}

// RetryPolicy implements the OCIRetryableRequest interface. This retrieves the specified retry policy.
func (request ListOccmDemandSignalItemFulfillmentsRequest) RetryPolicy() *common.RetryPolicy {
	return request.RequestMetadata.RetryPolicy
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (request ListOccmDemandSignalItemFulfillmentsRequest) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingListOccmDemandSignalItemFulfillmentsStatusEnum(string(request.Status)); !ok && request.Status != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Status: %s. Supported values are: %s.", request.Status, strings.Join(GetListOccmDemandSignalItemFulfillmentsStatusEnumStringValues(), ",")))
	}
	if _, ok := GetMappingListOccmDemandSignalItemFulfillmentsSortOrderEnum(string(request.SortOrder)); !ok && request.SortOrder != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for SortOrder: %s. Supported values are: %s.", request.SortOrder, strings.Join(GetListOccmDemandSignalItemFulfillmentsSortOrderEnumStringValues(), ",")))
	}
	if _, ok := GetMappingListOccmDemandSignalItemFulfillmentsSortByEnum(string(request.SortBy)); !ok && request.SortBy != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for SortBy: %s. Supported values are: %s.", request.SortBy, strings.Join(GetListOccmDemandSignalItemFulfillmentsSortByEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// ListOccmDemandSignalItemFulfillmentsResponse wrapper for the ListOccmDemandSignalItemFulfillments operation
type ListOccmDemandSignalItemFulfillmentsResponse struct {

	// The underlying http response
	RawResponse *http.Response

	// A list of OccmDemandSignalItemFulfillmentCollection instances
	OccmDemandSignalItemFulfillmentCollection `presentIn:"body"`

	// The request ID for tracing.
	OpcRequestId *string `presentIn:"header" name:"opc-request-id"`

	// The opaque continuation token, present only when another page exists.
	OpcNextPage *string `presentIn:"header" name:"opc-next-page"`
}

func (response ListOccmDemandSignalItemFulfillmentsResponse) String() string {
	return common.PointerString(response)
}

// HTTPResponse implements the OCIResponse interface
func (response ListOccmDemandSignalItemFulfillmentsResponse) HTTPResponse() *http.Response {
	return response.RawResponse
}

// ListOccmDemandSignalItemFulfillmentsStatusEnum Enum with underlying type: string
type ListOccmDemandSignalItemFulfillmentsStatusEnum string

// Set of constants representing the allowable values for ListOccmDemandSignalItemFulfillmentsStatusEnum
const (
	ListOccmDemandSignalItemFulfillmentsStatusNotCommitted      ListOccmDemandSignalItemFulfillmentsStatusEnum = "NOT_COMMITTED"
	ListOccmDemandSignalItemFulfillmentsStatusNotSupplied       ListOccmDemandSignalItemFulfillmentsStatusEnum = "NOT_SUPPLIED"
	ListOccmDemandSignalItemFulfillmentsStatusPartiallySupplied ListOccmDemandSignalItemFulfillmentsStatusEnum = "PARTIALLY_SUPPLIED"
	ListOccmDemandSignalItemFulfillmentsStatusSupplied          ListOccmDemandSignalItemFulfillmentsStatusEnum = "SUPPLIED"
)

var mappingListOccmDemandSignalItemFulfillmentsStatusEnum = map[string]ListOccmDemandSignalItemFulfillmentsStatusEnum{
	"NOT_COMMITTED":      ListOccmDemandSignalItemFulfillmentsStatusNotCommitted,
	"NOT_SUPPLIED":       ListOccmDemandSignalItemFulfillmentsStatusNotSupplied,
	"PARTIALLY_SUPPLIED": ListOccmDemandSignalItemFulfillmentsStatusPartiallySupplied,
	"SUPPLIED":           ListOccmDemandSignalItemFulfillmentsStatusSupplied,
}

var mappingListOccmDemandSignalItemFulfillmentsStatusEnumLowerCase = map[string]ListOccmDemandSignalItemFulfillmentsStatusEnum{
	"not_committed":      ListOccmDemandSignalItemFulfillmentsStatusNotCommitted,
	"not_supplied":       ListOccmDemandSignalItemFulfillmentsStatusNotSupplied,
	"partially_supplied": ListOccmDemandSignalItemFulfillmentsStatusPartiallySupplied,
	"supplied":           ListOccmDemandSignalItemFulfillmentsStatusSupplied,
}

// GetListOccmDemandSignalItemFulfillmentsStatusEnumValues Enumerates the set of values for ListOccmDemandSignalItemFulfillmentsStatusEnum
func GetListOccmDemandSignalItemFulfillmentsStatusEnumValues() []ListOccmDemandSignalItemFulfillmentsStatusEnum {
	values := make([]ListOccmDemandSignalItemFulfillmentsStatusEnum, 0)
	for _, v := range mappingListOccmDemandSignalItemFulfillmentsStatusEnum {
		values = append(values, v)
	}
	return values
}

// GetListOccmDemandSignalItemFulfillmentsStatusEnumStringValues Enumerates the set of values in String for ListOccmDemandSignalItemFulfillmentsStatusEnum
func GetListOccmDemandSignalItemFulfillmentsStatusEnumStringValues() []string {
	return []string{
		"NOT_COMMITTED",
		"NOT_SUPPLIED",
		"PARTIALLY_SUPPLIED",
		"SUPPLIED",
	}
}

// GetMappingListOccmDemandSignalItemFulfillmentsStatusEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingListOccmDemandSignalItemFulfillmentsStatusEnum(val string) (ListOccmDemandSignalItemFulfillmentsStatusEnum, bool) {
	enum, ok := mappingListOccmDemandSignalItemFulfillmentsStatusEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}

// ListOccmDemandSignalItemFulfillmentsSortOrderEnum Enum with underlying type: string
type ListOccmDemandSignalItemFulfillmentsSortOrderEnum string

// Set of constants representing the allowable values for ListOccmDemandSignalItemFulfillmentsSortOrderEnum
const (
	ListOccmDemandSignalItemFulfillmentsSortOrderAsc  ListOccmDemandSignalItemFulfillmentsSortOrderEnum = "ASC"
	ListOccmDemandSignalItemFulfillmentsSortOrderDesc ListOccmDemandSignalItemFulfillmentsSortOrderEnum = "DESC"
)

var mappingListOccmDemandSignalItemFulfillmentsSortOrderEnum = map[string]ListOccmDemandSignalItemFulfillmentsSortOrderEnum{
	"ASC":  ListOccmDemandSignalItemFulfillmentsSortOrderAsc,
	"DESC": ListOccmDemandSignalItemFulfillmentsSortOrderDesc,
}

var mappingListOccmDemandSignalItemFulfillmentsSortOrderEnumLowerCase = map[string]ListOccmDemandSignalItemFulfillmentsSortOrderEnum{
	"asc":  ListOccmDemandSignalItemFulfillmentsSortOrderAsc,
	"desc": ListOccmDemandSignalItemFulfillmentsSortOrderDesc,
}

// GetListOccmDemandSignalItemFulfillmentsSortOrderEnumValues Enumerates the set of values for ListOccmDemandSignalItemFulfillmentsSortOrderEnum
func GetListOccmDemandSignalItemFulfillmentsSortOrderEnumValues() []ListOccmDemandSignalItemFulfillmentsSortOrderEnum {
	values := make([]ListOccmDemandSignalItemFulfillmentsSortOrderEnum, 0)
	for _, v := range mappingListOccmDemandSignalItemFulfillmentsSortOrderEnum {
		values = append(values, v)
	}
	return values
}

// GetListOccmDemandSignalItemFulfillmentsSortOrderEnumStringValues Enumerates the set of values in String for ListOccmDemandSignalItemFulfillmentsSortOrderEnum
func GetListOccmDemandSignalItemFulfillmentsSortOrderEnumStringValues() []string {
	return []string{
		"ASC",
		"DESC",
	}
}

// GetMappingListOccmDemandSignalItemFulfillmentsSortOrderEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingListOccmDemandSignalItemFulfillmentsSortOrderEnum(val string) (ListOccmDemandSignalItemFulfillmentsSortOrderEnum, bool) {
	enum, ok := mappingListOccmDemandSignalItemFulfillmentsSortOrderEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}

// ListOccmDemandSignalItemFulfillmentsSortByEnum Enum with underlying type: string
type ListOccmDemandSignalItemFulfillmentsSortByEnum string

// Set of constants representing the allowable values for ListOccmDemandSignalItemFulfillmentsSortByEnum
const (
	ListOccmDemandSignalItemFulfillmentsSortByDemandsignalitemid    ListOccmDemandSignalItemFulfillmentsSortByEnum = "demandSignalItemId"
	ListOccmDemandSignalItemFulfillmentsSortByOcicommittedquantity  ListOccmDemandSignalItemFulfillmentsSortByEnum = "ociCommittedQuantity"
	ListOccmDemandSignalItemFulfillmentsSortByRequestablequantity   ListOccmDemandSignalItemFulfillmentsSortByEnum = "requestableQuantity"
	ListOccmDemandSignalItemFulfillmentsSortByPendingsupplyquantity ListOccmDemandSignalItemFulfillmentsSortByEnum = "pendingSupplyQuantity"
	ListOccmDemandSignalItemFulfillmentsSortBySuppliedquantity      ListOccmDemandSignalItemFulfillmentsSortByEnum = "suppliedQuantity"
	ListOccmDemandSignalItemFulfillmentsSortByRemainingquantity     ListOccmDemandSignalItemFulfillmentsSortByEnum = "remainingQuantity"
	ListOccmDemandSignalItemFulfillmentsSortByDelayedquantity       ListOccmDemandSignalItemFulfillmentsSortByEnum = "delayedQuantity"
	ListOccmDemandSignalItemFulfillmentsSortByOverduequantity       ListOccmDemandSignalItemFulfillmentsSortByEnum = "overdueQuantity"
)

var mappingListOccmDemandSignalItemFulfillmentsSortByEnum = map[string]ListOccmDemandSignalItemFulfillmentsSortByEnum{
	"demandSignalItemId":    ListOccmDemandSignalItemFulfillmentsSortByDemandsignalitemid,
	"ociCommittedQuantity":  ListOccmDemandSignalItemFulfillmentsSortByOcicommittedquantity,
	"requestableQuantity":   ListOccmDemandSignalItemFulfillmentsSortByRequestablequantity,
	"pendingSupplyQuantity": ListOccmDemandSignalItemFulfillmentsSortByPendingsupplyquantity,
	"suppliedQuantity":      ListOccmDemandSignalItemFulfillmentsSortBySuppliedquantity,
	"remainingQuantity":     ListOccmDemandSignalItemFulfillmentsSortByRemainingquantity,
	"delayedQuantity":       ListOccmDemandSignalItemFulfillmentsSortByDelayedquantity,
	"overdueQuantity":       ListOccmDemandSignalItemFulfillmentsSortByOverduequantity,
}

var mappingListOccmDemandSignalItemFulfillmentsSortByEnumLowerCase = map[string]ListOccmDemandSignalItemFulfillmentsSortByEnum{
	"demandsignalitemid":    ListOccmDemandSignalItemFulfillmentsSortByDemandsignalitemid,
	"ocicommittedquantity":  ListOccmDemandSignalItemFulfillmentsSortByOcicommittedquantity,
	"requestablequantity":   ListOccmDemandSignalItemFulfillmentsSortByRequestablequantity,
	"pendingsupplyquantity": ListOccmDemandSignalItemFulfillmentsSortByPendingsupplyquantity,
	"suppliedquantity":      ListOccmDemandSignalItemFulfillmentsSortBySuppliedquantity,
	"remainingquantity":     ListOccmDemandSignalItemFulfillmentsSortByRemainingquantity,
	"delayedquantity":       ListOccmDemandSignalItemFulfillmentsSortByDelayedquantity,
	"overduequantity":       ListOccmDemandSignalItemFulfillmentsSortByOverduequantity,
}

// GetListOccmDemandSignalItemFulfillmentsSortByEnumValues Enumerates the set of values for ListOccmDemandSignalItemFulfillmentsSortByEnum
func GetListOccmDemandSignalItemFulfillmentsSortByEnumValues() []ListOccmDemandSignalItemFulfillmentsSortByEnum {
	values := make([]ListOccmDemandSignalItemFulfillmentsSortByEnum, 0)
	for _, v := range mappingListOccmDemandSignalItemFulfillmentsSortByEnum {
		values = append(values, v)
	}
	return values
}

// GetListOccmDemandSignalItemFulfillmentsSortByEnumStringValues Enumerates the set of values in String for ListOccmDemandSignalItemFulfillmentsSortByEnum
func GetListOccmDemandSignalItemFulfillmentsSortByEnumStringValues() []string {
	return []string{
		"demandSignalItemId",
		"ociCommittedQuantity",
		"requestableQuantity",
		"pendingSupplyQuantity",
		"suppliedQuantity",
		"remainingQuantity",
		"delayedQuantity",
		"overdueQuantity",
	}
}

// GetMappingListOccmDemandSignalItemFulfillmentsSortByEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingListOccmDemandSignalItemFulfillmentsSortByEnum(val string) (ListOccmDemandSignalItemFulfillmentsSortByEnum, bool) {
	enum, ok := mappingListOccmDemandSignalItemFulfillmentsSortByEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
