# StructsCosellAwsAccountMappingConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Conditions** | Pointer to **string** | Conditions is a SOQL condition on the Account, checked like the Auto-Share condition. | [optional] 
**Enabled** | Pointer to **bool** |  | [optional] 

## Methods

### NewStructsCosellAwsAccountMappingConfig

`func NewStructsCosellAwsAccountMappingConfig() *StructsCosellAwsAccountMappingConfig`

NewStructsCosellAwsAccountMappingConfig instantiates a new StructsCosellAwsAccountMappingConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStructsCosellAwsAccountMappingConfigWithDefaults

`func NewStructsCosellAwsAccountMappingConfigWithDefaults() *StructsCosellAwsAccountMappingConfig`

NewStructsCosellAwsAccountMappingConfigWithDefaults instantiates a new StructsCosellAwsAccountMappingConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConditions

`func (o *StructsCosellAwsAccountMappingConfig) GetConditions() string`

GetConditions returns the Conditions field if non-nil, zero value otherwise.

### GetConditionsOk

`func (o *StructsCosellAwsAccountMappingConfig) GetConditionsOk() (*string, bool)`

GetConditionsOk returns a tuple with the Conditions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConditions

`func (o *StructsCosellAwsAccountMappingConfig) SetConditions(v string)`

SetConditions sets Conditions field to given value.

### HasConditions

`func (o *StructsCosellAwsAccountMappingConfig) HasConditions() bool`

HasConditions returns a boolean if a field has been set.

### GetEnabled

`func (o *StructsCosellAwsAccountMappingConfig) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *StructsCosellAwsAccountMappingConfig) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *StructsCosellAwsAccountMappingConfig) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *StructsCosellAwsAccountMappingConfig) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


