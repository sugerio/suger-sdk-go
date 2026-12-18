# HandlerGetEnrichmentProgressResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CycleProgressPercent** | Pointer to **int32** | CycleProgressPercent is the percentage of the cycle completed (0-100). | [optional] 
**CycleStartedAt** | Pointer to **time.Time** | CycleStartedAt is when the current refresh cycle began. | [optional] 
**EstimatedRunsRemaining** | Pointer to **int32** | EstimatedRunsRemaining is the estimated number of runs to complete the cycle. | [optional] 
**LastCycleCompletedAt** | Pointer to **time.Time** | LastCycleCompletedAt is when the previous cycle was completed. | [optional] 
**LastRunAt** | Pointer to **time.Time** | LastRunAt is the timestamp of the most recent enrichment run. | [optional] 
**LastRunRecordsProcessed** | Pointer to **int32** | LastRunRecordsProcessed is the number of records processed in the most recent run. | [optional] 
**NextCycleStartsAt** | Pointer to **time.Time** | NextCycleStartsAt is when the next cycle will start (only set when status is \&quot;waiting\&quot;). | [optional] 
**RecordsProcessedInCycle** | Pointer to **int32** | RecordsProcessedInCycle is the count of records processed in the current cycle. | [optional] 
**Status** | Pointer to **string** | Status indicates the current state of enrichment. Values: \&quot;active\&quot;, \&quot;not_started\&quot;, \&quot;in_progress\&quot;, \&quot;waiting\&quot; - \&quot;active\&quot;: Enrichment is running but refresh cycles are disabled (RefreshAfterDays &#x3D; -1) - \&quot;not_started\&quot;: No enrichment cycle has run yet - \&quot;in_progress\&quot;: Currently processing records in a cycle - \&quot;waiting\&quot;: Cycle completed, waiting for next scheduled run | [optional] 
**TotalMatchingRecords** | Pointer to **int32** | TotalMatchingRecords is the cached count of records matching the query. | [optional] 

## Methods

### NewHandlerGetEnrichmentProgressResponse

`func NewHandlerGetEnrichmentProgressResponse() *HandlerGetEnrichmentProgressResponse`

NewHandlerGetEnrichmentProgressResponse instantiates a new HandlerGetEnrichmentProgressResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlerGetEnrichmentProgressResponseWithDefaults

`func NewHandlerGetEnrichmentProgressResponseWithDefaults() *HandlerGetEnrichmentProgressResponse`

NewHandlerGetEnrichmentProgressResponseWithDefaults instantiates a new HandlerGetEnrichmentProgressResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCycleProgressPercent

`func (o *HandlerGetEnrichmentProgressResponse) GetCycleProgressPercent() int32`

GetCycleProgressPercent returns the CycleProgressPercent field if non-nil, zero value otherwise.

### GetCycleProgressPercentOk

`func (o *HandlerGetEnrichmentProgressResponse) GetCycleProgressPercentOk() (*int32, bool)`

GetCycleProgressPercentOk returns a tuple with the CycleProgressPercent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCycleProgressPercent

`func (o *HandlerGetEnrichmentProgressResponse) SetCycleProgressPercent(v int32)`

SetCycleProgressPercent sets CycleProgressPercent field to given value.

### HasCycleProgressPercent

`func (o *HandlerGetEnrichmentProgressResponse) HasCycleProgressPercent() bool`

HasCycleProgressPercent returns a boolean if a field has been set.

### GetCycleStartedAt

`func (o *HandlerGetEnrichmentProgressResponse) GetCycleStartedAt() time.Time`

GetCycleStartedAt returns the CycleStartedAt field if non-nil, zero value otherwise.

### GetCycleStartedAtOk

`func (o *HandlerGetEnrichmentProgressResponse) GetCycleStartedAtOk() (*time.Time, bool)`

GetCycleStartedAtOk returns a tuple with the CycleStartedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCycleStartedAt

`func (o *HandlerGetEnrichmentProgressResponse) SetCycleStartedAt(v time.Time)`

SetCycleStartedAt sets CycleStartedAt field to given value.

### HasCycleStartedAt

`func (o *HandlerGetEnrichmentProgressResponse) HasCycleStartedAt() bool`

HasCycleStartedAt returns a boolean if a field has been set.

### GetEstimatedRunsRemaining

`func (o *HandlerGetEnrichmentProgressResponse) GetEstimatedRunsRemaining() int32`

GetEstimatedRunsRemaining returns the EstimatedRunsRemaining field if non-nil, zero value otherwise.

### GetEstimatedRunsRemainingOk

`func (o *HandlerGetEnrichmentProgressResponse) GetEstimatedRunsRemainingOk() (*int32, bool)`

GetEstimatedRunsRemainingOk returns a tuple with the EstimatedRunsRemaining field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimatedRunsRemaining

`func (o *HandlerGetEnrichmentProgressResponse) SetEstimatedRunsRemaining(v int32)`

SetEstimatedRunsRemaining sets EstimatedRunsRemaining field to given value.

### HasEstimatedRunsRemaining

`func (o *HandlerGetEnrichmentProgressResponse) HasEstimatedRunsRemaining() bool`

HasEstimatedRunsRemaining returns a boolean if a field has been set.

### GetLastCycleCompletedAt

`func (o *HandlerGetEnrichmentProgressResponse) GetLastCycleCompletedAt() time.Time`

GetLastCycleCompletedAt returns the LastCycleCompletedAt field if non-nil, zero value otherwise.

### GetLastCycleCompletedAtOk

`func (o *HandlerGetEnrichmentProgressResponse) GetLastCycleCompletedAtOk() (*time.Time, bool)`

GetLastCycleCompletedAtOk returns a tuple with the LastCycleCompletedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastCycleCompletedAt

`func (o *HandlerGetEnrichmentProgressResponse) SetLastCycleCompletedAt(v time.Time)`

SetLastCycleCompletedAt sets LastCycleCompletedAt field to given value.

### HasLastCycleCompletedAt

`func (o *HandlerGetEnrichmentProgressResponse) HasLastCycleCompletedAt() bool`

HasLastCycleCompletedAt returns a boolean if a field has been set.

### GetLastRunAt

`func (o *HandlerGetEnrichmentProgressResponse) GetLastRunAt() time.Time`

GetLastRunAt returns the LastRunAt field if non-nil, zero value otherwise.

### GetLastRunAtOk

`func (o *HandlerGetEnrichmentProgressResponse) GetLastRunAtOk() (*time.Time, bool)`

GetLastRunAtOk returns a tuple with the LastRunAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastRunAt

`func (o *HandlerGetEnrichmentProgressResponse) SetLastRunAt(v time.Time)`

SetLastRunAt sets LastRunAt field to given value.

### HasLastRunAt

`func (o *HandlerGetEnrichmentProgressResponse) HasLastRunAt() bool`

HasLastRunAt returns a boolean if a field has been set.

### GetLastRunRecordsProcessed

`func (o *HandlerGetEnrichmentProgressResponse) GetLastRunRecordsProcessed() int32`

GetLastRunRecordsProcessed returns the LastRunRecordsProcessed field if non-nil, zero value otherwise.

### GetLastRunRecordsProcessedOk

`func (o *HandlerGetEnrichmentProgressResponse) GetLastRunRecordsProcessedOk() (*int32, bool)`

GetLastRunRecordsProcessedOk returns a tuple with the LastRunRecordsProcessed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastRunRecordsProcessed

`func (o *HandlerGetEnrichmentProgressResponse) SetLastRunRecordsProcessed(v int32)`

SetLastRunRecordsProcessed sets LastRunRecordsProcessed field to given value.

### HasLastRunRecordsProcessed

`func (o *HandlerGetEnrichmentProgressResponse) HasLastRunRecordsProcessed() bool`

HasLastRunRecordsProcessed returns a boolean if a field has been set.

### GetNextCycleStartsAt

`func (o *HandlerGetEnrichmentProgressResponse) GetNextCycleStartsAt() time.Time`

GetNextCycleStartsAt returns the NextCycleStartsAt field if non-nil, zero value otherwise.

### GetNextCycleStartsAtOk

`func (o *HandlerGetEnrichmentProgressResponse) GetNextCycleStartsAtOk() (*time.Time, bool)`

GetNextCycleStartsAtOk returns a tuple with the NextCycleStartsAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextCycleStartsAt

`func (o *HandlerGetEnrichmentProgressResponse) SetNextCycleStartsAt(v time.Time)`

SetNextCycleStartsAt sets NextCycleStartsAt field to given value.

### HasNextCycleStartsAt

`func (o *HandlerGetEnrichmentProgressResponse) HasNextCycleStartsAt() bool`

HasNextCycleStartsAt returns a boolean if a field has been set.

### GetRecordsProcessedInCycle

`func (o *HandlerGetEnrichmentProgressResponse) GetRecordsProcessedInCycle() int32`

GetRecordsProcessedInCycle returns the RecordsProcessedInCycle field if non-nil, zero value otherwise.

### GetRecordsProcessedInCycleOk

`func (o *HandlerGetEnrichmentProgressResponse) GetRecordsProcessedInCycleOk() (*int32, bool)`

GetRecordsProcessedInCycleOk returns a tuple with the RecordsProcessedInCycle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecordsProcessedInCycle

`func (o *HandlerGetEnrichmentProgressResponse) SetRecordsProcessedInCycle(v int32)`

SetRecordsProcessedInCycle sets RecordsProcessedInCycle field to given value.

### HasRecordsProcessedInCycle

`func (o *HandlerGetEnrichmentProgressResponse) HasRecordsProcessedInCycle() bool`

HasRecordsProcessedInCycle returns a boolean if a field has been set.

### GetStatus

`func (o *HandlerGetEnrichmentProgressResponse) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *HandlerGetEnrichmentProgressResponse) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *HandlerGetEnrichmentProgressResponse) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *HandlerGetEnrichmentProgressResponse) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetTotalMatchingRecords

`func (o *HandlerGetEnrichmentProgressResponse) GetTotalMatchingRecords() int32`

GetTotalMatchingRecords returns the TotalMatchingRecords field if non-nil, zero value otherwise.

### GetTotalMatchingRecordsOk

`func (o *HandlerGetEnrichmentProgressResponse) GetTotalMatchingRecordsOk() (*int32, bool)`

GetTotalMatchingRecordsOk returns a tuple with the TotalMatchingRecords field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalMatchingRecords

`func (o *HandlerGetEnrichmentProgressResponse) SetTotalMatchingRecords(v int32)`

SetTotalMatchingRecords sets TotalMatchingRecords field to given value.

### HasTotalMatchingRecords

`func (o *HandlerGetEnrichmentProgressResponse) HasTotalMatchingRecords() bool`

HasTotalMatchingRecords returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


