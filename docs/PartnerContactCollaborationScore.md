# PartnerContactCollaborationScore

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AiDeltaScore** | Pointer to **float32** | AIDeltaScore is the AI calibration delta in the range [-25, +25]. | [optional] 
**AiRationale** | Pointer to **string** | AIRationale is a one-line holistic explanation produced by Layer 2. It is the single string the UI surfaces to explain the score. | [optional] 
**BaseScore** | Pointer to **float32** | BaseScore is the rule-based component computed nightly: 0.30·reviewLayer + 0.70·referralBase, clamped to 0..100. | [optional] 
**FinalScore** | Pointer to **float32** | FinalScore &#x3D; clamp(BaseScore + AIDeltaScore, 0, 100). This is the value surfaced to read consumers. | [optional] 
**LastUpdateTime** | Pointer to **string** | LastUpdateTime is when this struct was last (re)written by Layer 2. | [optional] 

## Methods

### NewPartnerContactCollaborationScore

`func NewPartnerContactCollaborationScore() *PartnerContactCollaborationScore`

NewPartnerContactCollaborationScore instantiates a new PartnerContactCollaborationScore object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPartnerContactCollaborationScoreWithDefaults

`func NewPartnerContactCollaborationScoreWithDefaults() *PartnerContactCollaborationScore`

NewPartnerContactCollaborationScoreWithDefaults instantiates a new PartnerContactCollaborationScore object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAiDeltaScore

`func (o *PartnerContactCollaborationScore) GetAiDeltaScore() float32`

GetAiDeltaScore returns the AiDeltaScore field if non-nil, zero value otherwise.

### GetAiDeltaScoreOk

`func (o *PartnerContactCollaborationScore) GetAiDeltaScoreOk() (*float32, bool)`

GetAiDeltaScoreOk returns a tuple with the AiDeltaScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAiDeltaScore

`func (o *PartnerContactCollaborationScore) SetAiDeltaScore(v float32)`

SetAiDeltaScore sets AiDeltaScore field to given value.

### HasAiDeltaScore

`func (o *PartnerContactCollaborationScore) HasAiDeltaScore() bool`

HasAiDeltaScore returns a boolean if a field has been set.

### GetAiRationale

`func (o *PartnerContactCollaborationScore) GetAiRationale() string`

GetAiRationale returns the AiRationale field if non-nil, zero value otherwise.

### GetAiRationaleOk

`func (o *PartnerContactCollaborationScore) GetAiRationaleOk() (*string, bool)`

GetAiRationaleOk returns a tuple with the AiRationale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAiRationale

`func (o *PartnerContactCollaborationScore) SetAiRationale(v string)`

SetAiRationale sets AiRationale field to given value.

### HasAiRationale

`func (o *PartnerContactCollaborationScore) HasAiRationale() bool`

HasAiRationale returns a boolean if a field has been set.

### GetBaseScore

`func (o *PartnerContactCollaborationScore) GetBaseScore() float32`

GetBaseScore returns the BaseScore field if non-nil, zero value otherwise.

### GetBaseScoreOk

`func (o *PartnerContactCollaborationScore) GetBaseScoreOk() (*float32, bool)`

GetBaseScoreOk returns a tuple with the BaseScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBaseScore

`func (o *PartnerContactCollaborationScore) SetBaseScore(v float32)`

SetBaseScore sets BaseScore field to given value.

### HasBaseScore

`func (o *PartnerContactCollaborationScore) HasBaseScore() bool`

HasBaseScore returns a boolean if a field has been set.

### GetFinalScore

`func (o *PartnerContactCollaborationScore) GetFinalScore() float32`

GetFinalScore returns the FinalScore field if non-nil, zero value otherwise.

### GetFinalScoreOk

`func (o *PartnerContactCollaborationScore) GetFinalScoreOk() (*float32, bool)`

GetFinalScoreOk returns a tuple with the FinalScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFinalScore

`func (o *PartnerContactCollaborationScore) SetFinalScore(v float32)`

SetFinalScore sets FinalScore field to given value.

### HasFinalScore

`func (o *PartnerContactCollaborationScore) HasFinalScore() bool`

HasFinalScore returns a boolean if a field has been set.

### GetLastUpdateTime

`func (o *PartnerContactCollaborationScore) GetLastUpdateTime() string`

GetLastUpdateTime returns the LastUpdateTime field if non-nil, zero value otherwise.

### GetLastUpdateTimeOk

`func (o *PartnerContactCollaborationScore) GetLastUpdateTimeOk() (*string, bool)`

GetLastUpdateTimeOk returns a tuple with the LastUpdateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdateTime

`func (o *PartnerContactCollaborationScore) SetLastUpdateTime(v string)`

SetLastUpdateTime sets LastUpdateTime field to given value.

### HasLastUpdateTime

`func (o *PartnerContactCollaborationScore) HasLastUpdateTime() bool`

HasLastUpdateTime returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


