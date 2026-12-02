# CosellFailureReason

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgentId** | Pointer to **string** | AgentID is unused and always empty. It referenced the legacy AI agent registry, which was deleted in PR 7849; nothing writes or reads this field. Retained only to avoid a breaking shape change to the published SDK. | [optional] 
**Count** | Pointer to **int32** |  | [optional] 
**ErrorMessage** | Pointer to **string** |  | [optional] 
**Referrals** | Pointer to [**[]CosellFailureRef**](CosellFailureRef.md) |  | [optional] 

## Methods

### NewCosellFailureReason

`func NewCosellFailureReason() *CosellFailureReason`

NewCosellFailureReason instantiates a new CosellFailureReason object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCosellFailureReasonWithDefaults

`func NewCosellFailureReasonWithDefaults() *CosellFailureReason`

NewCosellFailureReasonWithDefaults instantiates a new CosellFailureReason object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentId

`func (o *CosellFailureReason) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *CosellFailureReason) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *CosellFailureReason) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *CosellFailureReason) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.

### GetCount

`func (o *CosellFailureReason) GetCount() int32`

GetCount returns the Count field if non-nil, zero value otherwise.

### GetCountOk

`func (o *CosellFailureReason) GetCountOk() (*int32, bool)`

GetCountOk returns a tuple with the Count field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCount

`func (o *CosellFailureReason) SetCount(v int32)`

SetCount sets Count field to given value.

### HasCount

`func (o *CosellFailureReason) HasCount() bool`

HasCount returns a boolean if a field has been set.

### GetErrorMessage

`func (o *CosellFailureReason) GetErrorMessage() string`

GetErrorMessage returns the ErrorMessage field if non-nil, zero value otherwise.

### GetErrorMessageOk

`func (o *CosellFailureReason) GetErrorMessageOk() (*string, bool)`

GetErrorMessageOk returns a tuple with the ErrorMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorMessage

`func (o *CosellFailureReason) SetErrorMessage(v string)`

SetErrorMessage sets ErrorMessage field to given value.

### HasErrorMessage

`func (o *CosellFailureReason) HasErrorMessage() bool`

HasErrorMessage returns a boolean if a field has been set.

### GetReferrals

`func (o *CosellFailureReason) GetReferrals() []CosellFailureRef`

GetReferrals returns the Referrals field if non-nil, zero value otherwise.

### GetReferralsOk

`func (o *CosellFailureReason) GetReferralsOk() (*[]CosellFailureRef, bool)`

GetReferralsOk returns a tuple with the Referrals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferrals

`func (o *CosellFailureReason) SetReferrals(v []CosellFailureRef)`

SetReferrals sets Referrals field to given value.

### HasReferrals

`func (o *CosellFailureReason) HasReferrals() bool`

HasReferrals returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


