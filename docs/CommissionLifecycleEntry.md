# CommissionLifecycleEntry

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ActedByOrgId** | Pointer to **string** | ActedByOrgID is the org the actor acted on behalf of. Empty for system. Frontend uses entry.actedByOrgId &#x3D;&#x3D;&#x3D; viewerOrgId to render \&quot;You\&quot; vs the counterparty&#39;s org name. | [optional] 
**ActedByUserId** | Pointer to **string** | ActedByUserID is the Suger user ID that took the action. Empty for system actions (initialize, auto_confirm, revert). | [optional] 
**ActedByUserName** | Pointer to **string** | ActedByUserName is the actor&#39;s display name resolved from auth at action time — a frozen snapshot, not a live lookup. UI renders the literal \&quot;Auto-confirmed\&quot; when this is empty on a system action. | [optional] 
**Action** | Pointer to [**StructsCommissionLifecycleAction**](StructsCommissionLifecycleAction.md) | Action that produced this transition. Identifies the actor&#39;s role: approve / mark_payment_sent / claw_back ⇒ Payer. confirm_receipt / reject_payment        ⇒ Payee. initialize / auto_confirm / revert       ⇒ system (no actor IDs). | [optional] 
**Note** | Pointer to **string** | Note carries per-transition metadata — free-form so future state types can carry their own metadata without a schema change.   On mark_payment_sent: REQUIRED — Payment Reference Number.   On reject_payment:    REQUIRED — rejection reason.   On claw_back:         OPTIONAL — clawback reason.   On confirm_receipt:   OPTIONAL — partner notes.   On other actions:     unused; should be empty. | [optional] 
**State** | Pointer to [**StructsCommissionLifecycleState**](StructsCommissionLifecycleState.md) | State is the state AFTER this transition. The previous state is the preceding entry&#39;s State (or empty for History[0]). | [optional] 
**Timestamp** | Pointer to **time.Time** | Timestamp is the transition time, server-stamped. Client values are ignored. | [optional] 

## Methods

### NewCommissionLifecycleEntry

`func NewCommissionLifecycleEntry() *CommissionLifecycleEntry`

NewCommissionLifecycleEntry instantiates a new CommissionLifecycleEntry object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCommissionLifecycleEntryWithDefaults

`func NewCommissionLifecycleEntryWithDefaults() *CommissionLifecycleEntry`

NewCommissionLifecycleEntryWithDefaults instantiates a new CommissionLifecycleEntry object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetActedByOrgId

`func (o *CommissionLifecycleEntry) GetActedByOrgId() string`

GetActedByOrgId returns the ActedByOrgId field if non-nil, zero value otherwise.

### GetActedByOrgIdOk

`func (o *CommissionLifecycleEntry) GetActedByOrgIdOk() (*string, bool)`

GetActedByOrgIdOk returns a tuple with the ActedByOrgId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActedByOrgId

`func (o *CommissionLifecycleEntry) SetActedByOrgId(v string)`

SetActedByOrgId sets ActedByOrgId field to given value.

### HasActedByOrgId

`func (o *CommissionLifecycleEntry) HasActedByOrgId() bool`

HasActedByOrgId returns a boolean if a field has been set.

### GetActedByUserId

`func (o *CommissionLifecycleEntry) GetActedByUserId() string`

GetActedByUserId returns the ActedByUserId field if non-nil, zero value otherwise.

### GetActedByUserIdOk

`func (o *CommissionLifecycleEntry) GetActedByUserIdOk() (*string, bool)`

GetActedByUserIdOk returns a tuple with the ActedByUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActedByUserId

`func (o *CommissionLifecycleEntry) SetActedByUserId(v string)`

SetActedByUserId sets ActedByUserId field to given value.

### HasActedByUserId

`func (o *CommissionLifecycleEntry) HasActedByUserId() bool`

HasActedByUserId returns a boolean if a field has been set.

### GetActedByUserName

`func (o *CommissionLifecycleEntry) GetActedByUserName() string`

GetActedByUserName returns the ActedByUserName field if non-nil, zero value otherwise.

### GetActedByUserNameOk

`func (o *CommissionLifecycleEntry) GetActedByUserNameOk() (*string, bool)`

GetActedByUserNameOk returns a tuple with the ActedByUserName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActedByUserName

`func (o *CommissionLifecycleEntry) SetActedByUserName(v string)`

SetActedByUserName sets ActedByUserName field to given value.

### HasActedByUserName

`func (o *CommissionLifecycleEntry) HasActedByUserName() bool`

HasActedByUserName returns a boolean if a field has been set.

### GetAction

`func (o *CommissionLifecycleEntry) GetAction() StructsCommissionLifecycleAction`

GetAction returns the Action field if non-nil, zero value otherwise.

### GetActionOk

`func (o *CommissionLifecycleEntry) GetActionOk() (*StructsCommissionLifecycleAction, bool)`

GetActionOk returns a tuple with the Action field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAction

`func (o *CommissionLifecycleEntry) SetAction(v StructsCommissionLifecycleAction)`

SetAction sets Action field to given value.

### HasAction

`func (o *CommissionLifecycleEntry) HasAction() bool`

HasAction returns a boolean if a field has been set.

### GetNote

`func (o *CommissionLifecycleEntry) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *CommissionLifecycleEntry) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *CommissionLifecycleEntry) SetNote(v string)`

SetNote sets Note field to given value.

### HasNote

`func (o *CommissionLifecycleEntry) HasNote() bool`

HasNote returns a boolean if a field has been set.

### GetState

`func (o *CommissionLifecycleEntry) GetState() StructsCommissionLifecycleState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *CommissionLifecycleEntry) GetStateOk() (*StructsCommissionLifecycleState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *CommissionLifecycleEntry) SetState(v StructsCommissionLifecycleState)`

SetState sets State field to given value.

### HasState

`func (o *CommissionLifecycleEntry) HasState() bool`

HasState returns a boolean if a field has been set.

### GetTimestamp

`func (o *CommissionLifecycleEntry) GetTimestamp() time.Time`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *CommissionLifecycleEntry) GetTimestampOk() (*time.Time, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *CommissionLifecycleEntry) SetTimestamp(v time.Time)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *CommissionLifecycleEntry) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


