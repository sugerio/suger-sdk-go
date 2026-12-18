# GetAIUsageResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EndTime** | Pointer to **string** | EndTime is the end of the queried time range. | [optional] 
**HasMore** | Pointer to **bool** | HasMore indicates if there are more records available beyond the current page. | [optional] 
**Limit** | Pointer to **int32** | Limit is the limit used for this query. | [optional] 
**Offset** | Pointer to **int32** | Offset is the offset used for this query. | [optional] 
**Records** | Pointer to [**[]AIUsageRecord**](AIUsageRecord.md) | Records contains the usage records for the time range. | [optional] 
**StartTime** | Pointer to **string** | StartTime is the start of the queried time range. | [optional] 
**TotalCount** | Pointer to **int32** | TotalCount is the total number of records matching the query (before pagination). | [optional] 

## Methods

### NewGetAIUsageResponse

`func NewGetAIUsageResponse() *GetAIUsageResponse`

NewGetAIUsageResponse instantiates a new GetAIUsageResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetAIUsageResponseWithDefaults

`func NewGetAIUsageResponseWithDefaults() *GetAIUsageResponse`

NewGetAIUsageResponseWithDefaults instantiates a new GetAIUsageResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEndTime

`func (o *GetAIUsageResponse) GetEndTime() string`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *GetAIUsageResponse) GetEndTimeOk() (*string, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *GetAIUsageResponse) SetEndTime(v string)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *GetAIUsageResponse) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.

### GetHasMore

`func (o *GetAIUsageResponse) GetHasMore() bool`

GetHasMore returns the HasMore field if non-nil, zero value otherwise.

### GetHasMoreOk

`func (o *GetAIUsageResponse) GetHasMoreOk() (*bool, bool)`

GetHasMoreOk returns a tuple with the HasMore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasMore

`func (o *GetAIUsageResponse) SetHasMore(v bool)`

SetHasMore sets HasMore field to given value.

### HasHasMore

`func (o *GetAIUsageResponse) HasHasMore() bool`

HasHasMore returns a boolean if a field has been set.

### GetLimit

`func (o *GetAIUsageResponse) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *GetAIUsageResponse) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *GetAIUsageResponse) SetLimit(v int32)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *GetAIUsageResponse) HasLimit() bool`

HasLimit returns a boolean if a field has been set.

### GetOffset

`func (o *GetAIUsageResponse) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *GetAIUsageResponse) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *GetAIUsageResponse) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *GetAIUsageResponse) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetRecords

`func (o *GetAIUsageResponse) GetRecords() []AIUsageRecord`

GetRecords returns the Records field if non-nil, zero value otherwise.

### GetRecordsOk

`func (o *GetAIUsageResponse) GetRecordsOk() (*[]AIUsageRecord, bool)`

GetRecordsOk returns a tuple with the Records field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecords

`func (o *GetAIUsageResponse) SetRecords(v []AIUsageRecord)`

SetRecords sets Records field to given value.

### HasRecords

`func (o *GetAIUsageResponse) HasRecords() bool`

HasRecords returns a boolean if a field has been set.

### GetStartTime

`func (o *GetAIUsageResponse) GetStartTime() string`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *GetAIUsageResponse) GetStartTimeOk() (*string, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *GetAIUsageResponse) SetStartTime(v string)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *GetAIUsageResponse) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.

### GetTotalCount

`func (o *GetAIUsageResponse) GetTotalCount() int32`

GetTotalCount returns the TotalCount field if non-nil, zero value otherwise.

### GetTotalCountOk

`func (o *GetAIUsageResponse) GetTotalCountOk() (*int32, bool)`

GetTotalCountOk returns a tuple with the TotalCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalCount

`func (o *GetAIUsageResponse) SetTotalCount(v int32)`

SetTotalCount sets TotalCount field to given value.

### HasTotalCount

`func (o *GetAIUsageResponse) HasTotalCount() bool`

HasTotalCount returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


