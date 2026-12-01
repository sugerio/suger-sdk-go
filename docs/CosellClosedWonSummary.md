# CosellClosedWonSummary

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MainCurrencyRevenue** | Pointer to [**CosellRevenueMetric**](CosellRevenueMetric.md) |  | [optional] 
**OtherCurrencyRevenue** | Pointer to [**[]CosellRevenueMetric**](CosellRevenueMetric.md) |  | [optional] 
**ProviderCounts** | Pointer to [**[]CosellProviderCount**](CosellProviderCount.md) |  | [optional] 
**TotalCount** | Pointer to **int32** |  | [optional] 
**TrendDelta** | Pointer to **int32** |  | [optional] 

## Methods

### NewCosellClosedWonSummary

`func NewCosellClosedWonSummary() *CosellClosedWonSummary`

NewCosellClosedWonSummary instantiates a new CosellClosedWonSummary object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCosellClosedWonSummaryWithDefaults

`func NewCosellClosedWonSummaryWithDefaults() *CosellClosedWonSummary`

NewCosellClosedWonSummaryWithDefaults instantiates a new CosellClosedWonSummary object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMainCurrencyRevenue

`func (o *CosellClosedWonSummary) GetMainCurrencyRevenue() CosellRevenueMetric`

GetMainCurrencyRevenue returns the MainCurrencyRevenue field if non-nil, zero value otherwise.

### GetMainCurrencyRevenueOk

`func (o *CosellClosedWonSummary) GetMainCurrencyRevenueOk() (*CosellRevenueMetric, bool)`

GetMainCurrencyRevenueOk returns a tuple with the MainCurrencyRevenue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMainCurrencyRevenue

`func (o *CosellClosedWonSummary) SetMainCurrencyRevenue(v CosellRevenueMetric)`

SetMainCurrencyRevenue sets MainCurrencyRevenue field to given value.

### HasMainCurrencyRevenue

`func (o *CosellClosedWonSummary) HasMainCurrencyRevenue() bool`

HasMainCurrencyRevenue returns a boolean if a field has been set.

### GetOtherCurrencyRevenue

`func (o *CosellClosedWonSummary) GetOtherCurrencyRevenue() []CosellRevenueMetric`

GetOtherCurrencyRevenue returns the OtherCurrencyRevenue field if non-nil, zero value otherwise.

### GetOtherCurrencyRevenueOk

`func (o *CosellClosedWonSummary) GetOtherCurrencyRevenueOk() (*[]CosellRevenueMetric, bool)`

GetOtherCurrencyRevenueOk returns a tuple with the OtherCurrencyRevenue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOtherCurrencyRevenue

`func (o *CosellClosedWonSummary) SetOtherCurrencyRevenue(v []CosellRevenueMetric)`

SetOtherCurrencyRevenue sets OtherCurrencyRevenue field to given value.

### HasOtherCurrencyRevenue

`func (o *CosellClosedWonSummary) HasOtherCurrencyRevenue() bool`

HasOtherCurrencyRevenue returns a boolean if a field has been set.

### GetProviderCounts

`func (o *CosellClosedWonSummary) GetProviderCounts() []CosellProviderCount`

GetProviderCounts returns the ProviderCounts field if non-nil, zero value otherwise.

### GetProviderCountsOk

`func (o *CosellClosedWonSummary) GetProviderCountsOk() (*[]CosellProviderCount, bool)`

GetProviderCountsOk returns a tuple with the ProviderCounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderCounts

`func (o *CosellClosedWonSummary) SetProviderCounts(v []CosellProviderCount)`

SetProviderCounts sets ProviderCounts field to given value.

### HasProviderCounts

`func (o *CosellClosedWonSummary) HasProviderCounts() bool`

HasProviderCounts returns a boolean if a field has been set.

### GetTotalCount

`func (o *CosellClosedWonSummary) GetTotalCount() int32`

GetTotalCount returns the TotalCount field if non-nil, zero value otherwise.

### GetTotalCountOk

`func (o *CosellClosedWonSummary) GetTotalCountOk() (*int32, bool)`

GetTotalCountOk returns a tuple with the TotalCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalCount

`func (o *CosellClosedWonSummary) SetTotalCount(v int32)`

SetTotalCount sets TotalCount field to given value.

### HasTotalCount

`func (o *CosellClosedWonSummary) HasTotalCount() bool`

HasTotalCount returns a boolean if a field has been set.

### GetTrendDelta

`func (o *CosellClosedWonSummary) GetTrendDelta() int32`

GetTrendDelta returns the TrendDelta field if non-nil, zero value otherwise.

### GetTrendDeltaOk

`func (o *CosellClosedWonSummary) GetTrendDeltaOk() (*int32, bool)`

GetTrendDeltaOk returns a tuple with the TrendDelta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrendDelta

`func (o *CosellClosedWonSummary) SetTrendDelta(v int32)`

SetTrendDelta sets TrendDelta field to given value.

### HasTrendDelta

`func (o *CosellClosedWonSummary) HasTrendDelta() bool`

HasTrendDelta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


