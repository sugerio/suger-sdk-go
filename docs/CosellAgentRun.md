# CosellAgentRun

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**After** | Pointer to [**CosellAgentRunSnapshot**](CosellAgentRunSnapshot.md) |  | [optional] 
**AppliedAt** | Pointer to **time.Time** |  | [optional] 
**AppliedBy** | Pointer to **string** | AppliedBy is the person who approved; empty for an Auto save. | [optional] 
**Attempt** | Pointer to **int32** | Attempt is the skill&#39;s try count on this referral once this record was made: a proposal or a save is a new try, an outcome is not. | [optional] 
**Before** | Pointer to [**CosellAgentRunSnapshot**](CosellAgentRunSnapshot.md) | Before is the referral as AWS saw it just before the change; After is what AWS showed after it, kept up to date with each AWS change until the agent&#39;s next attempt on the referral. | [optional] 
**ClearedBy** | Pointer to **string** | ClearedBy is the person who cleared the agent&#39;s blocker (CLEARED). | [optional] 
**Mode** | Pointer to [**StructsCosellAgentMode**](StructsCosellAgentMode.md) | Mode is the org&#39;s approval mode when the record was made: AUTO for the agent&#39;s own save, and the org&#39;s mode for a proposal or outcome (before Nov 2026 every proposal said REVIEW). | [optional] 
**Proposal** | Pointer to [**CosellAgentProposal**](CosellAgentProposal.md) | Proposal is the change as shown on the card, kept after it is decided. | [optional] 
**Reason** | Pointer to **string** | Reason is the outcome&#39;s reason, the rejection&#39;s reason, or why the record was made. | [optional] 
**RecordedAt** | Pointer to **time.Time** |  | [optional] 
**RejectedAt** | Pointer to **time.Time** |  | [optional] 
**RejectedBy** | Pointer to **string** |  | [optional] 
**ResetBy** | Pointer to **string** | ResetBy is the person who reset the agent&#39;s tries (ATTEMPTS_RESET). | [optional] 
**RunId** | Pointer to **string** | RunID is the agent run that made this attempt (\&quot;chat\&quot; for one made in the co-sell chat). | [optional] 
**SkillId** | Pointer to **string** |  | [optional] 
**Status** | Pointer to [**CosellAgentRunStatus**](CosellAgentRunStatus.md) |  | [optional] 

## Methods

### NewCosellAgentRun

`func NewCosellAgentRun() *CosellAgentRun`

NewCosellAgentRun instantiates a new CosellAgentRun object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCosellAgentRunWithDefaults

`func NewCosellAgentRunWithDefaults() *CosellAgentRun`

NewCosellAgentRunWithDefaults instantiates a new CosellAgentRun object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAfter

`func (o *CosellAgentRun) GetAfter() CosellAgentRunSnapshot`

GetAfter returns the After field if non-nil, zero value otherwise.

### GetAfterOk

`func (o *CosellAgentRun) GetAfterOk() (*CosellAgentRunSnapshot, bool)`

GetAfterOk returns a tuple with the After field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAfter

`func (o *CosellAgentRun) SetAfter(v CosellAgentRunSnapshot)`

SetAfter sets After field to given value.

### HasAfter

`func (o *CosellAgentRun) HasAfter() bool`

HasAfter returns a boolean if a field has been set.

### GetAppliedAt

`func (o *CosellAgentRun) GetAppliedAt() time.Time`

GetAppliedAt returns the AppliedAt field if non-nil, zero value otherwise.

### GetAppliedAtOk

`func (o *CosellAgentRun) GetAppliedAtOk() (*time.Time, bool)`

GetAppliedAtOk returns a tuple with the AppliedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppliedAt

`func (o *CosellAgentRun) SetAppliedAt(v time.Time)`

SetAppliedAt sets AppliedAt field to given value.

### HasAppliedAt

`func (o *CosellAgentRun) HasAppliedAt() bool`

HasAppliedAt returns a boolean if a field has been set.

### GetAppliedBy

`func (o *CosellAgentRun) GetAppliedBy() string`

GetAppliedBy returns the AppliedBy field if non-nil, zero value otherwise.

### GetAppliedByOk

`func (o *CosellAgentRun) GetAppliedByOk() (*string, bool)`

GetAppliedByOk returns a tuple with the AppliedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppliedBy

`func (o *CosellAgentRun) SetAppliedBy(v string)`

SetAppliedBy sets AppliedBy field to given value.

### HasAppliedBy

`func (o *CosellAgentRun) HasAppliedBy() bool`

HasAppliedBy returns a boolean if a field has been set.

### GetAttempt

`func (o *CosellAgentRun) GetAttempt() int32`

GetAttempt returns the Attempt field if non-nil, zero value otherwise.

### GetAttemptOk

`func (o *CosellAgentRun) GetAttemptOk() (*int32, bool)`

GetAttemptOk returns a tuple with the Attempt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttempt

`func (o *CosellAgentRun) SetAttempt(v int32)`

SetAttempt sets Attempt field to given value.

### HasAttempt

`func (o *CosellAgentRun) HasAttempt() bool`

HasAttempt returns a boolean if a field has been set.

### GetBefore

`func (o *CosellAgentRun) GetBefore() CosellAgentRunSnapshot`

GetBefore returns the Before field if non-nil, zero value otherwise.

### GetBeforeOk

`func (o *CosellAgentRun) GetBeforeOk() (*CosellAgentRunSnapshot, bool)`

GetBeforeOk returns a tuple with the Before field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBefore

`func (o *CosellAgentRun) SetBefore(v CosellAgentRunSnapshot)`

SetBefore sets Before field to given value.

### HasBefore

`func (o *CosellAgentRun) HasBefore() bool`

HasBefore returns a boolean if a field has been set.

### GetClearedBy

`func (o *CosellAgentRun) GetClearedBy() string`

GetClearedBy returns the ClearedBy field if non-nil, zero value otherwise.

### GetClearedByOk

`func (o *CosellAgentRun) GetClearedByOk() (*string, bool)`

GetClearedByOk returns a tuple with the ClearedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClearedBy

`func (o *CosellAgentRun) SetClearedBy(v string)`

SetClearedBy sets ClearedBy field to given value.

### HasClearedBy

`func (o *CosellAgentRun) HasClearedBy() bool`

HasClearedBy returns a boolean if a field has been set.

### GetMode

`func (o *CosellAgentRun) GetMode() StructsCosellAgentMode`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *CosellAgentRun) GetModeOk() (*StructsCosellAgentMode, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *CosellAgentRun) SetMode(v StructsCosellAgentMode)`

SetMode sets Mode field to given value.

### HasMode

`func (o *CosellAgentRun) HasMode() bool`

HasMode returns a boolean if a field has been set.

### GetProposal

`func (o *CosellAgentRun) GetProposal() CosellAgentProposal`

GetProposal returns the Proposal field if non-nil, zero value otherwise.

### GetProposalOk

`func (o *CosellAgentRun) GetProposalOk() (*CosellAgentProposal, bool)`

GetProposalOk returns a tuple with the Proposal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProposal

`func (o *CosellAgentRun) SetProposal(v CosellAgentProposal)`

SetProposal sets Proposal field to given value.

### HasProposal

`func (o *CosellAgentRun) HasProposal() bool`

HasProposal returns a boolean if a field has been set.

### GetReason

`func (o *CosellAgentRun) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *CosellAgentRun) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *CosellAgentRun) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *CosellAgentRun) HasReason() bool`

HasReason returns a boolean if a field has been set.

### GetRecordedAt

`func (o *CosellAgentRun) GetRecordedAt() time.Time`

GetRecordedAt returns the RecordedAt field if non-nil, zero value otherwise.

### GetRecordedAtOk

`func (o *CosellAgentRun) GetRecordedAtOk() (*time.Time, bool)`

GetRecordedAtOk returns a tuple with the RecordedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecordedAt

`func (o *CosellAgentRun) SetRecordedAt(v time.Time)`

SetRecordedAt sets RecordedAt field to given value.

### HasRecordedAt

`func (o *CosellAgentRun) HasRecordedAt() bool`

HasRecordedAt returns a boolean if a field has been set.

### GetRejectedAt

`func (o *CosellAgentRun) GetRejectedAt() time.Time`

GetRejectedAt returns the RejectedAt field if non-nil, zero value otherwise.

### GetRejectedAtOk

`func (o *CosellAgentRun) GetRejectedAtOk() (*time.Time, bool)`

GetRejectedAtOk returns a tuple with the RejectedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRejectedAt

`func (o *CosellAgentRun) SetRejectedAt(v time.Time)`

SetRejectedAt sets RejectedAt field to given value.

### HasRejectedAt

`func (o *CosellAgentRun) HasRejectedAt() bool`

HasRejectedAt returns a boolean if a field has been set.

### GetRejectedBy

`func (o *CosellAgentRun) GetRejectedBy() string`

GetRejectedBy returns the RejectedBy field if non-nil, zero value otherwise.

### GetRejectedByOk

`func (o *CosellAgentRun) GetRejectedByOk() (*string, bool)`

GetRejectedByOk returns a tuple with the RejectedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRejectedBy

`func (o *CosellAgentRun) SetRejectedBy(v string)`

SetRejectedBy sets RejectedBy field to given value.

### HasRejectedBy

`func (o *CosellAgentRun) HasRejectedBy() bool`

HasRejectedBy returns a boolean if a field has been set.

### GetResetBy

`func (o *CosellAgentRun) GetResetBy() string`

GetResetBy returns the ResetBy field if non-nil, zero value otherwise.

### GetResetByOk

`func (o *CosellAgentRun) GetResetByOk() (*string, bool)`

GetResetByOk returns a tuple with the ResetBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResetBy

`func (o *CosellAgentRun) SetResetBy(v string)`

SetResetBy sets ResetBy field to given value.

### HasResetBy

`func (o *CosellAgentRun) HasResetBy() bool`

HasResetBy returns a boolean if a field has been set.

### GetRunId

`func (o *CosellAgentRun) GetRunId() string`

GetRunId returns the RunId field if non-nil, zero value otherwise.

### GetRunIdOk

`func (o *CosellAgentRun) GetRunIdOk() (*string, bool)`

GetRunIdOk returns a tuple with the RunId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRunId

`func (o *CosellAgentRun) SetRunId(v string)`

SetRunId sets RunId field to given value.

### HasRunId

`func (o *CosellAgentRun) HasRunId() bool`

HasRunId returns a boolean if a field has been set.

### GetSkillId

`func (o *CosellAgentRun) GetSkillId() string`

GetSkillId returns the SkillId field if non-nil, zero value otherwise.

### GetSkillIdOk

`func (o *CosellAgentRun) GetSkillIdOk() (*string, bool)`

GetSkillIdOk returns a tuple with the SkillId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkillId

`func (o *CosellAgentRun) SetSkillId(v string)`

SetSkillId sets SkillId field to given value.

### HasSkillId

`func (o *CosellAgentRun) HasSkillId() bool`

HasSkillId returns a boolean if a field has been set.

### GetStatus

`func (o *CosellAgentRun) GetStatus() CosellAgentRunStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CosellAgentRun) GetStatusOk() (*CosellAgentRunStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CosellAgentRun) SetStatus(v CosellAgentRunStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *CosellAgentRun) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


