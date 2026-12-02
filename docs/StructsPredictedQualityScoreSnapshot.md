# StructsPredictedQualityScoreSnapshot

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Bucket** | Pointer to **string** | Bucket is the predicted band: LOWEST, LOW, MEDIUM, HIGH, HIGHEST. | [optional] 
**PredictedAt** | Pointer to **time.Time** | PredictedAt is when the prediction was made. | [optional] 
**Score** | Pointer to **int32** | Score is the predicted quality score, 0-100. | [optional] 

## Methods

### NewStructsPredictedQualityScoreSnapshot

`func NewStructsPredictedQualityScoreSnapshot() *StructsPredictedQualityScoreSnapshot`

NewStructsPredictedQualityScoreSnapshot instantiates a new StructsPredictedQualityScoreSnapshot object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStructsPredictedQualityScoreSnapshotWithDefaults

`func NewStructsPredictedQualityScoreSnapshotWithDefaults() *StructsPredictedQualityScoreSnapshot`

NewStructsPredictedQualityScoreSnapshotWithDefaults instantiates a new StructsPredictedQualityScoreSnapshot object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBucket

`func (o *StructsPredictedQualityScoreSnapshot) GetBucket() string`

GetBucket returns the Bucket field if non-nil, zero value otherwise.

### GetBucketOk

`func (o *StructsPredictedQualityScoreSnapshot) GetBucketOk() (*string, bool)`

GetBucketOk returns a tuple with the Bucket field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBucket

`func (o *StructsPredictedQualityScoreSnapshot) SetBucket(v string)`

SetBucket sets Bucket field to given value.

### HasBucket

`func (o *StructsPredictedQualityScoreSnapshot) HasBucket() bool`

HasBucket returns a boolean if a field has been set.

### GetPredictedAt

`func (o *StructsPredictedQualityScoreSnapshot) GetPredictedAt() time.Time`

GetPredictedAt returns the PredictedAt field if non-nil, zero value otherwise.

### GetPredictedAtOk

`func (o *StructsPredictedQualityScoreSnapshot) GetPredictedAtOk() (*time.Time, bool)`

GetPredictedAtOk returns a tuple with the PredictedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPredictedAt

`func (o *StructsPredictedQualityScoreSnapshot) SetPredictedAt(v time.Time)`

SetPredictedAt sets PredictedAt field to given value.

### HasPredictedAt

`func (o *StructsPredictedQualityScoreSnapshot) HasPredictedAt() bool`

HasPredictedAt returns a boolean if a field has been set.

### GetScore

`func (o *StructsPredictedQualityScoreSnapshot) GetScore() int32`

GetScore returns the Score field if non-nil, zero value otherwise.

### GetScoreOk

`func (o *StructsPredictedQualityScoreSnapshot) GetScoreOk() (*int32, bool)`

GetScoreOk returns a tuple with the Score field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScore

`func (o *StructsPredictedQualityScoreSnapshot) SetScore(v int32)`

SetScore sets Score field to given value.

### HasScore

`func (o *StructsPredictedQualityScoreSnapshot) HasScore() bool`

HasScore returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


