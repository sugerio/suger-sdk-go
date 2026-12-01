# AwsMarketplaceCatalogPricingTermRateCardItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** |  | [optional] 
**DimensionKey** | Pointer to **string** |  | [optional] 
**DisplayName** | Pointer to **string** | These fields are used for aws discovery API result. | [optional] 
**Price** | Pointer to **string** |  | [optional] 
**Quantity** | Pointer to **string** |  | [optional] 
**RegionalPrices** | Pointer to [**[]AwsMarketplaceCatalogRegionalPrice**](AwsMarketplaceCatalogRegionalPrice.md) | RegionalPrices overrides Price for specific regions. AWS charges Price in every region unless a region appears here, in which case that region is charged the override. Omitted by AWS when the dimension is priced the same in all regions. | [optional] 
**Unit** | Pointer to **string** |  | [optional] 

## Methods

### NewAwsMarketplaceCatalogPricingTermRateCardItem

`func NewAwsMarketplaceCatalogPricingTermRateCardItem() *AwsMarketplaceCatalogPricingTermRateCardItem`

NewAwsMarketplaceCatalogPricingTermRateCardItem instantiates a new AwsMarketplaceCatalogPricingTermRateCardItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsMarketplaceCatalogPricingTermRateCardItemWithDefaults

`func NewAwsMarketplaceCatalogPricingTermRateCardItemWithDefaults() *AwsMarketplaceCatalogPricingTermRateCardItem`

NewAwsMarketplaceCatalogPricingTermRateCardItemWithDefaults instantiates a new AwsMarketplaceCatalogPricingTermRateCardItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetDimensionKey

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) GetDimensionKey() string`

GetDimensionKey returns the DimensionKey field if non-nil, zero value otherwise.

### GetDimensionKeyOk

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) GetDimensionKeyOk() (*string, bool)`

GetDimensionKeyOk returns a tuple with the DimensionKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDimensionKey

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) SetDimensionKey(v string)`

SetDimensionKey sets DimensionKey field to given value.

### HasDimensionKey

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) HasDimensionKey() bool`

HasDimensionKey returns a boolean if a field has been set.

### GetDisplayName

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetPrice

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) GetPrice() string`

GetPrice returns the Price field if non-nil, zero value otherwise.

### GetPriceOk

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) GetPriceOk() (*string, bool)`

GetPriceOk returns a tuple with the Price field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrice

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) SetPrice(v string)`

SetPrice sets Price field to given value.

### HasPrice

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) HasPrice() bool`

HasPrice returns a boolean if a field has been set.

### GetQuantity

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) GetQuantity() string`

GetQuantity returns the Quantity field if non-nil, zero value otherwise.

### GetQuantityOk

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) GetQuantityOk() (*string, bool)`

GetQuantityOk returns a tuple with the Quantity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuantity

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) SetQuantity(v string)`

SetQuantity sets Quantity field to given value.

### HasQuantity

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) HasQuantity() bool`

HasQuantity returns a boolean if a field has been set.

### GetRegionalPrices

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) GetRegionalPrices() []AwsMarketplaceCatalogRegionalPrice`

GetRegionalPrices returns the RegionalPrices field if non-nil, zero value otherwise.

### GetRegionalPricesOk

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) GetRegionalPricesOk() (*[]AwsMarketplaceCatalogRegionalPrice, bool)`

GetRegionalPricesOk returns a tuple with the RegionalPrices field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegionalPrices

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) SetRegionalPrices(v []AwsMarketplaceCatalogRegionalPrice)`

SetRegionalPrices sets RegionalPrices field to given value.

### HasRegionalPrices

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) HasRegionalPrices() bool`

HasRegionalPrices returns a boolean if a field has been set.

### GetUnit

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) GetUnit() string`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) GetUnitOk() (*string, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) SetUnit(v string)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *AwsMarketplaceCatalogPricingTermRateCardItem) HasUnit() bool`

HasUnit returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


