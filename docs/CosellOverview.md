# CosellOverview

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ActiveCount** | Pointer to **int32** |  | [optional] 
**AvgPerDay** | Pointer to **string** |  | [optional] 
**ClosedLostCount** | Pointer to **int32** |  | [optional] 
**ClosedWonCount** | Pointer to **int32** |  | [optional] 
**InboundWinRate** | Pointer to **string** |  | [optional] 
**OutboundWinRate** | Pointer to **string** |  | [optional] 
**Tcv** | Pointer to [**[]CosellTCVByCurrency**](CosellTCVByCurrency.md) |  | [optional] 
**TotalCount** | Pointer to **int32** |  | [optional] 
**WinRate** | Pointer to **string** |  | [optional] 
**WinRateTrend** | Pointer to **string** |  | [optional] 
**YoyGrowthRate** | Pointer to **string** |  | [optional] 

## Methods

### NewCosellOverview

`func NewCosellOverview() *CosellOverview`

NewCosellOverview instantiates a new CosellOverview object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCosellOverviewWithDefaults

`func NewCosellOverviewWithDefaults() *CosellOverview`

NewCosellOverviewWithDefaults instantiates a new CosellOverview object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetActiveCount

`func (o *CosellOverview) GetActiveCount() int32`

GetActiveCount returns the ActiveCount field if non-nil, zero value otherwise.

### GetActiveCountOk

`func (o *CosellOverview) GetActiveCountOk() (*int32, bool)`

GetActiveCountOk returns a tuple with the ActiveCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActiveCount

`func (o *CosellOverview) SetActiveCount(v int32)`

SetActiveCount sets ActiveCount field to given value.

### HasActiveCount

`func (o *CosellOverview) HasActiveCount() bool`

HasActiveCount returns a boolean if a field has been set.

### GetAvgPerDay

`func (o *CosellOverview) GetAvgPerDay() string`

GetAvgPerDay returns the AvgPerDay field if non-nil, zero value otherwise.

### GetAvgPerDayOk

`func (o *CosellOverview) GetAvgPerDayOk() (*string, bool)`

GetAvgPerDayOk returns a tuple with the AvgPerDay field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvgPerDay

`func (o *CosellOverview) SetAvgPerDay(v string)`

SetAvgPerDay sets AvgPerDay field to given value.

### HasAvgPerDay

`func (o *CosellOverview) HasAvgPerDay() bool`

HasAvgPerDay returns a boolean if a field has been set.

### GetClosedLostCount

`func (o *CosellOverview) GetClosedLostCount() int32`

GetClosedLostCount returns the ClosedLostCount field if non-nil, zero value otherwise.

### GetClosedLostCountOk

`func (o *CosellOverview) GetClosedLostCountOk() (*int32, bool)`

GetClosedLostCountOk returns a tuple with the ClosedLostCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClosedLostCount

`func (o *CosellOverview) SetClosedLostCount(v int32)`

SetClosedLostCount sets ClosedLostCount field to given value.

### HasClosedLostCount

`func (o *CosellOverview) HasClosedLostCount() bool`

HasClosedLostCount returns a boolean if a field has been set.

### GetClosedWonCount

`func (o *CosellOverview) GetClosedWonCount() int32`

GetClosedWonCount returns the ClosedWonCount field if non-nil, zero value otherwise.

### GetClosedWonCountOk

`func (o *CosellOverview) GetClosedWonCountOk() (*int32, bool)`

GetClosedWonCountOk returns a tuple with the ClosedWonCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClosedWonCount

`func (o *CosellOverview) SetClosedWonCount(v int32)`

SetClosedWonCount sets ClosedWonCount field to given value.

### HasClosedWonCount

`func (o *CosellOverview) HasClosedWonCount() bool`

HasClosedWonCount returns a boolean if a field has been set.

### GetInboundWinRate

`func (o *CosellOverview) GetInboundWinRate() string`

GetInboundWinRate returns the InboundWinRate field if non-nil, zero value otherwise.

### GetInboundWinRateOk

`func (o *CosellOverview) GetInboundWinRateOk() (*string, bool)`

GetInboundWinRateOk returns a tuple with the InboundWinRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInboundWinRate

`func (o *CosellOverview) SetInboundWinRate(v string)`

SetInboundWinRate sets InboundWinRate field to given value.

### HasInboundWinRate

`func (o *CosellOverview) HasInboundWinRate() bool`

HasInboundWinRate returns a boolean if a field has been set.

### GetOutboundWinRate

`func (o *CosellOverview) GetOutboundWinRate() string`

GetOutboundWinRate returns the OutboundWinRate field if non-nil, zero value otherwise.

### GetOutboundWinRateOk

`func (o *CosellOverview) GetOutboundWinRateOk() (*string, bool)`

GetOutboundWinRateOk returns a tuple with the OutboundWinRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutboundWinRate

`func (o *CosellOverview) SetOutboundWinRate(v string)`

SetOutboundWinRate sets OutboundWinRate field to given value.

### HasOutboundWinRate

`func (o *CosellOverview) HasOutboundWinRate() bool`

HasOutboundWinRate returns a boolean if a field has been set.

### GetTcv

`func (o *CosellOverview) GetTcv() []CosellTCVByCurrency`

GetTcv returns the Tcv field if non-nil, zero value otherwise.

### GetTcvOk

`func (o *CosellOverview) GetTcvOk() (*[]CosellTCVByCurrency, bool)`

GetTcvOk returns a tuple with the Tcv field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcv

`func (o *CosellOverview) SetTcv(v []CosellTCVByCurrency)`

SetTcv sets Tcv field to given value.

### HasTcv

`func (o *CosellOverview) HasTcv() bool`

HasTcv returns a boolean if a field has been set.

### GetTotalCount

`func (o *CosellOverview) GetTotalCount() int32`

GetTotalCount returns the TotalCount field if non-nil, zero value otherwise.

### GetTotalCountOk

`func (o *CosellOverview) GetTotalCountOk() (*int32, bool)`

GetTotalCountOk returns a tuple with the TotalCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalCount

`func (o *CosellOverview) SetTotalCount(v int32)`

SetTotalCount sets TotalCount field to given value.

### HasTotalCount

`func (o *CosellOverview) HasTotalCount() bool`

HasTotalCount returns a boolean if a field has been set.

### GetWinRate

`func (o *CosellOverview) GetWinRate() string`

GetWinRate returns the WinRate field if non-nil, zero value otherwise.

### GetWinRateOk

`func (o *CosellOverview) GetWinRateOk() (*string, bool)`

GetWinRateOk returns a tuple with the WinRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWinRate

`func (o *CosellOverview) SetWinRate(v string)`

SetWinRate sets WinRate field to given value.

### HasWinRate

`func (o *CosellOverview) HasWinRate() bool`

HasWinRate returns a boolean if a field has been set.

### GetWinRateTrend

`func (o *CosellOverview) GetWinRateTrend() string`

GetWinRateTrend returns the WinRateTrend field if non-nil, zero value otherwise.

### GetWinRateTrendOk

`func (o *CosellOverview) GetWinRateTrendOk() (*string, bool)`

GetWinRateTrendOk returns a tuple with the WinRateTrend field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWinRateTrend

`func (o *CosellOverview) SetWinRateTrend(v string)`

SetWinRateTrend sets WinRateTrend field to given value.

### HasWinRateTrend

`func (o *CosellOverview) HasWinRateTrend() bool`

HasWinRateTrend returns a boolean if a field has been set.

### GetYoyGrowthRate

`func (o *CosellOverview) GetYoyGrowthRate() string`

GetYoyGrowthRate returns the YoyGrowthRate field if non-nil, zero value otherwise.

### GetYoyGrowthRateOk

`func (o *CosellOverview) GetYoyGrowthRateOk() (*string, bool)`

GetYoyGrowthRateOk returns a tuple with the YoyGrowthRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetYoyGrowthRate

`func (o *CosellOverview) SetYoyGrowthRate(v string)`

SetYoyGrowthRate sets YoyGrowthRate field to given value.

### HasYoyGrowthRate

`func (o *CosellOverview) HasYoyGrowthRate() bool`

HasYoyGrowthRate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


