# CreateBillingRefundRequestsRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** |  | [optional] 
**Items** | [**[]CreateBillingRefundRequestItem**](CreateBillingRefundRequestItem.md) |  | 
**ReasonCode** | [**BillingRefundReasonCode**](BillingRefundReasonCode.md) |  | 

## Methods

### NewCreateBillingRefundRequestsRequest

`func NewCreateBillingRefundRequestsRequest(items []CreateBillingRefundRequestItem, reasonCode BillingRefundReasonCode, ) *CreateBillingRefundRequestsRequest`

NewCreateBillingRefundRequestsRequest instantiates a new CreateBillingRefundRequestsRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateBillingRefundRequestsRequestWithDefaults

`func NewCreateBillingRefundRequestsRequestWithDefaults() *CreateBillingRefundRequestsRequest`

NewCreateBillingRefundRequestsRequestWithDefaults instantiates a new CreateBillingRefundRequestsRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *CreateBillingRefundRequestsRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *CreateBillingRefundRequestsRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *CreateBillingRefundRequestsRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *CreateBillingRefundRequestsRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetItems

`func (o *CreateBillingRefundRequestsRequest) GetItems() []CreateBillingRefundRequestItem`

GetItems returns the Items field if non-nil, zero value otherwise.

### GetItemsOk

`func (o *CreateBillingRefundRequestsRequest) GetItemsOk() (*[]CreateBillingRefundRequestItem, bool)`

GetItemsOk returns a tuple with the Items field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItems

`func (o *CreateBillingRefundRequestsRequest) SetItems(v []CreateBillingRefundRequestItem)`

SetItems sets Items field to given value.


### GetReasonCode

`func (o *CreateBillingRefundRequestsRequest) GetReasonCode() BillingRefundReasonCode`

GetReasonCode returns the ReasonCode field if non-nil, zero value otherwise.

### GetReasonCodeOk

`func (o *CreateBillingRefundRequestsRequest) GetReasonCodeOk() (*BillingRefundReasonCode, bool)`

GetReasonCodeOk returns a tuple with the ReasonCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReasonCode

`func (o *CreateBillingRefundRequestsRequest) SetReasonCode(v BillingRefundReasonCode)`

SetReasonCode sets ReasonCode field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


