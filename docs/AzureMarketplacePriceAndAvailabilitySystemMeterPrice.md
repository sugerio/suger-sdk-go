# AzureMarketplacePriceAndAvailabilitySystemMeterPrice

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Price** | Pointer to **float32** | Monthly USD price per billing unit. Only one of Price or Prices should be set. | [optional] 
**PriceInputOption** | Pointer to **string** |  | [optional] 
**Prices** | Pointer to [**[]AzureMarketplacePrice**](AzureMarketplacePrice.md) | Only set for perMarket pricing. minItems: 1 when present. | [optional] 

## Methods

### NewAzureMarketplacePriceAndAvailabilitySystemMeterPrice

`func NewAzureMarketplacePriceAndAvailabilitySystemMeterPrice() *AzureMarketplacePriceAndAvailabilitySystemMeterPrice`

NewAzureMarketplacePriceAndAvailabilitySystemMeterPrice instantiates a new AzureMarketplacePriceAndAvailabilitySystemMeterPrice object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAzureMarketplacePriceAndAvailabilitySystemMeterPriceWithDefaults

`func NewAzureMarketplacePriceAndAvailabilitySystemMeterPriceWithDefaults() *AzureMarketplacePriceAndAvailabilitySystemMeterPrice`

NewAzureMarketplacePriceAndAvailabilitySystemMeterPriceWithDefaults instantiates a new AzureMarketplacePriceAndAvailabilitySystemMeterPrice object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPrice

`func (o *AzureMarketplacePriceAndAvailabilitySystemMeterPrice) GetPrice() float32`

GetPrice returns the Price field if non-nil, zero value otherwise.

### GetPriceOk

`func (o *AzureMarketplacePriceAndAvailabilitySystemMeterPrice) GetPriceOk() (*float32, bool)`

GetPriceOk returns a tuple with the Price field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrice

`func (o *AzureMarketplacePriceAndAvailabilitySystemMeterPrice) SetPrice(v float32)`

SetPrice sets Price field to given value.

### HasPrice

`func (o *AzureMarketplacePriceAndAvailabilitySystemMeterPrice) HasPrice() bool`

HasPrice returns a boolean if a field has been set.

### GetPriceInputOption

`func (o *AzureMarketplacePriceAndAvailabilitySystemMeterPrice) GetPriceInputOption() string`

GetPriceInputOption returns the PriceInputOption field if non-nil, zero value otherwise.

### GetPriceInputOptionOk

`func (o *AzureMarketplacePriceAndAvailabilitySystemMeterPrice) GetPriceInputOptionOk() (*string, bool)`

GetPriceInputOptionOk returns a tuple with the PriceInputOption field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriceInputOption

`func (o *AzureMarketplacePriceAndAvailabilitySystemMeterPrice) SetPriceInputOption(v string)`

SetPriceInputOption sets PriceInputOption field to given value.

### HasPriceInputOption

`func (o *AzureMarketplacePriceAndAvailabilitySystemMeterPrice) HasPriceInputOption() bool`

HasPriceInputOption returns a boolean if a field has been set.

### GetPrices

`func (o *AzureMarketplacePriceAndAvailabilitySystemMeterPrice) GetPrices() []AzureMarketplacePrice`

GetPrices returns the Prices field if non-nil, zero value otherwise.

### GetPricesOk

`func (o *AzureMarketplacePriceAndAvailabilitySystemMeterPrice) GetPricesOk() (*[]AzureMarketplacePrice, bool)`

GetPricesOk returns a tuple with the Prices field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrices

`func (o *AzureMarketplacePriceAndAvailabilitySystemMeterPrice) SetPrices(v []AzureMarketplacePrice)`

SetPrices sets Prices field to given value.

### HasPrices

`func (o *AzureMarketplacePriceAndAvailabilitySystemMeterPrice) HasPrices() bool`

HasPrices returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


