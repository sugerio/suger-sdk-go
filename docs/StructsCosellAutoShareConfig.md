# StructsCosellAutoShareConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AutoConnectManagedAccount** | Pointer to **bool** | AutoConnectManagedAccount is an Azure-only sub-option of Auto Share. When true, the Azure Auto Share workflow resolves the CRM-mapped customer against Microsoft&#39;s Managed Accounts catalog before submission and, on a clear single name-equivalent match, overwrites the referral&#39;s CustomerProfile with the canonical Microsoft account (name, account number, MACC eligibility). Only applies to IP Co-sell referrals; Private and Services Co-sell are skipped regardless of this flag. AWS/GCP cosell flows ignore this field. Defaults false; toggling off takes effect on the next Auto Share run. Surfaces UI risk copy because the Microsoft Customer field is immutable after submission. | [optional] 
**AutoShareHubspotLists** | Pointer to [**[]StructsCosellAutoShareHubspotListConfig**](StructsCosellAutoShareHubspotListConfig.md) |  | [optional] 
**Conditions** | Pointer to **string** |  | [optional] 
**Enabled** | Pointer to **bool** |  | [optional] 
**Frequency** | Pointer to **string** |  | [optional] 

## Methods

### NewStructsCosellAutoShareConfig

`func NewStructsCosellAutoShareConfig() *StructsCosellAutoShareConfig`

NewStructsCosellAutoShareConfig instantiates a new StructsCosellAutoShareConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStructsCosellAutoShareConfigWithDefaults

`func NewStructsCosellAutoShareConfigWithDefaults() *StructsCosellAutoShareConfig`

NewStructsCosellAutoShareConfigWithDefaults instantiates a new StructsCosellAutoShareConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAutoConnectManagedAccount

`func (o *StructsCosellAutoShareConfig) GetAutoConnectManagedAccount() bool`

GetAutoConnectManagedAccount returns the AutoConnectManagedAccount field if non-nil, zero value otherwise.

### GetAutoConnectManagedAccountOk

`func (o *StructsCosellAutoShareConfig) GetAutoConnectManagedAccountOk() (*bool, bool)`

GetAutoConnectManagedAccountOk returns a tuple with the AutoConnectManagedAccount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoConnectManagedAccount

`func (o *StructsCosellAutoShareConfig) SetAutoConnectManagedAccount(v bool)`

SetAutoConnectManagedAccount sets AutoConnectManagedAccount field to given value.

### HasAutoConnectManagedAccount

`func (o *StructsCosellAutoShareConfig) HasAutoConnectManagedAccount() bool`

HasAutoConnectManagedAccount returns a boolean if a field has been set.

### GetAutoShareHubspotLists

`func (o *StructsCosellAutoShareConfig) GetAutoShareHubspotLists() []StructsCosellAutoShareHubspotListConfig`

GetAutoShareHubspotLists returns the AutoShareHubspotLists field if non-nil, zero value otherwise.

### GetAutoShareHubspotListsOk

`func (o *StructsCosellAutoShareConfig) GetAutoShareHubspotListsOk() (*[]StructsCosellAutoShareHubspotListConfig, bool)`

GetAutoShareHubspotListsOk returns a tuple with the AutoShareHubspotLists field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoShareHubspotLists

`func (o *StructsCosellAutoShareConfig) SetAutoShareHubspotLists(v []StructsCosellAutoShareHubspotListConfig)`

SetAutoShareHubspotLists sets AutoShareHubspotLists field to given value.

### HasAutoShareHubspotLists

`func (o *StructsCosellAutoShareConfig) HasAutoShareHubspotLists() bool`

HasAutoShareHubspotLists returns a boolean if a field has been set.

### GetConditions

`func (o *StructsCosellAutoShareConfig) GetConditions() string`

GetConditions returns the Conditions field if non-nil, zero value otherwise.

### GetConditionsOk

`func (o *StructsCosellAutoShareConfig) GetConditionsOk() (*string, bool)`

GetConditionsOk returns a tuple with the Conditions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConditions

`func (o *StructsCosellAutoShareConfig) SetConditions(v string)`

SetConditions sets Conditions field to given value.

### HasConditions

`func (o *StructsCosellAutoShareConfig) HasConditions() bool`

HasConditions returns a boolean if a field has been set.

### GetEnabled

`func (o *StructsCosellAutoShareConfig) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *StructsCosellAutoShareConfig) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *StructsCosellAutoShareConfig) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *StructsCosellAutoShareConfig) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetFrequency

`func (o *StructsCosellAutoShareConfig) GetFrequency() string`

GetFrequency returns the Frequency field if non-nil, zero value otherwise.

### GetFrequencyOk

`func (o *StructsCosellAutoShareConfig) GetFrequencyOk() (*string, bool)`

GetFrequencyOk returns a tuple with the Frequency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrequency

`func (o *StructsCosellAutoShareConfig) SetFrequency(v string)`

SetFrequency sets Frequency field to given value.

### HasFrequency

`func (o *StructsCosellAutoShareConfig) HasFrequency() bool`

HasFrequency returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


