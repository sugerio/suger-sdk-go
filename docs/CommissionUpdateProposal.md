# CommissionUpdateProposal

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AutoApprovalDeadline** | Pointer to **time.Time** | AutoApprovalDeadline is when the proposal auto-approves if neither party acts: clawback expiry when a clawback window is set, else SubmittedAt + 30d. Computed at propose time; enforced by the auto-approval cron. | [optional] 
**PriorState** | Pointer to [**StructsCommissionLifecycleState**](StructsCommissionLifecycleState.md) | PriorState is the state the lifecycle was in when the proposal was made and the state it reverts to on approve/reject/auto-approve. Always PENDING or APPROVED. Carried forward unchanged when a proposal supersedes another. | [optional] 
**ProposalId** | Pointer to **string** | ProposalID is a server-generated UUID, stable across a supersession chain&#39;s history entries so the audit trail can reference which proposal an entry belongs to. | [optional] 
**ProposedTerms** | Pointer to [**SugerRevenueShareTerms**](SugerRevenueShareTerms.md) | ProposedTerms is the full requested terms object. Required. | [optional] 
**Reason** | Pointer to **string** | Reason is the Seller&#39;s required justification (1-500 chars). | [optional] 
**SubmittedAt** | Pointer to **time.Time** |  | [optional] 
**SubmittedByOrgId** | Pointer to **string** |  | [optional] 
**SubmittedByUserId** | Pointer to **string** | SubmittedBy* capture the proposing Seller user + org, server-stamped from auth (never client-supplied), snapshotted at propose time. | [optional] 
**SubmittedByUserName** | Pointer to **string** |  | [optional] 

## Methods

### NewCommissionUpdateProposal

`func NewCommissionUpdateProposal() *CommissionUpdateProposal`

NewCommissionUpdateProposal instantiates a new CommissionUpdateProposal object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCommissionUpdateProposalWithDefaults

`func NewCommissionUpdateProposalWithDefaults() *CommissionUpdateProposal`

NewCommissionUpdateProposalWithDefaults instantiates a new CommissionUpdateProposal object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAutoApprovalDeadline

`func (o *CommissionUpdateProposal) GetAutoApprovalDeadline() time.Time`

GetAutoApprovalDeadline returns the AutoApprovalDeadline field if non-nil, zero value otherwise.

### GetAutoApprovalDeadlineOk

`func (o *CommissionUpdateProposal) GetAutoApprovalDeadlineOk() (*time.Time, bool)`

GetAutoApprovalDeadlineOk returns a tuple with the AutoApprovalDeadline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoApprovalDeadline

`func (o *CommissionUpdateProposal) SetAutoApprovalDeadline(v time.Time)`

SetAutoApprovalDeadline sets AutoApprovalDeadline field to given value.

### HasAutoApprovalDeadline

`func (o *CommissionUpdateProposal) HasAutoApprovalDeadline() bool`

HasAutoApprovalDeadline returns a boolean if a field has been set.

### GetPriorState

`func (o *CommissionUpdateProposal) GetPriorState() StructsCommissionLifecycleState`

GetPriorState returns the PriorState field if non-nil, zero value otherwise.

### GetPriorStateOk

`func (o *CommissionUpdateProposal) GetPriorStateOk() (*StructsCommissionLifecycleState, bool)`

GetPriorStateOk returns a tuple with the PriorState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriorState

`func (o *CommissionUpdateProposal) SetPriorState(v StructsCommissionLifecycleState)`

SetPriorState sets PriorState field to given value.

### HasPriorState

`func (o *CommissionUpdateProposal) HasPriorState() bool`

HasPriorState returns a boolean if a field has been set.

### GetProposalId

`func (o *CommissionUpdateProposal) GetProposalId() string`

GetProposalId returns the ProposalId field if non-nil, zero value otherwise.

### GetProposalIdOk

`func (o *CommissionUpdateProposal) GetProposalIdOk() (*string, bool)`

GetProposalIdOk returns a tuple with the ProposalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProposalId

`func (o *CommissionUpdateProposal) SetProposalId(v string)`

SetProposalId sets ProposalId field to given value.

### HasProposalId

`func (o *CommissionUpdateProposal) HasProposalId() bool`

HasProposalId returns a boolean if a field has been set.

### GetProposedTerms

`func (o *CommissionUpdateProposal) GetProposedTerms() SugerRevenueShareTerms`

GetProposedTerms returns the ProposedTerms field if non-nil, zero value otherwise.

### GetProposedTermsOk

`func (o *CommissionUpdateProposal) GetProposedTermsOk() (*SugerRevenueShareTerms, bool)`

GetProposedTermsOk returns a tuple with the ProposedTerms field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProposedTerms

`func (o *CommissionUpdateProposal) SetProposedTerms(v SugerRevenueShareTerms)`

SetProposedTerms sets ProposedTerms field to given value.

### HasProposedTerms

`func (o *CommissionUpdateProposal) HasProposedTerms() bool`

HasProposedTerms returns a boolean if a field has been set.

### GetReason

`func (o *CommissionUpdateProposal) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *CommissionUpdateProposal) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *CommissionUpdateProposal) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *CommissionUpdateProposal) HasReason() bool`

HasReason returns a boolean if a field has been set.

### GetSubmittedAt

`func (o *CommissionUpdateProposal) GetSubmittedAt() time.Time`

GetSubmittedAt returns the SubmittedAt field if non-nil, zero value otherwise.

### GetSubmittedAtOk

`func (o *CommissionUpdateProposal) GetSubmittedAtOk() (*time.Time, bool)`

GetSubmittedAtOk returns a tuple with the SubmittedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmittedAt

`func (o *CommissionUpdateProposal) SetSubmittedAt(v time.Time)`

SetSubmittedAt sets SubmittedAt field to given value.

### HasSubmittedAt

`func (o *CommissionUpdateProposal) HasSubmittedAt() bool`

HasSubmittedAt returns a boolean if a field has been set.

### GetSubmittedByOrgId

`func (o *CommissionUpdateProposal) GetSubmittedByOrgId() string`

GetSubmittedByOrgId returns the SubmittedByOrgId field if non-nil, zero value otherwise.

### GetSubmittedByOrgIdOk

`func (o *CommissionUpdateProposal) GetSubmittedByOrgIdOk() (*string, bool)`

GetSubmittedByOrgIdOk returns a tuple with the SubmittedByOrgId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmittedByOrgId

`func (o *CommissionUpdateProposal) SetSubmittedByOrgId(v string)`

SetSubmittedByOrgId sets SubmittedByOrgId field to given value.

### HasSubmittedByOrgId

`func (o *CommissionUpdateProposal) HasSubmittedByOrgId() bool`

HasSubmittedByOrgId returns a boolean if a field has been set.

### GetSubmittedByUserId

`func (o *CommissionUpdateProposal) GetSubmittedByUserId() string`

GetSubmittedByUserId returns the SubmittedByUserId field if non-nil, zero value otherwise.

### GetSubmittedByUserIdOk

`func (o *CommissionUpdateProposal) GetSubmittedByUserIdOk() (*string, bool)`

GetSubmittedByUserIdOk returns a tuple with the SubmittedByUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmittedByUserId

`func (o *CommissionUpdateProposal) SetSubmittedByUserId(v string)`

SetSubmittedByUserId sets SubmittedByUserId field to given value.

### HasSubmittedByUserId

`func (o *CommissionUpdateProposal) HasSubmittedByUserId() bool`

HasSubmittedByUserId returns a boolean if a field has been set.

### GetSubmittedByUserName

`func (o *CommissionUpdateProposal) GetSubmittedByUserName() string`

GetSubmittedByUserName returns the SubmittedByUserName field if non-nil, zero value otherwise.

### GetSubmittedByUserNameOk

`func (o *CommissionUpdateProposal) GetSubmittedByUserNameOk() (*string, bool)`

GetSubmittedByUserNameOk returns a tuple with the SubmittedByUserName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmittedByUserName

`func (o *CommissionUpdateProposal) SetSubmittedByUserName(v string)`

SetSubmittedByUserName sets SubmittedByUserName field to given value.

### HasSubmittedByUserName

`func (o *CommissionUpdateProposal) HasSubmittedByUserName() bool`

HasSubmittedByUserName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


