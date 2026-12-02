# StructsPredictQualityScoreResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Bucket** | Pointer to **string** | Bucket is the predicted band: LOWEST, LOW, MEDIUM, HIGH, HIGHEST. | [optional] 
**Dimensions** | Pointer to [**[]StructsQualityScoreDimension**](StructsQualityScoreDimension.md) | Dimensions is the per-rubric-dimension breakdown. | [optional] 
**Fixes** | Pointer to [**[]StructsQualityScoreFix**](StructsQualityScoreFix.md) | Fixes are prioritized suggestions, each tagged with the points it adds. | [optional] 
**Gate** | Pointer to [**[]StructsQualityScoreGateIssue**](StructsQualityScoreGateIssue.md) | Gate lists deterministic issues; non-empty means Score is 0. | [optional] 
**Score** | Pointer to **int32** | Score is the predicted AWS opportunity quality score, 0-100. | [optional] 
**Verdict** | Pointer to **string** | Verdict is a one-line human summary. | [optional] 

## Methods

### NewStructsPredictQualityScoreResponse

`func NewStructsPredictQualityScoreResponse() *StructsPredictQualityScoreResponse`

NewStructsPredictQualityScoreResponse instantiates a new StructsPredictQualityScoreResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStructsPredictQualityScoreResponseWithDefaults

`func NewStructsPredictQualityScoreResponseWithDefaults() *StructsPredictQualityScoreResponse`

NewStructsPredictQualityScoreResponseWithDefaults instantiates a new StructsPredictQualityScoreResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBucket

`func (o *StructsPredictQualityScoreResponse) GetBucket() string`

GetBucket returns the Bucket field if non-nil, zero value otherwise.

### GetBucketOk

`func (o *StructsPredictQualityScoreResponse) GetBucketOk() (*string, bool)`

GetBucketOk returns a tuple with the Bucket field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBucket

`func (o *StructsPredictQualityScoreResponse) SetBucket(v string)`

SetBucket sets Bucket field to given value.

### HasBucket

`func (o *StructsPredictQualityScoreResponse) HasBucket() bool`

HasBucket returns a boolean if a field has been set.

### GetDimensions

`func (o *StructsPredictQualityScoreResponse) GetDimensions() []StructsQualityScoreDimension`

GetDimensions returns the Dimensions field if non-nil, zero value otherwise.

### GetDimensionsOk

`func (o *StructsPredictQualityScoreResponse) GetDimensionsOk() (*[]StructsQualityScoreDimension, bool)`

GetDimensionsOk returns a tuple with the Dimensions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDimensions

`func (o *StructsPredictQualityScoreResponse) SetDimensions(v []StructsQualityScoreDimension)`

SetDimensions sets Dimensions field to given value.

### HasDimensions

`func (o *StructsPredictQualityScoreResponse) HasDimensions() bool`

HasDimensions returns a boolean if a field has been set.

### GetFixes

`func (o *StructsPredictQualityScoreResponse) GetFixes() []StructsQualityScoreFix`

GetFixes returns the Fixes field if non-nil, zero value otherwise.

### GetFixesOk

`func (o *StructsPredictQualityScoreResponse) GetFixesOk() (*[]StructsQualityScoreFix, bool)`

GetFixesOk returns a tuple with the Fixes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFixes

`func (o *StructsPredictQualityScoreResponse) SetFixes(v []StructsQualityScoreFix)`

SetFixes sets Fixes field to given value.

### HasFixes

`func (o *StructsPredictQualityScoreResponse) HasFixes() bool`

HasFixes returns a boolean if a field has been set.

### GetGate

`func (o *StructsPredictQualityScoreResponse) GetGate() []StructsQualityScoreGateIssue`

GetGate returns the Gate field if non-nil, zero value otherwise.

### GetGateOk

`func (o *StructsPredictQualityScoreResponse) GetGateOk() (*[]StructsQualityScoreGateIssue, bool)`

GetGateOk returns a tuple with the Gate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGate

`func (o *StructsPredictQualityScoreResponse) SetGate(v []StructsQualityScoreGateIssue)`

SetGate sets Gate field to given value.

### HasGate

`func (o *StructsPredictQualityScoreResponse) HasGate() bool`

HasGate returns a boolean if a field has been set.

### GetScore

`func (o *StructsPredictQualityScoreResponse) GetScore() int32`

GetScore returns the Score field if non-nil, zero value otherwise.

### GetScoreOk

`func (o *StructsPredictQualityScoreResponse) GetScoreOk() (*int32, bool)`

GetScoreOk returns a tuple with the Score field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScore

`func (o *StructsPredictQualityScoreResponse) SetScore(v int32)`

SetScore sets Score field to given value.

### HasScore

`func (o *StructsPredictQualityScoreResponse) HasScore() bool`

HasScore returns a boolean if a field has been set.

### GetVerdict

`func (o *StructsPredictQualityScoreResponse) GetVerdict() string`

GetVerdict returns the Verdict field if non-nil, zero value otherwise.

### GetVerdictOk

`func (o *StructsPredictQualityScoreResponse) GetVerdictOk() (*string, bool)`

GetVerdictOk returns a tuple with the Verdict field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerdict

`func (o *StructsPredictQualityScoreResponse) SetVerdict(v string)`

SetVerdict sets Verdict field to given value.

### HasVerdict

`func (o *StructsPredictQualityScoreResponse) HasVerdict() bool`

HasVerdict returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


