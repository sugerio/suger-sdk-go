# OracleListingUsageDimension

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BillingFrequency** | Pointer to **string** | BillingFrequency is the dimension&#39;s billing frequency, e.g. MONTHLY. | [optional] 
**Description** | Pointer to **string** | Description is the dimension description. | [optional] 
**IncludedQuantity** | Pointer to **float32** | IncludedQuantity is the quantity included before overage rates apply. | [optional] 
**MetricType** | Pointer to **string** | MetricType is the raw metric type that measures usage for the dimension. | [optional] 
**Name** | Pointer to **string** | Name is the dimension name. | [optional] 
**Rates** | Pointer to [**[]OracleListingPricingRate**](OracleListingPricingRate.md) | Rates are the dimension&#39;s rates, one per billing currency. | [optional] 

## Methods

### NewOracleListingUsageDimension

`func NewOracleListingUsageDimension() *OracleListingUsageDimension`

NewOracleListingUsageDimension instantiates a new OracleListingUsageDimension object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOracleListingUsageDimensionWithDefaults

`func NewOracleListingUsageDimensionWithDefaults() *OracleListingUsageDimension`

NewOracleListingUsageDimensionWithDefaults instantiates a new OracleListingUsageDimension object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBillingFrequency

`func (o *OracleListingUsageDimension) GetBillingFrequency() string`

GetBillingFrequency returns the BillingFrequency field if non-nil, zero value otherwise.

### GetBillingFrequencyOk

`func (o *OracleListingUsageDimension) GetBillingFrequencyOk() (*string, bool)`

GetBillingFrequencyOk returns a tuple with the BillingFrequency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBillingFrequency

`func (o *OracleListingUsageDimension) SetBillingFrequency(v string)`

SetBillingFrequency sets BillingFrequency field to given value.

### HasBillingFrequency

`func (o *OracleListingUsageDimension) HasBillingFrequency() bool`

HasBillingFrequency returns a boolean if a field has been set.

### GetDescription

`func (o *OracleListingUsageDimension) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *OracleListingUsageDimension) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *OracleListingUsageDimension) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *OracleListingUsageDimension) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetIncludedQuantity

`func (o *OracleListingUsageDimension) GetIncludedQuantity() float32`

GetIncludedQuantity returns the IncludedQuantity field if non-nil, zero value otherwise.

### GetIncludedQuantityOk

`func (o *OracleListingUsageDimension) GetIncludedQuantityOk() (*float32, bool)`

GetIncludedQuantityOk returns a tuple with the IncludedQuantity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludedQuantity

`func (o *OracleListingUsageDimension) SetIncludedQuantity(v float32)`

SetIncludedQuantity sets IncludedQuantity field to given value.

### HasIncludedQuantity

`func (o *OracleListingUsageDimension) HasIncludedQuantity() bool`

HasIncludedQuantity returns a boolean if a field has been set.

### GetMetricType

`func (o *OracleListingUsageDimension) GetMetricType() string`

GetMetricType returns the MetricType field if non-nil, zero value otherwise.

### GetMetricTypeOk

`func (o *OracleListingUsageDimension) GetMetricTypeOk() (*string, bool)`

GetMetricTypeOk returns a tuple with the MetricType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricType

`func (o *OracleListingUsageDimension) SetMetricType(v string)`

SetMetricType sets MetricType field to given value.

### HasMetricType

`func (o *OracleListingUsageDimension) HasMetricType() bool`

HasMetricType returns a boolean if a field has been set.

### GetName

`func (o *OracleListingUsageDimension) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OracleListingUsageDimension) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OracleListingUsageDimension) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *OracleListingUsageDimension) HasName() bool`

HasName returns a boolean if a field has been set.

### GetRates

`func (o *OracleListingUsageDimension) GetRates() []OracleListingPricingRate`

GetRates returns the Rates field if non-nil, zero value otherwise.

### GetRatesOk

`func (o *OracleListingUsageDimension) GetRatesOk() (*[]OracleListingPricingRate, bool)`

GetRatesOk returns a tuple with the Rates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRates

`func (o *OracleListingUsageDimension) SetRates(v []OracleListingPricingRate)`

SetRates sets Rates field to given value.

### HasRates

`func (o *OracleListingUsageDimension) HasRates() bool`

HasRates returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


