# SnowflakeProviderUsageCharge

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | Description is an optional consumer-facing description. | [optional] 
**Name** | Pointer to **string** | Name is the event identifier passed to SYSTEM$CREATE_MARKETPLACE_CHARGE. | [optional] 
**PricePerUnit** | Pointer to **float32** | PricePerUnit is the price charged per reported unit, in the listing currency. | [optional] 
**Unit** | Pointer to **string** | Unit is an optional free-form label shown to consumers (e.g. calls, GB). | [optional] 

## Methods

### NewSnowflakeProviderUsageCharge

`func NewSnowflakeProviderUsageCharge() *SnowflakeProviderUsageCharge`

NewSnowflakeProviderUsageCharge instantiates a new SnowflakeProviderUsageCharge object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSnowflakeProviderUsageChargeWithDefaults

`func NewSnowflakeProviderUsageChargeWithDefaults() *SnowflakeProviderUsageCharge`

NewSnowflakeProviderUsageChargeWithDefaults instantiates a new SnowflakeProviderUsageCharge object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *SnowflakeProviderUsageCharge) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *SnowflakeProviderUsageCharge) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *SnowflakeProviderUsageCharge) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *SnowflakeProviderUsageCharge) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetName

`func (o *SnowflakeProviderUsageCharge) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SnowflakeProviderUsageCharge) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SnowflakeProviderUsageCharge) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SnowflakeProviderUsageCharge) HasName() bool`

HasName returns a boolean if a field has been set.

### GetPricePerUnit

`func (o *SnowflakeProviderUsageCharge) GetPricePerUnit() float32`

GetPricePerUnit returns the PricePerUnit field if non-nil, zero value otherwise.

### GetPricePerUnitOk

`func (o *SnowflakeProviderUsageCharge) GetPricePerUnitOk() (*float32, bool)`

GetPricePerUnitOk returns a tuple with the PricePerUnit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPricePerUnit

`func (o *SnowflakeProviderUsageCharge) SetPricePerUnit(v float32)`

SetPricePerUnit sets PricePerUnit field to given value.

### HasPricePerUnit

`func (o *SnowflakeProviderUsageCharge) HasPricePerUnit() bool`

HasPricePerUnit returns a boolean if a field has been set.

### GetUnit

`func (o *SnowflakeProviderUsageCharge) GetUnit() string`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *SnowflakeProviderUsageCharge) GetUnitOk() (*string, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *SnowflakeProviderUsageCharge) SetUnit(v string)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *SnowflakeProviderUsageCharge) HasUnit() bool`

HasUnit returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


