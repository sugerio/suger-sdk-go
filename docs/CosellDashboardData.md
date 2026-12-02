# CosellDashboardData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Actions** | Pointer to [**CosellActionsData**](CosellActionsData.md) |  | [optional] 
**ClosedWon** | Pointer to [**CosellClosedWonSummary**](CosellClosedWonSummary.md) |  | [optional] 
**CntMonthly** | Pointer to [**[]CosellMonthlyTrend**](CosellMonthlyTrend.md) |  | [optional] 
**Overview** | Pointer to [**CosellOverview**](CosellOverview.md) |  | [optional] 
**ProviderMetrics** | Pointer to [**[]CosellProviderMetric**](CosellProviderMetric.md) |  | [optional] 
**TcvMonthly** | Pointer to [**[]CosellMonthlyTCV**](CosellMonthlyTCV.md) |  | [optional] 
**TopContacts** | Pointer to [**[]CosellTopContact**](CosellTopContact.md) |  | [optional] 
**Trends** | Pointer to [**[]CosellTrendBucket**](CosellTrendBucket.md) |  | [optional] 

## Methods

### NewCosellDashboardData

`func NewCosellDashboardData() *CosellDashboardData`

NewCosellDashboardData instantiates a new CosellDashboardData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCosellDashboardDataWithDefaults

`func NewCosellDashboardDataWithDefaults() *CosellDashboardData`

NewCosellDashboardDataWithDefaults instantiates a new CosellDashboardData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetActions

`func (o *CosellDashboardData) GetActions() CosellActionsData`

GetActions returns the Actions field if non-nil, zero value otherwise.

### GetActionsOk

`func (o *CosellDashboardData) GetActionsOk() (*CosellActionsData, bool)`

GetActionsOk returns a tuple with the Actions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActions

`func (o *CosellDashboardData) SetActions(v CosellActionsData)`

SetActions sets Actions field to given value.

### HasActions

`func (o *CosellDashboardData) HasActions() bool`

HasActions returns a boolean if a field has been set.

### GetClosedWon

`func (o *CosellDashboardData) GetClosedWon() CosellClosedWonSummary`

GetClosedWon returns the ClosedWon field if non-nil, zero value otherwise.

### GetClosedWonOk

`func (o *CosellDashboardData) GetClosedWonOk() (*CosellClosedWonSummary, bool)`

GetClosedWonOk returns a tuple with the ClosedWon field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClosedWon

`func (o *CosellDashboardData) SetClosedWon(v CosellClosedWonSummary)`

SetClosedWon sets ClosedWon field to given value.

### HasClosedWon

`func (o *CosellDashboardData) HasClosedWon() bool`

HasClosedWon returns a boolean if a field has been set.

### GetCntMonthly

`func (o *CosellDashboardData) GetCntMonthly() []CosellMonthlyTrend`

GetCntMonthly returns the CntMonthly field if non-nil, zero value otherwise.

### GetCntMonthlyOk

`func (o *CosellDashboardData) GetCntMonthlyOk() (*[]CosellMonthlyTrend, bool)`

GetCntMonthlyOk returns a tuple with the CntMonthly field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCntMonthly

`func (o *CosellDashboardData) SetCntMonthly(v []CosellMonthlyTrend)`

SetCntMonthly sets CntMonthly field to given value.

### HasCntMonthly

`func (o *CosellDashboardData) HasCntMonthly() bool`

HasCntMonthly returns a boolean if a field has been set.

### GetOverview

`func (o *CosellDashboardData) GetOverview() CosellOverview`

GetOverview returns the Overview field if non-nil, zero value otherwise.

### GetOverviewOk

`func (o *CosellDashboardData) GetOverviewOk() (*CosellOverview, bool)`

GetOverviewOk returns a tuple with the Overview field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverview

`func (o *CosellDashboardData) SetOverview(v CosellOverview)`

SetOverview sets Overview field to given value.

### HasOverview

`func (o *CosellDashboardData) HasOverview() bool`

HasOverview returns a boolean if a field has been set.

### GetProviderMetrics

`func (o *CosellDashboardData) GetProviderMetrics() []CosellProviderMetric`

GetProviderMetrics returns the ProviderMetrics field if non-nil, zero value otherwise.

### GetProviderMetricsOk

`func (o *CosellDashboardData) GetProviderMetricsOk() (*[]CosellProviderMetric, bool)`

GetProviderMetricsOk returns a tuple with the ProviderMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderMetrics

`func (o *CosellDashboardData) SetProviderMetrics(v []CosellProviderMetric)`

SetProviderMetrics sets ProviderMetrics field to given value.

### HasProviderMetrics

`func (o *CosellDashboardData) HasProviderMetrics() bool`

HasProviderMetrics returns a boolean if a field has been set.

### GetTcvMonthly

`func (o *CosellDashboardData) GetTcvMonthly() []CosellMonthlyTCV`

GetTcvMonthly returns the TcvMonthly field if non-nil, zero value otherwise.

### GetTcvMonthlyOk

`func (o *CosellDashboardData) GetTcvMonthlyOk() (*[]CosellMonthlyTCV, bool)`

GetTcvMonthlyOk returns a tuple with the TcvMonthly field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcvMonthly

`func (o *CosellDashboardData) SetTcvMonthly(v []CosellMonthlyTCV)`

SetTcvMonthly sets TcvMonthly field to given value.

### HasTcvMonthly

`func (o *CosellDashboardData) HasTcvMonthly() bool`

HasTcvMonthly returns a boolean if a field has been set.

### GetTopContacts

`func (o *CosellDashboardData) GetTopContacts() []CosellTopContact`

GetTopContacts returns the TopContacts field if non-nil, zero value otherwise.

### GetTopContactsOk

`func (o *CosellDashboardData) GetTopContactsOk() (*[]CosellTopContact, bool)`

GetTopContactsOk returns a tuple with the TopContacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTopContacts

`func (o *CosellDashboardData) SetTopContacts(v []CosellTopContact)`

SetTopContacts sets TopContacts field to given value.

### HasTopContacts

`func (o *CosellDashboardData) HasTopContacts() bool`

HasTopContacts returns a boolean if a field has been set.

### GetTrends

`func (o *CosellDashboardData) GetTrends() []CosellTrendBucket`

GetTrends returns the Trends field if non-nil, zero value otherwise.

### GetTrendsOk

`func (o *CosellDashboardData) GetTrendsOk() (*[]CosellTrendBucket, bool)`

GetTrendsOk returns a tuple with the Trends field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrends

`func (o *CosellDashboardData) SetTrends(v []CosellTrendBucket)`

SetTrends sets Trends field to given value.

### HasTrends

`func (o *CosellDashboardData) HasTrends() bool`

HasTrends returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


