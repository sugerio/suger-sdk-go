# ReadinessNotifiedEntry

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DataFeedConfiguredAt** | Pointer to **time.Time** | Set by the evaluator on first observation of MdfsEnrollmentPassed — the FIRST_SYNC_STALLED escalation clock. | [optional] 
**FailureClaimedAt** | Pointer to **time.Time** | Failure-notification lease for this integration. | [optional] 
**FailureSentAt** | Pointer to **time.Time** |  | [optional] 
**FirstVerifiedAt** | Pointer to **time.Time** | Set by the evaluator on first observation of status VERIFIED — the 24h failure-grace clock (the integration table has no verified-at column: creation_time may long predate verification and last_update_time is rewritten hourly). Never used for readiness participation. | [optional] 

## Methods

### NewReadinessNotifiedEntry

`func NewReadinessNotifiedEntry() *ReadinessNotifiedEntry`

NewReadinessNotifiedEntry instantiates a new ReadinessNotifiedEntry object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReadinessNotifiedEntryWithDefaults

`func NewReadinessNotifiedEntryWithDefaults() *ReadinessNotifiedEntry`

NewReadinessNotifiedEntryWithDefaults instantiates a new ReadinessNotifiedEntry object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDataFeedConfiguredAt

`func (o *ReadinessNotifiedEntry) GetDataFeedConfiguredAt() time.Time`

GetDataFeedConfiguredAt returns the DataFeedConfiguredAt field if non-nil, zero value otherwise.

### GetDataFeedConfiguredAtOk

`func (o *ReadinessNotifiedEntry) GetDataFeedConfiguredAtOk() (*time.Time, bool)`

GetDataFeedConfiguredAtOk returns a tuple with the DataFeedConfiguredAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataFeedConfiguredAt

`func (o *ReadinessNotifiedEntry) SetDataFeedConfiguredAt(v time.Time)`

SetDataFeedConfiguredAt sets DataFeedConfiguredAt field to given value.

### HasDataFeedConfiguredAt

`func (o *ReadinessNotifiedEntry) HasDataFeedConfiguredAt() bool`

HasDataFeedConfiguredAt returns a boolean if a field has been set.

### GetFailureClaimedAt

`func (o *ReadinessNotifiedEntry) GetFailureClaimedAt() time.Time`

GetFailureClaimedAt returns the FailureClaimedAt field if non-nil, zero value otherwise.

### GetFailureClaimedAtOk

`func (o *ReadinessNotifiedEntry) GetFailureClaimedAtOk() (*time.Time, bool)`

GetFailureClaimedAtOk returns a tuple with the FailureClaimedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailureClaimedAt

`func (o *ReadinessNotifiedEntry) SetFailureClaimedAt(v time.Time)`

SetFailureClaimedAt sets FailureClaimedAt field to given value.

### HasFailureClaimedAt

`func (o *ReadinessNotifiedEntry) HasFailureClaimedAt() bool`

HasFailureClaimedAt returns a boolean if a field has been set.

### GetFailureSentAt

`func (o *ReadinessNotifiedEntry) GetFailureSentAt() time.Time`

GetFailureSentAt returns the FailureSentAt field if non-nil, zero value otherwise.

### GetFailureSentAtOk

`func (o *ReadinessNotifiedEntry) GetFailureSentAtOk() (*time.Time, bool)`

GetFailureSentAtOk returns a tuple with the FailureSentAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailureSentAt

`func (o *ReadinessNotifiedEntry) SetFailureSentAt(v time.Time)`

SetFailureSentAt sets FailureSentAt field to given value.

### HasFailureSentAt

`func (o *ReadinessNotifiedEntry) HasFailureSentAt() bool`

HasFailureSentAt returns a boolean if a field has been set.

### GetFirstVerifiedAt

`func (o *ReadinessNotifiedEntry) GetFirstVerifiedAt() time.Time`

GetFirstVerifiedAt returns the FirstVerifiedAt field if non-nil, zero value otherwise.

### GetFirstVerifiedAtOk

`func (o *ReadinessNotifiedEntry) GetFirstVerifiedAtOk() (*time.Time, bool)`

GetFirstVerifiedAtOk returns a tuple with the FirstVerifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstVerifiedAt

`func (o *ReadinessNotifiedEntry) SetFirstVerifiedAt(v time.Time)`

SetFirstVerifiedAt sets FirstVerifiedAt field to given value.

### HasFirstVerifiedAt

`func (o *ReadinessNotifiedEntry) HasFirstVerifiedAt() bool`

HasFirstVerifiedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


