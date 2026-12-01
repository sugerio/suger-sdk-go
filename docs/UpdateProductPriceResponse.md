# UpdateProductPriceResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**OperationId** | Pointer to **string** | OperationId is the workflow id; poll it via GetOperationV2. | [optional] 
**Results** | Pointer to [**[]UnifiedPriceResult**](UnifiedPriceResult.md) | Results lists, per submitted item, whether it was matched (UPDATE) or newly created (CREATE). | [optional] 
**Status** | Pointer to **string** | Status of the request at submission time. | [optional] 

## Methods

### NewUpdateProductPriceResponse

`func NewUpdateProductPriceResponse() *UpdateProductPriceResponse`

NewUpdateProductPriceResponse instantiates a new UpdateProductPriceResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateProductPriceResponseWithDefaults

`func NewUpdateProductPriceResponseWithDefaults() *UpdateProductPriceResponse`

NewUpdateProductPriceResponseWithDefaults instantiates a new UpdateProductPriceResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOperationId

`func (o *UpdateProductPriceResponse) GetOperationId() string`

GetOperationId returns the OperationId field if non-nil, zero value otherwise.

### GetOperationIdOk

`func (o *UpdateProductPriceResponse) GetOperationIdOk() (*string, bool)`

GetOperationIdOk returns a tuple with the OperationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperationId

`func (o *UpdateProductPriceResponse) SetOperationId(v string)`

SetOperationId sets OperationId field to given value.

### HasOperationId

`func (o *UpdateProductPriceResponse) HasOperationId() bool`

HasOperationId returns a boolean if a field has been set.

### GetResults

`func (o *UpdateProductPriceResponse) GetResults() []UnifiedPriceResult`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *UpdateProductPriceResponse) GetResultsOk() (*[]UnifiedPriceResult, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *UpdateProductPriceResponse) SetResults(v []UnifiedPriceResult)`

SetResults sets Results field to given value.

### HasResults

`func (o *UpdateProductPriceResponse) HasResults() bool`

HasResults returns a boolean if a field has been set.

### GetStatus

`func (o *UpdateProductPriceResponse) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *UpdateProductPriceResponse) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *UpdateProductPriceResponse) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *UpdateProductPriceResponse) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


