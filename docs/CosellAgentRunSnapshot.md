# CosellAgentRunSnapshot

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AwsScore** | Pointer to **int32** |  | [optional] 
**AwsScoreSyncedAt** | Pointer to **time.Time** | AwsScoreSyncedAt is when Suger last saw AWS&#39;s score change before this snapshot. | [optional] 
**CosellMotion** | Pointer to **string** |  | [optional] 
**RescoredAt** | Pointer to **time.Time** | RescoredAt is when AWS last changed the score or motion (After only). | [optional] 
**Stage** | Pointer to **string** |  | [optional] 

## Methods

### NewCosellAgentRunSnapshot

`func NewCosellAgentRunSnapshot() *CosellAgentRunSnapshot`

NewCosellAgentRunSnapshot instantiates a new CosellAgentRunSnapshot object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCosellAgentRunSnapshotWithDefaults

`func NewCosellAgentRunSnapshotWithDefaults() *CosellAgentRunSnapshot`

NewCosellAgentRunSnapshotWithDefaults instantiates a new CosellAgentRunSnapshot object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAwsScore

`func (o *CosellAgentRunSnapshot) GetAwsScore() int32`

GetAwsScore returns the AwsScore field if non-nil, zero value otherwise.

### GetAwsScoreOk

`func (o *CosellAgentRunSnapshot) GetAwsScoreOk() (*int32, bool)`

GetAwsScoreOk returns a tuple with the AwsScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsScore

`func (o *CosellAgentRunSnapshot) SetAwsScore(v int32)`

SetAwsScore sets AwsScore field to given value.

### HasAwsScore

`func (o *CosellAgentRunSnapshot) HasAwsScore() bool`

HasAwsScore returns a boolean if a field has been set.

### GetAwsScoreSyncedAt

`func (o *CosellAgentRunSnapshot) GetAwsScoreSyncedAt() time.Time`

GetAwsScoreSyncedAt returns the AwsScoreSyncedAt field if non-nil, zero value otherwise.

### GetAwsScoreSyncedAtOk

`func (o *CosellAgentRunSnapshot) GetAwsScoreSyncedAtOk() (*time.Time, bool)`

GetAwsScoreSyncedAtOk returns a tuple with the AwsScoreSyncedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsScoreSyncedAt

`func (o *CosellAgentRunSnapshot) SetAwsScoreSyncedAt(v time.Time)`

SetAwsScoreSyncedAt sets AwsScoreSyncedAt field to given value.

### HasAwsScoreSyncedAt

`func (o *CosellAgentRunSnapshot) HasAwsScoreSyncedAt() bool`

HasAwsScoreSyncedAt returns a boolean if a field has been set.

### GetCosellMotion

`func (o *CosellAgentRunSnapshot) GetCosellMotion() string`

GetCosellMotion returns the CosellMotion field if non-nil, zero value otherwise.

### GetCosellMotionOk

`func (o *CosellAgentRunSnapshot) GetCosellMotionOk() (*string, bool)`

GetCosellMotionOk returns a tuple with the CosellMotion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCosellMotion

`func (o *CosellAgentRunSnapshot) SetCosellMotion(v string)`

SetCosellMotion sets CosellMotion field to given value.

### HasCosellMotion

`func (o *CosellAgentRunSnapshot) HasCosellMotion() bool`

HasCosellMotion returns a boolean if a field has been set.

### GetRescoredAt

`func (o *CosellAgentRunSnapshot) GetRescoredAt() time.Time`

GetRescoredAt returns the RescoredAt field if non-nil, zero value otherwise.

### GetRescoredAtOk

`func (o *CosellAgentRunSnapshot) GetRescoredAtOk() (*time.Time, bool)`

GetRescoredAtOk returns a tuple with the RescoredAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRescoredAt

`func (o *CosellAgentRunSnapshot) SetRescoredAt(v time.Time)`

SetRescoredAt sets RescoredAt field to given value.

### HasRescoredAt

`func (o *CosellAgentRunSnapshot) HasRescoredAt() bool`

HasRescoredAt returns a boolean if a field has been set.

### GetStage

`func (o *CosellAgentRunSnapshot) GetStage() string`

GetStage returns the Stage field if non-nil, zero value otherwise.

### GetStageOk

`func (o *CosellAgentRunSnapshot) GetStageOk() (*string, bool)`

GetStageOk returns a tuple with the Stage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStage

`func (o *CosellAgentRunSnapshot) SetStage(v string)`

SetStage sets Stage field to given value.

### HasStage

`func (o *CosellAgentRunSnapshot) HasStage() bool`

HasStage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


