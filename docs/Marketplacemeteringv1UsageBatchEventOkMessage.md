# Marketplacemeteringv1UsageBatchEventOkMessage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Dimension** | Pointer to **string** | Dimension identifier | [optional] 
**EffectiveStartTime** | Pointer to **string** | Time in UTC when the usage event occurred | [optional] 
**Error** | Pointer to [**Marketplacemeteringv1UsageEventConflictResponse**](Marketplacemeteringv1UsageEventConflictResponse.md) |  | [optional] 
**MessageTime** | Pointer to **string** | Time this message was created in UTC | [optional] 
**PlanId** | Pointer to **string** | Plan associated with the purchased offer | [optional] 
**Quantity** | Pointer to **float32** | Number of units consumed | [optional] 
**ResourceId** | Pointer to **string** | Identifier of the resource against which usage is emitted | [optional] 
**ResourceUri** | Pointer to **string** | Identifier of the managed app resource against which usage is emitted | [optional] 
**Status** | Pointer to [**Marketplacemeteringv1UsageEventStatusEnum**](Marketplacemeteringv1UsageEventStatusEnum.md) | Status of the operation. | [optional] 
**UsageEventId** | Pointer to **string** | Unique identifier associated with the usage event | [optional] 

## Methods

### NewMarketplacemeteringv1UsageBatchEventOkMessage

`func NewMarketplacemeteringv1UsageBatchEventOkMessage() *Marketplacemeteringv1UsageBatchEventOkMessage`

NewMarketplacemeteringv1UsageBatchEventOkMessage instantiates a new Marketplacemeteringv1UsageBatchEventOkMessage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMarketplacemeteringv1UsageBatchEventOkMessageWithDefaults

`func NewMarketplacemeteringv1UsageBatchEventOkMessageWithDefaults() *Marketplacemeteringv1UsageBatchEventOkMessage`

NewMarketplacemeteringv1UsageBatchEventOkMessageWithDefaults instantiates a new Marketplacemeteringv1UsageBatchEventOkMessage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDimension

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) GetDimension() string`

GetDimension returns the Dimension field if non-nil, zero value otherwise.

### GetDimensionOk

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) GetDimensionOk() (*string, bool)`

GetDimensionOk returns a tuple with the Dimension field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDimension

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) SetDimension(v string)`

SetDimension sets Dimension field to given value.

### HasDimension

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) HasDimension() bool`

HasDimension returns a boolean if a field has been set.

### GetEffectiveStartTime

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) GetEffectiveStartTime() string`

GetEffectiveStartTime returns the EffectiveStartTime field if non-nil, zero value otherwise.

### GetEffectiveStartTimeOk

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) GetEffectiveStartTimeOk() (*string, bool)`

GetEffectiveStartTimeOk returns a tuple with the EffectiveStartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffectiveStartTime

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) SetEffectiveStartTime(v string)`

SetEffectiveStartTime sets EffectiveStartTime field to given value.

### HasEffectiveStartTime

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) HasEffectiveStartTime() bool`

HasEffectiveStartTime returns a boolean if a field has been set.

### GetError

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) GetError() Marketplacemeteringv1UsageEventConflictResponse`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) GetErrorOk() (*Marketplacemeteringv1UsageEventConflictResponse, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) SetError(v Marketplacemeteringv1UsageEventConflictResponse)`

SetError sets Error field to given value.

### HasError

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) HasError() bool`

HasError returns a boolean if a field has been set.

### GetMessageTime

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) GetMessageTime() string`

GetMessageTime returns the MessageTime field if non-nil, zero value otherwise.

### GetMessageTimeOk

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) GetMessageTimeOk() (*string, bool)`

GetMessageTimeOk returns a tuple with the MessageTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessageTime

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) SetMessageTime(v string)`

SetMessageTime sets MessageTime field to given value.

### HasMessageTime

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) HasMessageTime() bool`

HasMessageTime returns a boolean if a field has been set.

### GetPlanId

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) GetPlanId() string`

GetPlanId returns the PlanId field if non-nil, zero value otherwise.

### GetPlanIdOk

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) GetPlanIdOk() (*string, bool)`

GetPlanIdOk returns a tuple with the PlanId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlanId

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) SetPlanId(v string)`

SetPlanId sets PlanId field to given value.

### HasPlanId

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) HasPlanId() bool`

HasPlanId returns a boolean if a field has been set.

### GetQuantity

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) GetQuantity() float32`

GetQuantity returns the Quantity field if non-nil, zero value otherwise.

### GetQuantityOk

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) GetQuantityOk() (*float32, bool)`

GetQuantityOk returns a tuple with the Quantity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuantity

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) SetQuantity(v float32)`

SetQuantity sets Quantity field to given value.

### HasQuantity

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) HasQuantity() bool`

HasQuantity returns a boolean if a field has been set.

### GetResourceId

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) GetResourceId() string`

GetResourceId returns the ResourceId field if non-nil, zero value otherwise.

### GetResourceIdOk

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) GetResourceIdOk() (*string, bool)`

GetResourceIdOk returns a tuple with the ResourceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceId

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) SetResourceId(v string)`

SetResourceId sets ResourceId field to given value.

### HasResourceId

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) HasResourceId() bool`

HasResourceId returns a boolean if a field has been set.

### GetResourceUri

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) GetResourceUri() string`

GetResourceUri returns the ResourceUri field if non-nil, zero value otherwise.

### GetResourceUriOk

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) GetResourceUriOk() (*string, bool)`

GetResourceUriOk returns a tuple with the ResourceUri field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceUri

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) SetResourceUri(v string)`

SetResourceUri sets ResourceUri field to given value.

### HasResourceUri

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) HasResourceUri() bool`

HasResourceUri returns a boolean if a field has been set.

### GetStatus

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) GetStatus() Marketplacemeteringv1UsageEventStatusEnum`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) GetStatusOk() (*Marketplacemeteringv1UsageEventStatusEnum, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) SetStatus(v Marketplacemeteringv1UsageEventStatusEnum)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetUsageEventId

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) GetUsageEventId() string`

GetUsageEventId returns the UsageEventId field if non-nil, zero value otherwise.

### GetUsageEventIdOk

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) GetUsageEventIdOk() (*string, bool)`

GetUsageEventIdOk returns a tuple with the UsageEventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageEventId

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) SetUsageEventId(v string)`

SetUsageEventId sets UsageEventId field to given value.

### HasUsageEventId

`func (o *Marketplacemeteringv1UsageBatchEventOkMessage) HasUsageEventId() bool`

HasUsageEventId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


