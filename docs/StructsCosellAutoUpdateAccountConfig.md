# StructsCosellAutoUpdateAccountConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Condition** | Pointer to [**StructsCosellAutoUpdateAccountCondition**](StructsCosellAutoUpdateAccountCondition.md) |  | [optional] 
**Enabled** | Pointer to **bool** |  | [optional] 
**Fillers** | Pointer to **[]map[string]interface{}** |  | [optional] 

## Methods

### NewStructsCosellAutoUpdateAccountConfig

`func NewStructsCosellAutoUpdateAccountConfig() *StructsCosellAutoUpdateAccountConfig`

NewStructsCosellAutoUpdateAccountConfig instantiates a new StructsCosellAutoUpdateAccountConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStructsCosellAutoUpdateAccountConfigWithDefaults

`func NewStructsCosellAutoUpdateAccountConfigWithDefaults() *StructsCosellAutoUpdateAccountConfig`

NewStructsCosellAutoUpdateAccountConfigWithDefaults instantiates a new StructsCosellAutoUpdateAccountConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCondition

`func (o *StructsCosellAutoUpdateAccountConfig) GetCondition() StructsCosellAutoUpdateAccountCondition`

GetCondition returns the Condition field if non-nil, zero value otherwise.

### GetConditionOk

`func (o *StructsCosellAutoUpdateAccountConfig) GetConditionOk() (*StructsCosellAutoUpdateAccountCondition, bool)`

GetConditionOk returns a tuple with the Condition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCondition

`func (o *StructsCosellAutoUpdateAccountConfig) SetCondition(v StructsCosellAutoUpdateAccountCondition)`

SetCondition sets Condition field to given value.

### HasCondition

`func (o *StructsCosellAutoUpdateAccountConfig) HasCondition() bool`

HasCondition returns a boolean if a field has been set.

### GetEnabled

`func (o *StructsCosellAutoUpdateAccountConfig) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *StructsCosellAutoUpdateAccountConfig) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *StructsCosellAutoUpdateAccountConfig) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *StructsCosellAutoUpdateAccountConfig) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetFillers

`func (o *StructsCosellAutoUpdateAccountConfig) GetFillers() []map[string]interface{}`

GetFillers returns the Fillers field if non-nil, zero value otherwise.

### GetFillersOk

`func (o *StructsCosellAutoUpdateAccountConfig) GetFillersOk() (*[]map[string]interface{}, bool)`

GetFillersOk returns a tuple with the Fillers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFillers

`func (o *StructsCosellAutoUpdateAccountConfig) SetFillers(v []map[string]interface{})`

SetFillers sets Fillers field to given value.

### HasFillers

`func (o *StructsCosellAutoUpdateAccountConfig) HasFillers() bool`

HasFillers returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


