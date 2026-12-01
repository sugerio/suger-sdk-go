# CommissionLifecycle

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Amount** | Pointer to **float32** | Amount is the canonical commission the Payee earns, computed ONCE at initialization (PENDING) from the Revenue Share terms + Deal Value at Won. Frozen thereafter — later edits to terms or deal value do not recompute. This is what the Partner reads on the dashboard so the showDealValue toggle never gates them out of seeing their own pay. | [optional] 
**Currency** | Pointer to **string** | Currency is the ISO-4217 currency for Amount. | [optional] 
**History** | Pointer to [**[]CommissionLifecycleEntry**](CommissionLifecycleEntry.md) | History is the append-only audit trail. Server-authoritative — clients never write to this field. | [optional] 
**Note** | Pointer to **string** | Note is REQUEST-ONLY. See top-of-block comment for the protocol. Persisted shape always has Note empty at the parent level. | [optional] 
**ProposedUpdate** | Pointer to [**CommissionUpdateProposal**](CommissionUpdateProposal.md) | ProposedUpdate is the Seller&#39;s pending post-Won terms change awaiting Payee approval (PE-11057). Non-nil iff State &#x3D;&#x3D; PENDING_UPDATE_APPROVAL. Set by propose_update, cleared by approve/reject/auto-approve. Server-authoritative. | [optional] 
**RequestActorOrgId** | Pointer to **string** |  | [optional] 
**RequestActorUserId** | Pointer to **string** | RequestActorUserID / RequestActorUserName / RequestActorOrgID are REQUEST-ONLY companions to Note. The HTTP route handler resolves the caller&#39;s identity from the auth context and stamps these BEFORE calling UpdateReferral. The validator copies them onto each new history entry it builds (excluding system-only revert entries), then the handler clears them before persisting. Persisted read responses NEVER carry non-empty values for these fields.  This mirrors the request-only Note pattern rather than introducing a context-based user helper (which the codebase doesn&#39;t have today). | [optional] 
**RequestActorUserName** | Pointer to **string** |  | [optional] 
**State** | Pointer to [**StructsCommissionLifecycleState**](StructsCommissionLifecycleState.md) | State is the active state. See top-of-block comment for rationale. | [optional] 

## Methods

### NewCommissionLifecycle

`func NewCommissionLifecycle() *CommissionLifecycle`

NewCommissionLifecycle instantiates a new CommissionLifecycle object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCommissionLifecycleWithDefaults

`func NewCommissionLifecycleWithDefaults() *CommissionLifecycle`

NewCommissionLifecycleWithDefaults instantiates a new CommissionLifecycle object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAmount

`func (o *CommissionLifecycle) GetAmount() float32`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *CommissionLifecycle) GetAmountOk() (*float32, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *CommissionLifecycle) SetAmount(v float32)`

SetAmount sets Amount field to given value.

### HasAmount

`func (o *CommissionLifecycle) HasAmount() bool`

HasAmount returns a boolean if a field has been set.

### GetCurrency

`func (o *CommissionLifecycle) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *CommissionLifecycle) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *CommissionLifecycle) SetCurrency(v string)`

SetCurrency sets Currency field to given value.

### HasCurrency

`func (o *CommissionLifecycle) HasCurrency() bool`

HasCurrency returns a boolean if a field has been set.

### GetHistory

`func (o *CommissionLifecycle) GetHistory() []CommissionLifecycleEntry`

GetHistory returns the History field if non-nil, zero value otherwise.

### GetHistoryOk

`func (o *CommissionLifecycle) GetHistoryOk() (*[]CommissionLifecycleEntry, bool)`

GetHistoryOk returns a tuple with the History field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHistory

`func (o *CommissionLifecycle) SetHistory(v []CommissionLifecycleEntry)`

SetHistory sets History field to given value.

### HasHistory

`func (o *CommissionLifecycle) HasHistory() bool`

HasHistory returns a boolean if a field has been set.

### GetNote

`func (o *CommissionLifecycle) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *CommissionLifecycle) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *CommissionLifecycle) SetNote(v string)`

SetNote sets Note field to given value.

### HasNote

`func (o *CommissionLifecycle) HasNote() bool`

HasNote returns a boolean if a field has been set.

### GetProposedUpdate

`func (o *CommissionLifecycle) GetProposedUpdate() CommissionUpdateProposal`

GetProposedUpdate returns the ProposedUpdate field if non-nil, zero value otherwise.

### GetProposedUpdateOk

`func (o *CommissionLifecycle) GetProposedUpdateOk() (*CommissionUpdateProposal, bool)`

GetProposedUpdateOk returns a tuple with the ProposedUpdate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProposedUpdate

`func (o *CommissionLifecycle) SetProposedUpdate(v CommissionUpdateProposal)`

SetProposedUpdate sets ProposedUpdate field to given value.

### HasProposedUpdate

`func (o *CommissionLifecycle) HasProposedUpdate() bool`

HasProposedUpdate returns a boolean if a field has been set.

### GetRequestActorOrgId

`func (o *CommissionLifecycle) GetRequestActorOrgId() string`

GetRequestActorOrgId returns the RequestActorOrgId field if non-nil, zero value otherwise.

### GetRequestActorOrgIdOk

`func (o *CommissionLifecycle) GetRequestActorOrgIdOk() (*string, bool)`

GetRequestActorOrgIdOk returns a tuple with the RequestActorOrgId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestActorOrgId

`func (o *CommissionLifecycle) SetRequestActorOrgId(v string)`

SetRequestActorOrgId sets RequestActorOrgId field to given value.

### HasRequestActorOrgId

`func (o *CommissionLifecycle) HasRequestActorOrgId() bool`

HasRequestActorOrgId returns a boolean if a field has been set.

### GetRequestActorUserId

`func (o *CommissionLifecycle) GetRequestActorUserId() string`

GetRequestActorUserId returns the RequestActorUserId field if non-nil, zero value otherwise.

### GetRequestActorUserIdOk

`func (o *CommissionLifecycle) GetRequestActorUserIdOk() (*string, bool)`

GetRequestActorUserIdOk returns a tuple with the RequestActorUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestActorUserId

`func (o *CommissionLifecycle) SetRequestActorUserId(v string)`

SetRequestActorUserId sets RequestActorUserId field to given value.

### HasRequestActorUserId

`func (o *CommissionLifecycle) HasRequestActorUserId() bool`

HasRequestActorUserId returns a boolean if a field has been set.

### GetRequestActorUserName

`func (o *CommissionLifecycle) GetRequestActorUserName() string`

GetRequestActorUserName returns the RequestActorUserName field if non-nil, zero value otherwise.

### GetRequestActorUserNameOk

`func (o *CommissionLifecycle) GetRequestActorUserNameOk() (*string, bool)`

GetRequestActorUserNameOk returns a tuple with the RequestActorUserName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestActorUserName

`func (o *CommissionLifecycle) SetRequestActorUserName(v string)`

SetRequestActorUserName sets RequestActorUserName field to given value.

### HasRequestActorUserName

`func (o *CommissionLifecycle) HasRequestActorUserName() bool`

HasRequestActorUserName returns a boolean if a field has been set.

### GetState

`func (o *CommissionLifecycle) GetState() StructsCommissionLifecycleState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *CommissionLifecycle) GetStateOk() (*StructsCommissionLifecycleState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *CommissionLifecycle) SetState(v StructsCommissionLifecycleState)`

SetState sets State field to given value.

### HasState

`func (o *CommissionLifecycle) HasState() bool`

HasState returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


