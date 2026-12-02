# ProposeCosellReferralUpdateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AutoSubmit** | Pointer to **bool** | AutoSubmit files a fund-request right away instead of waiting for a person. Set only by Suger&#39;s own Co-sell Agent in Auto mode; ignored without runId. | [optional] 
**BlockedFields** | Pointer to **map[string]string** | BlockedFields maps a field&#39;s path to why it was left unchanged, e.g. {\&quot;LifeCycle.TargetCloseDate\&quot;: \&quot;no close date in the Salesforce opportunity or the calls\&quot;}. UPDATE_PROPOSED only. | [optional] 
**Changes** | Pointer to [**TypesAceOpportunityV2**](TypesAceOpportunityV2.md) |  | [optional] 
**FieldSources** | Pointer to **map[string]string** | FieldSources maps a changed field&#39;s path (e.g. \&quot;LifeCycle.TargetCloseDate\&quot;) to where its value came from, as a seller would recognise it (e.g. \&quot;Salesforce opportunity, Close Date\&quot;). Required for every date the proposal changes (LifeCycle.TargetCloseDate, SoftwareRevenue.EffectiveDate, SoftwareRevenue.ExpirationDate): a date no source names exactly is left unchanged and listed in BlockedFields instead. UPDATE_PROPOSED only. | [optional] 
**FundRequest** | Pointer to [**CosellAgentFundRequest**](CosellAgentFundRequest.md) |  | [optional] 
**Kind** | Pointer to [**CosellAgentProposalKind**](CosellAgentProposalKind.md) |  | [optional] 
**PredictedScore** | Pointer to **int32** | PredictedScore is the predicted AWS quality score after the change, when checked. | [optional] 
**Reason** | Pointer to **string** | Reason is the specifics, shown next to the outcome. Required unless StatusCode is UPDATE_PROPOSED. | [optional] 
**RunBy** | Pointer to **string** | RunBy names the person the agent run acts for (who started it, or who turned nightly runs on). Set by Suger&#39;s own Co-sell Agent; recorded as the approver of an AutoSubmit fund-request. | [optional] 
**RunId** | Pointer to **string** | RunID names the agent run that made the proposal. Set by Suger&#39;s own agent; a proposal made in the co-sell chat has none and is recorded as \&quot;chat\&quot;. | [optional] 
**SkillId** | **string** | SkillID is the skill that made the proposal. | 
**Sources** | Pointer to **[]string** | Sources name where each fact came from. | [optional] 
**StatusCode** | [**CosellAgentStatusCode**](CosellAgentStatusCode.md) | StatusCode is UPDATE_PROPOSED for a change, or the outcome when there is nothing to change (NEEDS_NEXT_STEP, NEEDS_CONTACT, NEEDS_ADDRESS, NEEDS_OTHER, DUPLICATE_FOUND, BLOCKED_SENSITIVE, BLOCKED_PAYLOAD). | 

## Methods

### NewProposeCosellReferralUpdateRequest

`func NewProposeCosellReferralUpdateRequest(skillId string, statusCode CosellAgentStatusCode, ) *ProposeCosellReferralUpdateRequest`

NewProposeCosellReferralUpdateRequest instantiates a new ProposeCosellReferralUpdateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProposeCosellReferralUpdateRequestWithDefaults

`func NewProposeCosellReferralUpdateRequestWithDefaults() *ProposeCosellReferralUpdateRequest`

NewProposeCosellReferralUpdateRequestWithDefaults instantiates a new ProposeCosellReferralUpdateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAutoSubmit

`func (o *ProposeCosellReferralUpdateRequest) GetAutoSubmit() bool`

GetAutoSubmit returns the AutoSubmit field if non-nil, zero value otherwise.

### GetAutoSubmitOk

`func (o *ProposeCosellReferralUpdateRequest) GetAutoSubmitOk() (*bool, bool)`

GetAutoSubmitOk returns a tuple with the AutoSubmit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoSubmit

`func (o *ProposeCosellReferralUpdateRequest) SetAutoSubmit(v bool)`

SetAutoSubmit sets AutoSubmit field to given value.

### HasAutoSubmit

`func (o *ProposeCosellReferralUpdateRequest) HasAutoSubmit() bool`

HasAutoSubmit returns a boolean if a field has been set.

### GetBlockedFields

`func (o *ProposeCosellReferralUpdateRequest) GetBlockedFields() map[string]string`

GetBlockedFields returns the BlockedFields field if non-nil, zero value otherwise.

### GetBlockedFieldsOk

`func (o *ProposeCosellReferralUpdateRequest) GetBlockedFieldsOk() (*map[string]string, bool)`

GetBlockedFieldsOk returns a tuple with the BlockedFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlockedFields

`func (o *ProposeCosellReferralUpdateRequest) SetBlockedFields(v map[string]string)`

SetBlockedFields sets BlockedFields field to given value.

### HasBlockedFields

`func (o *ProposeCosellReferralUpdateRequest) HasBlockedFields() bool`

HasBlockedFields returns a boolean if a field has been set.

### GetChanges

`func (o *ProposeCosellReferralUpdateRequest) GetChanges() TypesAceOpportunityV2`

GetChanges returns the Changes field if non-nil, zero value otherwise.

### GetChangesOk

`func (o *ProposeCosellReferralUpdateRequest) GetChangesOk() (*TypesAceOpportunityV2, bool)`

GetChangesOk returns a tuple with the Changes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChanges

`func (o *ProposeCosellReferralUpdateRequest) SetChanges(v TypesAceOpportunityV2)`

SetChanges sets Changes field to given value.

### HasChanges

`func (o *ProposeCosellReferralUpdateRequest) HasChanges() bool`

HasChanges returns a boolean if a field has been set.

### GetFieldSources

`func (o *ProposeCosellReferralUpdateRequest) GetFieldSources() map[string]string`

GetFieldSources returns the FieldSources field if non-nil, zero value otherwise.

### GetFieldSourcesOk

`func (o *ProposeCosellReferralUpdateRequest) GetFieldSourcesOk() (*map[string]string, bool)`

GetFieldSourcesOk returns a tuple with the FieldSources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFieldSources

`func (o *ProposeCosellReferralUpdateRequest) SetFieldSources(v map[string]string)`

SetFieldSources sets FieldSources field to given value.

### HasFieldSources

`func (o *ProposeCosellReferralUpdateRequest) HasFieldSources() bool`

HasFieldSources returns a boolean if a field has been set.

### GetFundRequest

`func (o *ProposeCosellReferralUpdateRequest) GetFundRequest() CosellAgentFundRequest`

GetFundRequest returns the FundRequest field if non-nil, zero value otherwise.

### GetFundRequestOk

`func (o *ProposeCosellReferralUpdateRequest) GetFundRequestOk() (*CosellAgentFundRequest, bool)`

GetFundRequestOk returns a tuple with the FundRequest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFundRequest

`func (o *ProposeCosellReferralUpdateRequest) SetFundRequest(v CosellAgentFundRequest)`

SetFundRequest sets FundRequest field to given value.

### HasFundRequest

`func (o *ProposeCosellReferralUpdateRequest) HasFundRequest() bool`

HasFundRequest returns a boolean if a field has been set.

### GetKind

`func (o *ProposeCosellReferralUpdateRequest) GetKind() CosellAgentProposalKind`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *ProposeCosellReferralUpdateRequest) GetKindOk() (*CosellAgentProposalKind, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *ProposeCosellReferralUpdateRequest) SetKind(v CosellAgentProposalKind)`

SetKind sets Kind field to given value.

### HasKind

`func (o *ProposeCosellReferralUpdateRequest) HasKind() bool`

HasKind returns a boolean if a field has been set.

### GetPredictedScore

`func (o *ProposeCosellReferralUpdateRequest) GetPredictedScore() int32`

GetPredictedScore returns the PredictedScore field if non-nil, zero value otherwise.

### GetPredictedScoreOk

`func (o *ProposeCosellReferralUpdateRequest) GetPredictedScoreOk() (*int32, bool)`

GetPredictedScoreOk returns a tuple with the PredictedScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPredictedScore

`func (o *ProposeCosellReferralUpdateRequest) SetPredictedScore(v int32)`

SetPredictedScore sets PredictedScore field to given value.

### HasPredictedScore

`func (o *ProposeCosellReferralUpdateRequest) HasPredictedScore() bool`

HasPredictedScore returns a boolean if a field has been set.

### GetReason

`func (o *ProposeCosellReferralUpdateRequest) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *ProposeCosellReferralUpdateRequest) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *ProposeCosellReferralUpdateRequest) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *ProposeCosellReferralUpdateRequest) HasReason() bool`

HasReason returns a boolean if a field has been set.

### GetRunBy

`func (o *ProposeCosellReferralUpdateRequest) GetRunBy() string`

GetRunBy returns the RunBy field if non-nil, zero value otherwise.

### GetRunByOk

`func (o *ProposeCosellReferralUpdateRequest) GetRunByOk() (*string, bool)`

GetRunByOk returns a tuple with the RunBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRunBy

`func (o *ProposeCosellReferralUpdateRequest) SetRunBy(v string)`

SetRunBy sets RunBy field to given value.

### HasRunBy

`func (o *ProposeCosellReferralUpdateRequest) HasRunBy() bool`

HasRunBy returns a boolean if a field has been set.

### GetRunId

`func (o *ProposeCosellReferralUpdateRequest) GetRunId() string`

GetRunId returns the RunId field if non-nil, zero value otherwise.

### GetRunIdOk

`func (o *ProposeCosellReferralUpdateRequest) GetRunIdOk() (*string, bool)`

GetRunIdOk returns a tuple with the RunId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRunId

`func (o *ProposeCosellReferralUpdateRequest) SetRunId(v string)`

SetRunId sets RunId field to given value.

### HasRunId

`func (o *ProposeCosellReferralUpdateRequest) HasRunId() bool`

HasRunId returns a boolean if a field has been set.

### GetSkillId

`func (o *ProposeCosellReferralUpdateRequest) GetSkillId() string`

GetSkillId returns the SkillId field if non-nil, zero value otherwise.

### GetSkillIdOk

`func (o *ProposeCosellReferralUpdateRequest) GetSkillIdOk() (*string, bool)`

GetSkillIdOk returns a tuple with the SkillId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkillId

`func (o *ProposeCosellReferralUpdateRequest) SetSkillId(v string)`

SetSkillId sets SkillId field to given value.


### GetSources

`func (o *ProposeCosellReferralUpdateRequest) GetSources() []string`

GetSources returns the Sources field if non-nil, zero value otherwise.

### GetSourcesOk

`func (o *ProposeCosellReferralUpdateRequest) GetSourcesOk() (*[]string, bool)`

GetSourcesOk returns a tuple with the Sources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSources

`func (o *ProposeCosellReferralUpdateRequest) SetSources(v []string)`

SetSources sets Sources field to given value.

### HasSources

`func (o *ProposeCosellReferralUpdateRequest) HasSources() bool`

HasSources returns a boolean if a field has been set.

### GetStatusCode

`func (o *ProposeCosellReferralUpdateRequest) GetStatusCode() CosellAgentStatusCode`

GetStatusCode returns the StatusCode field if non-nil, zero value otherwise.

### GetStatusCodeOk

`func (o *ProposeCosellReferralUpdateRequest) GetStatusCodeOk() (*CosellAgentStatusCode, bool)`

GetStatusCodeOk returns a tuple with the StatusCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusCode

`func (o *ProposeCosellReferralUpdateRequest) SetStatusCode(v CosellAgentStatusCode)`

SetStatusCode sets StatusCode field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


