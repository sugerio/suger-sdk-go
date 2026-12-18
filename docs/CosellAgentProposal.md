# CosellAgentProposal

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BlockedFields** | Pointer to **map[string]string** | BlockedFields maps a field&#39;s path to why the agent left it unchanged, e.g. a close date no source names (\&quot;no date in Salesforce or calls\&quot;). | [optional] 
**Changes** | Pointer to **map[string]map[string]interface{}** | Changes are the ACE opportunity fields to change, shaped like the info.aceOpportunityV2 part of a merge&#x3D;true update body. referral-update only. | [optional] 
**Facts** | Pointer to [**[]SugerCosellAgentFact**](SugerCosellAgentFact.md) | Facts are what a Partner Agent proposal rests on, each with its source. | [optional] 
**FieldSources** | Pointer to **map[string]string** | FieldSources maps a changed field&#39;s path (e.g. \&quot;LifeCycle.TargetCloseDate\&quot;) to where its value came from (e.g. \&quot;Salesforce opportunity, Close Date\&quot;). Every changed date has one. | [optional] 
**FundRequest** | Pointer to [**CosellAgentFundRequest**](CosellAgentFundRequest.md) |  | [optional] 
**Kind** | Pointer to [**CosellAgentProposalKind**](CosellAgentProposalKind.md) |  | [optional] 
**Line** | Pointer to **string** | Line is the skill&#39;s routing line or rule a Partner Agent proposal quotes, word for word. | [optional] 
**Owner** | Pointer to [**SugerCosellAgentOwner**](SugerCosellAgentOwner.md) | Owner is the internal owner a Partner Agent owner-change proposal (Rep assignment) names. | [optional] 
**PredictedScore** | Pointer to **int32** | PredictedScore is the predicted AWS quality score after the change, when checked. | [optional] 
**ProposedAt** | **time.Time** |  | 
**RunId** | Pointer to **string** | RunID is the Partner Agent run that made the proposal. | [optional] 
**SalesforceOpportunityId** | Pointer to **string** | SalesforceOpportunityID is the opportunity a Partner Agent registration proposal (AutoShare) registers. | [optional] 
**SkillId** | Pointer to **string** | SkillID is the skill that made this proposal. partnerOps.skillId names the skill of the latest outcome, which a later NEEDS_ outcome from another skill replaces while this proposal waits. | [optional] 
**Sources** | Pointer to **[]string** | Sources name where each fact came from (e.g. \&quot;Gong call on Sep 19\&quot;). | [optional] 

## Methods

### NewCosellAgentProposal

`func NewCosellAgentProposal(proposedAt time.Time, ) *CosellAgentProposal`

NewCosellAgentProposal instantiates a new CosellAgentProposal object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCosellAgentProposalWithDefaults

`func NewCosellAgentProposalWithDefaults() *CosellAgentProposal`

NewCosellAgentProposalWithDefaults instantiates a new CosellAgentProposal object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBlockedFields

`func (o *CosellAgentProposal) GetBlockedFields() map[string]string`

GetBlockedFields returns the BlockedFields field if non-nil, zero value otherwise.

### GetBlockedFieldsOk

`func (o *CosellAgentProposal) GetBlockedFieldsOk() (*map[string]string, bool)`

GetBlockedFieldsOk returns a tuple with the BlockedFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlockedFields

`func (o *CosellAgentProposal) SetBlockedFields(v map[string]string)`

SetBlockedFields sets BlockedFields field to given value.

### HasBlockedFields

`func (o *CosellAgentProposal) HasBlockedFields() bool`

HasBlockedFields returns a boolean if a field has been set.

### GetChanges

`func (o *CosellAgentProposal) GetChanges() map[string]map[string]interface{}`

GetChanges returns the Changes field if non-nil, zero value otherwise.

### GetChangesOk

`func (o *CosellAgentProposal) GetChangesOk() (*map[string]map[string]interface{}, bool)`

GetChangesOk returns a tuple with the Changes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChanges

`func (o *CosellAgentProposal) SetChanges(v map[string]map[string]interface{})`

SetChanges sets Changes field to given value.

### HasChanges

`func (o *CosellAgentProposal) HasChanges() bool`

HasChanges returns a boolean if a field has been set.

### GetFacts

`func (o *CosellAgentProposal) GetFacts() []SugerCosellAgentFact`

GetFacts returns the Facts field if non-nil, zero value otherwise.

### GetFactsOk

`func (o *CosellAgentProposal) GetFactsOk() (*[]SugerCosellAgentFact, bool)`

GetFactsOk returns a tuple with the Facts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFacts

`func (o *CosellAgentProposal) SetFacts(v []SugerCosellAgentFact)`

SetFacts sets Facts field to given value.

### HasFacts

`func (o *CosellAgentProposal) HasFacts() bool`

HasFacts returns a boolean if a field has been set.

### GetFieldSources

`func (o *CosellAgentProposal) GetFieldSources() map[string]string`

GetFieldSources returns the FieldSources field if non-nil, zero value otherwise.

### GetFieldSourcesOk

`func (o *CosellAgentProposal) GetFieldSourcesOk() (*map[string]string, bool)`

GetFieldSourcesOk returns a tuple with the FieldSources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFieldSources

`func (o *CosellAgentProposal) SetFieldSources(v map[string]string)`

SetFieldSources sets FieldSources field to given value.

### HasFieldSources

`func (o *CosellAgentProposal) HasFieldSources() bool`

HasFieldSources returns a boolean if a field has been set.

### GetFundRequest

`func (o *CosellAgentProposal) GetFundRequest() CosellAgentFundRequest`

GetFundRequest returns the FundRequest field if non-nil, zero value otherwise.

### GetFundRequestOk

`func (o *CosellAgentProposal) GetFundRequestOk() (*CosellAgentFundRequest, bool)`

GetFundRequestOk returns a tuple with the FundRequest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFundRequest

`func (o *CosellAgentProposal) SetFundRequest(v CosellAgentFundRequest)`

SetFundRequest sets FundRequest field to given value.

### HasFundRequest

`func (o *CosellAgentProposal) HasFundRequest() bool`

HasFundRequest returns a boolean if a field has been set.

### GetKind

`func (o *CosellAgentProposal) GetKind() CosellAgentProposalKind`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *CosellAgentProposal) GetKindOk() (*CosellAgentProposalKind, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *CosellAgentProposal) SetKind(v CosellAgentProposalKind)`

SetKind sets Kind field to given value.

### HasKind

`func (o *CosellAgentProposal) HasKind() bool`

HasKind returns a boolean if a field has been set.

### GetLine

`func (o *CosellAgentProposal) GetLine() string`

GetLine returns the Line field if non-nil, zero value otherwise.

### GetLineOk

`func (o *CosellAgentProposal) GetLineOk() (*string, bool)`

GetLineOk returns a tuple with the Line field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLine

`func (o *CosellAgentProposal) SetLine(v string)`

SetLine sets Line field to given value.

### HasLine

`func (o *CosellAgentProposal) HasLine() bool`

HasLine returns a boolean if a field has been set.

### GetOwner

`func (o *CosellAgentProposal) GetOwner() SugerCosellAgentOwner`

GetOwner returns the Owner field if non-nil, zero value otherwise.

### GetOwnerOk

`func (o *CosellAgentProposal) GetOwnerOk() (*SugerCosellAgentOwner, bool)`

GetOwnerOk returns a tuple with the Owner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwner

`func (o *CosellAgentProposal) SetOwner(v SugerCosellAgentOwner)`

SetOwner sets Owner field to given value.

### HasOwner

`func (o *CosellAgentProposal) HasOwner() bool`

HasOwner returns a boolean if a field has been set.

### GetPredictedScore

`func (o *CosellAgentProposal) GetPredictedScore() int32`

GetPredictedScore returns the PredictedScore field if non-nil, zero value otherwise.

### GetPredictedScoreOk

`func (o *CosellAgentProposal) GetPredictedScoreOk() (*int32, bool)`

GetPredictedScoreOk returns a tuple with the PredictedScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPredictedScore

`func (o *CosellAgentProposal) SetPredictedScore(v int32)`

SetPredictedScore sets PredictedScore field to given value.

### HasPredictedScore

`func (o *CosellAgentProposal) HasPredictedScore() bool`

HasPredictedScore returns a boolean if a field has been set.

### GetProposedAt

`func (o *CosellAgentProposal) GetProposedAt() time.Time`

GetProposedAt returns the ProposedAt field if non-nil, zero value otherwise.

### GetProposedAtOk

`func (o *CosellAgentProposal) GetProposedAtOk() (*time.Time, bool)`

GetProposedAtOk returns a tuple with the ProposedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProposedAt

`func (o *CosellAgentProposal) SetProposedAt(v time.Time)`

SetProposedAt sets ProposedAt field to given value.


### GetRunId

`func (o *CosellAgentProposal) GetRunId() string`

GetRunId returns the RunId field if non-nil, zero value otherwise.

### GetRunIdOk

`func (o *CosellAgentProposal) GetRunIdOk() (*string, bool)`

GetRunIdOk returns a tuple with the RunId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRunId

`func (o *CosellAgentProposal) SetRunId(v string)`

SetRunId sets RunId field to given value.

### HasRunId

`func (o *CosellAgentProposal) HasRunId() bool`

HasRunId returns a boolean if a field has been set.

### GetSalesforceOpportunityId

`func (o *CosellAgentProposal) GetSalesforceOpportunityId() string`

GetSalesforceOpportunityId returns the SalesforceOpportunityId field if non-nil, zero value otherwise.

### GetSalesforceOpportunityIdOk

`func (o *CosellAgentProposal) GetSalesforceOpportunityIdOk() (*string, bool)`

GetSalesforceOpportunityIdOk returns a tuple with the SalesforceOpportunityId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesforceOpportunityId

`func (o *CosellAgentProposal) SetSalesforceOpportunityId(v string)`

SetSalesforceOpportunityId sets SalesforceOpportunityId field to given value.

### HasSalesforceOpportunityId

`func (o *CosellAgentProposal) HasSalesforceOpportunityId() bool`

HasSalesforceOpportunityId returns a boolean if a field has been set.

### GetSkillId

`func (o *CosellAgentProposal) GetSkillId() string`

GetSkillId returns the SkillId field if non-nil, zero value otherwise.

### GetSkillIdOk

`func (o *CosellAgentProposal) GetSkillIdOk() (*string, bool)`

GetSkillIdOk returns a tuple with the SkillId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkillId

`func (o *CosellAgentProposal) SetSkillId(v string)`

SetSkillId sets SkillId field to given value.

### HasSkillId

`func (o *CosellAgentProposal) HasSkillId() bool`

HasSkillId returns a boolean if a field has been set.

### GetSources

`func (o *CosellAgentProposal) GetSources() []string`

GetSources returns the Sources field if non-nil, zero value otherwise.

### GetSourcesOk

`func (o *CosellAgentProposal) GetSourcesOk() (*[]string, bool)`

GetSourcesOk returns a tuple with the Sources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSources

`func (o *CosellAgentProposal) SetSources(v []string)`

SetSources sets Sources field to given value.

### HasSources

`func (o *CosellAgentProposal) HasSources() bool`

HasSources returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


