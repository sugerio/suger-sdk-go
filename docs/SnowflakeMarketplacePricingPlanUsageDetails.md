# SnowflakeMarketplacePricingPlanUsageDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FreeUnitKind** | Pointer to **string** |  | [optional] 
**FreeUnits** | Pointer to **float32** |  | [optional] 
**MaxFee** | Pointer to **float32** |  | [optional] 
**ProviderUsageCharges** | Pointer to [**[]SnowflakeProviderUsageCharge**](SnowflakeProviderUsageCharge.md) | ProviderUsageCharges is the catalog of billable event types for a Connected App listing, reported via SYSTEM$CREATE_MARKETPLACE_CHARGE. Authored by the provider on the listing pricing plan; Suger reads it (it is never written back). | [optional] 
**UsageUnitKind** | Pointer to **string** |  | [optional] 
**UsageUnitPrice** | Pointer to **float32** |  | [optional] 

## Methods

### NewSnowflakeMarketplacePricingPlanUsageDetails

`func NewSnowflakeMarketplacePricingPlanUsageDetails() *SnowflakeMarketplacePricingPlanUsageDetails`

NewSnowflakeMarketplacePricingPlanUsageDetails instantiates a new SnowflakeMarketplacePricingPlanUsageDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSnowflakeMarketplacePricingPlanUsageDetailsWithDefaults

`func NewSnowflakeMarketplacePricingPlanUsageDetailsWithDefaults() *SnowflakeMarketplacePricingPlanUsageDetails`

NewSnowflakeMarketplacePricingPlanUsageDetailsWithDefaults instantiates a new SnowflakeMarketplacePricingPlanUsageDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFreeUnitKind

`func (o *SnowflakeMarketplacePricingPlanUsageDetails) GetFreeUnitKind() string`

GetFreeUnitKind returns the FreeUnitKind field if non-nil, zero value otherwise.

### GetFreeUnitKindOk

`func (o *SnowflakeMarketplacePricingPlanUsageDetails) GetFreeUnitKindOk() (*string, bool)`

GetFreeUnitKindOk returns a tuple with the FreeUnitKind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFreeUnitKind

`func (o *SnowflakeMarketplacePricingPlanUsageDetails) SetFreeUnitKind(v string)`

SetFreeUnitKind sets FreeUnitKind field to given value.

### HasFreeUnitKind

`func (o *SnowflakeMarketplacePricingPlanUsageDetails) HasFreeUnitKind() bool`

HasFreeUnitKind returns a boolean if a field has been set.

### GetFreeUnits

`func (o *SnowflakeMarketplacePricingPlanUsageDetails) GetFreeUnits() float32`

GetFreeUnits returns the FreeUnits field if non-nil, zero value otherwise.

### GetFreeUnitsOk

`func (o *SnowflakeMarketplacePricingPlanUsageDetails) GetFreeUnitsOk() (*float32, bool)`

GetFreeUnitsOk returns a tuple with the FreeUnits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFreeUnits

`func (o *SnowflakeMarketplacePricingPlanUsageDetails) SetFreeUnits(v float32)`

SetFreeUnits sets FreeUnits field to given value.

### HasFreeUnits

`func (o *SnowflakeMarketplacePricingPlanUsageDetails) HasFreeUnits() bool`

HasFreeUnits returns a boolean if a field has been set.

### GetMaxFee

`func (o *SnowflakeMarketplacePricingPlanUsageDetails) GetMaxFee() float32`

GetMaxFee returns the MaxFee field if non-nil, zero value otherwise.

### GetMaxFeeOk

`func (o *SnowflakeMarketplacePricingPlanUsageDetails) GetMaxFeeOk() (*float32, bool)`

GetMaxFeeOk returns a tuple with the MaxFee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxFee

`func (o *SnowflakeMarketplacePricingPlanUsageDetails) SetMaxFee(v float32)`

SetMaxFee sets MaxFee field to given value.

### HasMaxFee

`func (o *SnowflakeMarketplacePricingPlanUsageDetails) HasMaxFee() bool`

HasMaxFee returns a boolean if a field has been set.

### GetProviderUsageCharges

`func (o *SnowflakeMarketplacePricingPlanUsageDetails) GetProviderUsageCharges() []SnowflakeProviderUsageCharge`

GetProviderUsageCharges returns the ProviderUsageCharges field if non-nil, zero value otherwise.

### GetProviderUsageChargesOk

`func (o *SnowflakeMarketplacePricingPlanUsageDetails) GetProviderUsageChargesOk() (*[]SnowflakeProviderUsageCharge, bool)`

GetProviderUsageChargesOk returns a tuple with the ProviderUsageCharges field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderUsageCharges

`func (o *SnowflakeMarketplacePricingPlanUsageDetails) SetProviderUsageCharges(v []SnowflakeProviderUsageCharge)`

SetProviderUsageCharges sets ProviderUsageCharges field to given value.

### HasProviderUsageCharges

`func (o *SnowflakeMarketplacePricingPlanUsageDetails) HasProviderUsageCharges() bool`

HasProviderUsageCharges returns a boolean if a field has been set.

### GetUsageUnitKind

`func (o *SnowflakeMarketplacePricingPlanUsageDetails) GetUsageUnitKind() string`

GetUsageUnitKind returns the UsageUnitKind field if non-nil, zero value otherwise.

### GetUsageUnitKindOk

`func (o *SnowflakeMarketplacePricingPlanUsageDetails) GetUsageUnitKindOk() (*string, bool)`

GetUsageUnitKindOk returns a tuple with the UsageUnitKind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageUnitKind

`func (o *SnowflakeMarketplacePricingPlanUsageDetails) SetUsageUnitKind(v string)`

SetUsageUnitKind sets UsageUnitKind field to given value.

### HasUsageUnitKind

`func (o *SnowflakeMarketplacePricingPlanUsageDetails) HasUsageUnitKind() bool`

HasUsageUnitKind returns a boolean if a field has been set.

### GetUsageUnitPrice

`func (o *SnowflakeMarketplacePricingPlanUsageDetails) GetUsageUnitPrice() float32`

GetUsageUnitPrice returns the UsageUnitPrice field if non-nil, zero value otherwise.

### GetUsageUnitPriceOk

`func (o *SnowflakeMarketplacePricingPlanUsageDetails) GetUsageUnitPriceOk() (*float32, bool)`

GetUsageUnitPriceOk returns a tuple with the UsageUnitPrice field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageUnitPrice

`func (o *SnowflakeMarketplacePricingPlanUsageDetails) SetUsageUnitPrice(v float32)`

SetUsageUnitPrice sets UsageUnitPrice field to given value.

### HasUsageUnitPrice

`func (o *SnowflakeMarketplacePricingPlanUsageDetails) HasUsageUnitPrice() bool`

HasUsageUnitPrice returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


