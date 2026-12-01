# FundingCardOption

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**HasCachedResponse** | Pointer to **bool** | HasCachedResponse reports that this card has already been answered for this caller, so asking for it will not cost another AWS round trip. | [optional] 
**Label** | Pointer to **string** |  | [optional] 
**TriggerId** | Pointer to **string** |  | [optional] 

## Methods

### NewFundingCardOption

`func NewFundingCardOption() *FundingCardOption`

NewFundingCardOption instantiates a new FundingCardOption object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFundingCardOptionWithDefaults

`func NewFundingCardOptionWithDefaults() *FundingCardOption`

NewFundingCardOptionWithDefaults instantiates a new FundingCardOption object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHasCachedResponse

`func (o *FundingCardOption) GetHasCachedResponse() bool`

GetHasCachedResponse returns the HasCachedResponse field if non-nil, zero value otherwise.

### GetHasCachedResponseOk

`func (o *FundingCardOption) GetHasCachedResponseOk() (*bool, bool)`

GetHasCachedResponseOk returns a tuple with the HasCachedResponse field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasCachedResponse

`func (o *FundingCardOption) SetHasCachedResponse(v bool)`

SetHasCachedResponse sets HasCachedResponse field to given value.

### HasHasCachedResponse

`func (o *FundingCardOption) HasHasCachedResponse() bool`

HasHasCachedResponse returns a boolean if a field has been set.

### GetLabel

`func (o *FundingCardOption) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *FundingCardOption) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *FundingCardOption) SetLabel(v string)`

SetLabel sets Label field to given value.

### HasLabel

`func (o *FundingCardOption) HasLabel() bool`

HasLabel returns a boolean if a field has been set.

### GetTriggerId

`func (o *FundingCardOption) GetTriggerId() string`

GetTriggerId returns the TriggerId field if non-nil, zero value otherwise.

### GetTriggerIdOk

`func (o *FundingCardOption) GetTriggerIdOk() (*string, bool)`

GetTriggerIdOk returns a tuple with the TriggerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTriggerId

`func (o *FundingCardOption) SetTriggerId(v string)`

SetTriggerId sets TriggerId field to given value.

### HasTriggerId

`func (o *FundingCardOption) HasTriggerId() bool`

HasTriggerId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


