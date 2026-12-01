# CosellAgentRejection

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**At** | **time.Time** |  | 
**By** | Pointer to **string** |  | [optional] 
**Reason** | Pointer to **string** |  | [optional] 

## Methods

### NewCosellAgentRejection

`func NewCosellAgentRejection(at time.Time, ) *CosellAgentRejection`

NewCosellAgentRejection instantiates a new CosellAgentRejection object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCosellAgentRejectionWithDefaults

`func NewCosellAgentRejectionWithDefaults() *CosellAgentRejection`

NewCosellAgentRejectionWithDefaults instantiates a new CosellAgentRejection object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAt

`func (o *CosellAgentRejection) GetAt() time.Time`

GetAt returns the At field if non-nil, zero value otherwise.

### GetAtOk

`func (o *CosellAgentRejection) GetAtOk() (*time.Time, bool)`

GetAtOk returns a tuple with the At field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAt

`func (o *CosellAgentRejection) SetAt(v time.Time)`

SetAt sets At field to given value.


### GetBy

`func (o *CosellAgentRejection) GetBy() string`

GetBy returns the By field if non-nil, zero value otherwise.

### GetByOk

`func (o *CosellAgentRejection) GetByOk() (*string, bool)`

GetByOk returns a tuple with the By field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBy

`func (o *CosellAgentRejection) SetBy(v string)`

SetBy sets By field to given value.

### HasBy

`func (o *CosellAgentRejection) HasBy() bool`

HasBy returns a boolean if a field has been set.

### GetReason

`func (o *CosellAgentRejection) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *CosellAgentRejection) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *CosellAgentRejection) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *CosellAgentRejection) HasReason() bool`

HasReason returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


