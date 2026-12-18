# CosellAgentReferralState

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApprovedAt** | Pointer to **time.Time** |  | [optional] 
**ApprovedBy** | Pointer to **string** | ApprovedBy and ApprovedAt record the person who approved the latest proposal. | [optional] 
**AttemptsBySkill** | Pointer to **map[string]int32** | AttemptsBySkill counts the agent&#39;s tries on this referral per skill: each proposal and each Auto save, rejected ones included; a NEEDS_/BLOCKED_ outcome is not a try. Kept here rather than counted from metaInfo.partnerOpsRuns, which holds only the last 10 records. At CosellAgentMaxAttempts the agent may not try again until a person resets it. | [optional] 
**AwsScoreBefore** | Pointer to **int32** | AwsScoreBefore is AWS&#39;s quality score just before the agent&#39;s latest update, and AwsScoreBeforeAt when it was read, so the improvement can be shown. | [optional] 
**AwsScoreBeforeAt** | Pointer to **time.Time** |  | [optional] 
**CosellMotionBefore** | Pointer to **string** | CosellMotionBefore is AWS&#39;s co-sell motion just before the agent&#39;s latest update, for the Agent-engaged -&gt; AWS Field-engaged flip. Kept here, not read from the newest run record, which a later NEEDS_/SKIPPED_ record taken after the update would replace. | [optional] 
**FundRequest** | Pointer to [**CosellAgentProposal**](CosellAgentProposal.md) | FundRequest is the funding application waiting for a person to approve or reject (kind fund-request); nil when none is waiting. It is kept apart from Proposal so a fund request and a referral change can wait side by side, each decided on its own. | [optional] 
**LastClearedBySkill** | Pointer to **map[string]string** | LastClearedBySkill records when a person last cleared each skill&#39;s blocker on this referral. The server refuses that skill&#39;s agent runs on the referral for CosellAgentClearHold afterwards, so the next nightly run does not raise the same blocker again. | [optional] 
**LastRejection** | Pointer to [**CosellAgentRejection**](CosellAgentRejection.md) | LastRejection records the latest rejected proposal, so the agent skips the referral for a while and follows the reason. | [optional] 
**LastRejectionBySkill** | Pointer to [**map[string]CosellAgentRejection**](CosellAgentRejection.md) | LastRejectionBySkill records each skill&#39;s latest rejected proposal, so a skill&#39;s pick query skips the referral for a while after a person rejected that skill&#39;s proposal. LastRejection keeps only referral changes, so a rejected fund request does not hold back the enhancer. | [optional] 
**LastSkippedAt** | Pointer to **time.Time** | LastSkippedAt is when an agent run last worked this referral and stored nothing: every value it would set already matched (no change), or the change was predicted to score lower. Neither is a try nor moves the rescore cooldown, so the skill&#39;s pick query (referral-repair.md) holds the referral for 7 days from this instead; without it a nightly run re-picks and re-researches the same referral every night. | [optional] 
**Lifecycle** | Pointer to [**CosellAgentLifecycle**](CosellAgentLifecycle.md) | Lifecycle is which of the five states the Proposal column shows, written with every run record so the list can filter on it: Applied and Outcome share statusCode UPDATED and differ only by whether AWS has re-scored since. Missing on referrals the agent has not worked since it was added; the console then reads statusCode. | [optional] 
**Note** | Pointer to **string** | Note is set only on a ProposeCosellReferralUpdate response, to say why nothing was stored (e.g. the proposal was predicted to score lower than AWS&#39;s current score). Never stored. | [optional] 
**PrefillOwner** | Pointer to [**SugerCosellAgentOwner**](SugerCosellAgentOwner.md) | PrefillOwner is the owner a person approved for a Pending Acceptance partner co-sell; Accept &amp; Complete opens with it. The AI service writes it. | [optional] 
**Proposal** | Pointer to [**CosellAgentProposal**](CosellAgentProposal.md) | Proposal is the referral change waiting for a person to approve or reject; nil when none is waiting. | [optional] 
**Reason** | Pointer to **string** | Reason is the specifics behind StatusCode, e.g. \&quot;No dated next step in any source\&quot;. | [optional] 
**RetryAfterBySkill** | Pointer to **map[string]string** | RetryAfterBySkill records, per skill, a date before which that skill has nothing to do on this referral, and the skill&#39;s pick query skips the referral until then: the MPOPP funding skill&#39;s is the start of an AWS agreement that has not started yet, or a week on after one that is over. It holds back only that skill. | [optional] 
**SkillId** | Pointer to **string** | SkillID is the skill that produced the latest outcome. | [optional] 
**StatusCode** | Pointer to [**CosellAgentStatusCode**](CosellAgentStatusCode.md) | StatusCode is the outcome to show on the co-sell list and the referral. | [optional] 
**UpdatedAt** | Pointer to **time.Time** | UpdatedAt is when this state last changed. | [optional] 
**WorkedBySkill** | Pointer to **map[string]string** | WorkedBySkill records when each Partner Agent skill worked this partner co-sell, so a skill works it once and a later hand change sticks. The AI service writes it. | [optional] 

## Methods

### NewCosellAgentReferralState

`func NewCosellAgentReferralState() *CosellAgentReferralState`

NewCosellAgentReferralState instantiates a new CosellAgentReferralState object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCosellAgentReferralStateWithDefaults

`func NewCosellAgentReferralStateWithDefaults() *CosellAgentReferralState`

NewCosellAgentReferralStateWithDefaults instantiates a new CosellAgentReferralState object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApprovedAt

`func (o *CosellAgentReferralState) GetApprovedAt() time.Time`

GetApprovedAt returns the ApprovedAt field if non-nil, zero value otherwise.

### GetApprovedAtOk

`func (o *CosellAgentReferralState) GetApprovedAtOk() (*time.Time, bool)`

GetApprovedAtOk returns a tuple with the ApprovedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApprovedAt

`func (o *CosellAgentReferralState) SetApprovedAt(v time.Time)`

SetApprovedAt sets ApprovedAt field to given value.

### HasApprovedAt

`func (o *CosellAgentReferralState) HasApprovedAt() bool`

HasApprovedAt returns a boolean if a field has been set.

### GetApprovedBy

`func (o *CosellAgentReferralState) GetApprovedBy() string`

GetApprovedBy returns the ApprovedBy field if non-nil, zero value otherwise.

### GetApprovedByOk

`func (o *CosellAgentReferralState) GetApprovedByOk() (*string, bool)`

GetApprovedByOk returns a tuple with the ApprovedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApprovedBy

`func (o *CosellAgentReferralState) SetApprovedBy(v string)`

SetApprovedBy sets ApprovedBy field to given value.

### HasApprovedBy

`func (o *CosellAgentReferralState) HasApprovedBy() bool`

HasApprovedBy returns a boolean if a field has been set.

### GetAttemptsBySkill

`func (o *CosellAgentReferralState) GetAttemptsBySkill() map[string]int32`

GetAttemptsBySkill returns the AttemptsBySkill field if non-nil, zero value otherwise.

### GetAttemptsBySkillOk

`func (o *CosellAgentReferralState) GetAttemptsBySkillOk() (*map[string]int32, bool)`

GetAttemptsBySkillOk returns a tuple with the AttemptsBySkill field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttemptsBySkill

`func (o *CosellAgentReferralState) SetAttemptsBySkill(v map[string]int32)`

SetAttemptsBySkill sets AttemptsBySkill field to given value.

### HasAttemptsBySkill

`func (o *CosellAgentReferralState) HasAttemptsBySkill() bool`

HasAttemptsBySkill returns a boolean if a field has been set.

### GetAwsScoreBefore

`func (o *CosellAgentReferralState) GetAwsScoreBefore() int32`

GetAwsScoreBefore returns the AwsScoreBefore field if non-nil, zero value otherwise.

### GetAwsScoreBeforeOk

`func (o *CosellAgentReferralState) GetAwsScoreBeforeOk() (*int32, bool)`

GetAwsScoreBeforeOk returns a tuple with the AwsScoreBefore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsScoreBefore

`func (o *CosellAgentReferralState) SetAwsScoreBefore(v int32)`

SetAwsScoreBefore sets AwsScoreBefore field to given value.

### HasAwsScoreBefore

`func (o *CosellAgentReferralState) HasAwsScoreBefore() bool`

HasAwsScoreBefore returns a boolean if a field has been set.

### GetAwsScoreBeforeAt

`func (o *CosellAgentReferralState) GetAwsScoreBeforeAt() time.Time`

GetAwsScoreBeforeAt returns the AwsScoreBeforeAt field if non-nil, zero value otherwise.

### GetAwsScoreBeforeAtOk

`func (o *CosellAgentReferralState) GetAwsScoreBeforeAtOk() (*time.Time, bool)`

GetAwsScoreBeforeAtOk returns a tuple with the AwsScoreBeforeAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsScoreBeforeAt

`func (o *CosellAgentReferralState) SetAwsScoreBeforeAt(v time.Time)`

SetAwsScoreBeforeAt sets AwsScoreBeforeAt field to given value.

### HasAwsScoreBeforeAt

`func (o *CosellAgentReferralState) HasAwsScoreBeforeAt() bool`

HasAwsScoreBeforeAt returns a boolean if a field has been set.

### GetCosellMotionBefore

`func (o *CosellAgentReferralState) GetCosellMotionBefore() string`

GetCosellMotionBefore returns the CosellMotionBefore field if non-nil, zero value otherwise.

### GetCosellMotionBeforeOk

`func (o *CosellAgentReferralState) GetCosellMotionBeforeOk() (*string, bool)`

GetCosellMotionBeforeOk returns a tuple with the CosellMotionBefore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCosellMotionBefore

`func (o *CosellAgentReferralState) SetCosellMotionBefore(v string)`

SetCosellMotionBefore sets CosellMotionBefore field to given value.

### HasCosellMotionBefore

`func (o *CosellAgentReferralState) HasCosellMotionBefore() bool`

HasCosellMotionBefore returns a boolean if a field has been set.

### GetFundRequest

`func (o *CosellAgentReferralState) GetFundRequest() CosellAgentProposal`

GetFundRequest returns the FundRequest field if non-nil, zero value otherwise.

### GetFundRequestOk

`func (o *CosellAgentReferralState) GetFundRequestOk() (*CosellAgentProposal, bool)`

GetFundRequestOk returns a tuple with the FundRequest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFundRequest

`func (o *CosellAgentReferralState) SetFundRequest(v CosellAgentProposal)`

SetFundRequest sets FundRequest field to given value.

### HasFundRequest

`func (o *CosellAgentReferralState) HasFundRequest() bool`

HasFundRequest returns a boolean if a field has been set.

### GetLastClearedBySkill

`func (o *CosellAgentReferralState) GetLastClearedBySkill() map[string]string`

GetLastClearedBySkill returns the LastClearedBySkill field if non-nil, zero value otherwise.

### GetLastClearedBySkillOk

`func (o *CosellAgentReferralState) GetLastClearedBySkillOk() (*map[string]string, bool)`

GetLastClearedBySkillOk returns a tuple with the LastClearedBySkill field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastClearedBySkill

`func (o *CosellAgentReferralState) SetLastClearedBySkill(v map[string]string)`

SetLastClearedBySkill sets LastClearedBySkill field to given value.

### HasLastClearedBySkill

`func (o *CosellAgentReferralState) HasLastClearedBySkill() bool`

HasLastClearedBySkill returns a boolean if a field has been set.

### GetLastRejection

`func (o *CosellAgentReferralState) GetLastRejection() CosellAgentRejection`

GetLastRejection returns the LastRejection field if non-nil, zero value otherwise.

### GetLastRejectionOk

`func (o *CosellAgentReferralState) GetLastRejectionOk() (*CosellAgentRejection, bool)`

GetLastRejectionOk returns a tuple with the LastRejection field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastRejection

`func (o *CosellAgentReferralState) SetLastRejection(v CosellAgentRejection)`

SetLastRejection sets LastRejection field to given value.

### HasLastRejection

`func (o *CosellAgentReferralState) HasLastRejection() bool`

HasLastRejection returns a boolean if a field has been set.

### GetLastRejectionBySkill

`func (o *CosellAgentReferralState) GetLastRejectionBySkill() map[string]CosellAgentRejection`

GetLastRejectionBySkill returns the LastRejectionBySkill field if non-nil, zero value otherwise.

### GetLastRejectionBySkillOk

`func (o *CosellAgentReferralState) GetLastRejectionBySkillOk() (*map[string]CosellAgentRejection, bool)`

GetLastRejectionBySkillOk returns a tuple with the LastRejectionBySkill field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastRejectionBySkill

`func (o *CosellAgentReferralState) SetLastRejectionBySkill(v map[string]CosellAgentRejection)`

SetLastRejectionBySkill sets LastRejectionBySkill field to given value.

### HasLastRejectionBySkill

`func (o *CosellAgentReferralState) HasLastRejectionBySkill() bool`

HasLastRejectionBySkill returns a boolean if a field has been set.

### GetLastSkippedAt

`func (o *CosellAgentReferralState) GetLastSkippedAt() time.Time`

GetLastSkippedAt returns the LastSkippedAt field if non-nil, zero value otherwise.

### GetLastSkippedAtOk

`func (o *CosellAgentReferralState) GetLastSkippedAtOk() (*time.Time, bool)`

GetLastSkippedAtOk returns a tuple with the LastSkippedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSkippedAt

`func (o *CosellAgentReferralState) SetLastSkippedAt(v time.Time)`

SetLastSkippedAt sets LastSkippedAt field to given value.

### HasLastSkippedAt

`func (o *CosellAgentReferralState) HasLastSkippedAt() bool`

HasLastSkippedAt returns a boolean if a field has been set.

### GetLifecycle

`func (o *CosellAgentReferralState) GetLifecycle() CosellAgentLifecycle`

GetLifecycle returns the Lifecycle field if non-nil, zero value otherwise.

### GetLifecycleOk

`func (o *CosellAgentReferralState) GetLifecycleOk() (*CosellAgentLifecycle, bool)`

GetLifecycleOk returns a tuple with the Lifecycle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLifecycle

`func (o *CosellAgentReferralState) SetLifecycle(v CosellAgentLifecycle)`

SetLifecycle sets Lifecycle field to given value.

### HasLifecycle

`func (o *CosellAgentReferralState) HasLifecycle() bool`

HasLifecycle returns a boolean if a field has been set.

### GetNote

`func (o *CosellAgentReferralState) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *CosellAgentReferralState) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *CosellAgentReferralState) SetNote(v string)`

SetNote sets Note field to given value.

### HasNote

`func (o *CosellAgentReferralState) HasNote() bool`

HasNote returns a boolean if a field has been set.

### GetPrefillOwner

`func (o *CosellAgentReferralState) GetPrefillOwner() SugerCosellAgentOwner`

GetPrefillOwner returns the PrefillOwner field if non-nil, zero value otherwise.

### GetPrefillOwnerOk

`func (o *CosellAgentReferralState) GetPrefillOwnerOk() (*SugerCosellAgentOwner, bool)`

GetPrefillOwnerOk returns a tuple with the PrefillOwner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefillOwner

`func (o *CosellAgentReferralState) SetPrefillOwner(v SugerCosellAgentOwner)`

SetPrefillOwner sets PrefillOwner field to given value.

### HasPrefillOwner

`func (o *CosellAgentReferralState) HasPrefillOwner() bool`

HasPrefillOwner returns a boolean if a field has been set.

### GetProposal

`func (o *CosellAgentReferralState) GetProposal() CosellAgentProposal`

GetProposal returns the Proposal field if non-nil, zero value otherwise.

### GetProposalOk

`func (o *CosellAgentReferralState) GetProposalOk() (*CosellAgentProposal, bool)`

GetProposalOk returns a tuple with the Proposal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProposal

`func (o *CosellAgentReferralState) SetProposal(v CosellAgentProposal)`

SetProposal sets Proposal field to given value.

### HasProposal

`func (o *CosellAgentReferralState) HasProposal() bool`

HasProposal returns a boolean if a field has been set.

### GetReason

`func (o *CosellAgentReferralState) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *CosellAgentReferralState) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *CosellAgentReferralState) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *CosellAgentReferralState) HasReason() bool`

HasReason returns a boolean if a field has been set.

### GetRetryAfterBySkill

`func (o *CosellAgentReferralState) GetRetryAfterBySkill() map[string]string`

GetRetryAfterBySkill returns the RetryAfterBySkill field if non-nil, zero value otherwise.

### GetRetryAfterBySkillOk

`func (o *CosellAgentReferralState) GetRetryAfterBySkillOk() (*map[string]string, bool)`

GetRetryAfterBySkillOk returns a tuple with the RetryAfterBySkill field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRetryAfterBySkill

`func (o *CosellAgentReferralState) SetRetryAfterBySkill(v map[string]string)`

SetRetryAfterBySkill sets RetryAfterBySkill field to given value.

### HasRetryAfterBySkill

`func (o *CosellAgentReferralState) HasRetryAfterBySkill() bool`

HasRetryAfterBySkill returns a boolean if a field has been set.

### GetSkillId

`func (o *CosellAgentReferralState) GetSkillId() string`

GetSkillId returns the SkillId field if non-nil, zero value otherwise.

### GetSkillIdOk

`func (o *CosellAgentReferralState) GetSkillIdOk() (*string, bool)`

GetSkillIdOk returns a tuple with the SkillId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkillId

`func (o *CosellAgentReferralState) SetSkillId(v string)`

SetSkillId sets SkillId field to given value.

### HasSkillId

`func (o *CosellAgentReferralState) HasSkillId() bool`

HasSkillId returns a boolean if a field has been set.

### GetStatusCode

`func (o *CosellAgentReferralState) GetStatusCode() CosellAgentStatusCode`

GetStatusCode returns the StatusCode field if non-nil, zero value otherwise.

### GetStatusCodeOk

`func (o *CosellAgentReferralState) GetStatusCodeOk() (*CosellAgentStatusCode, bool)`

GetStatusCodeOk returns a tuple with the StatusCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusCode

`func (o *CosellAgentReferralState) SetStatusCode(v CosellAgentStatusCode)`

SetStatusCode sets StatusCode field to given value.

### HasStatusCode

`func (o *CosellAgentReferralState) HasStatusCode() bool`

HasStatusCode returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *CosellAgentReferralState) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *CosellAgentReferralState) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *CosellAgentReferralState) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *CosellAgentReferralState) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetWorkedBySkill

`func (o *CosellAgentReferralState) GetWorkedBySkill() map[string]string`

GetWorkedBySkill returns the WorkedBySkill field if non-nil, zero value otherwise.

### GetWorkedBySkillOk

`func (o *CosellAgentReferralState) GetWorkedBySkillOk() (*map[string]string, bool)`

GetWorkedBySkillOk returns a tuple with the WorkedBySkill field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkedBySkill

`func (o *CosellAgentReferralState) SetWorkedBySkill(v map[string]string)`

SetWorkedBySkill sets WorkedBySkill field to given value.

### HasWorkedBySkill

`func (o *CosellAgentReferralState) HasWorkedBySkill() bool`

HasWorkedBySkill returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


