# SugerCoSellPartnerInput

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AttributionRole** | Pointer to [**StructsSugerAttributionRole**](StructsSugerAttributionRole.md) | AttributionRole is this partner&#39;s role on the deal: \&quot;sourced\&quot; / \&quot;influenced\&quot; / \&quot;transacted\&quot; or a custom non-empty string. | [optional] 
**NextSteps** | Pointer to **string** | NextSteps is the immediate next actions for THIS partner. Omit it and this partner&#39;s copy is created with no next steps. | [optional] 
**NotesForPartner** | Pointer to **string** | NotesForPartner is free-form collaboration notes for THIS partner. Omit it and this partner&#39;s copy is created with no notes; notes written for one partner are never copied onto another&#39;s. | [optional] 
**PartnerNeeds** | Pointer to **[]string** | PartnerNeeds is what the originating party needs from THIS partner (\&quot;What I need from partner\&quot;), captured per-partner. Omit it and this partner&#39;s copy is created with no needs — the value is never inherited from another partner&#39;s copy or from a deal-level default. | [optional] 
**PartnerTeam** | Pointer to [**[]SugerTeamMember**](SugerTeamMember.md) | PartnerTeam is the people at THIS partner on the co-sell, in order: PartnerTeam[0] receives it. They are seated as the partner copy&#39;s Team and added to the sender&#39;s contacts when the co-sell is accepted. Each is in the sender&#39;s contacts for the partner, is the partnership&#39;s partner champion, or is a valid company address outside the sender&#39;s own domain. With recipientMode CONTACT and no PartnerTeam, the partnership&#39;s partner champion receives it. | [optional] 
**PartnershipId** | Pointer to **string** | PartnershipID is the PRM partnership id for this partner. Must be a seller-side partnership owned by the caller&#39;s org. | [optional] 
**RecipientMode** | Pointer to [**SugerPartnerRecipientMode**](SugerPartnerRecipientMode.md) |  | [optional] 
**RevenueShareTerms** | Pointer to [**SugerRevenueShareTerms**](SugerRevenueShareTerms.md) | RevenueShareTerms are this partner&#39;s own commission terms. | [optional] 
**ShowDealValueToPartner** | Pointer to **bool** | ShowDealValueToPartner controls deal-value visibility on this partner&#39;s copy. nil defaults to visible. | [optional] 

## Methods

### NewSugerCoSellPartnerInput

`func NewSugerCoSellPartnerInput() *SugerCoSellPartnerInput`

NewSugerCoSellPartnerInput instantiates a new SugerCoSellPartnerInput object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSugerCoSellPartnerInputWithDefaults

`func NewSugerCoSellPartnerInputWithDefaults() *SugerCoSellPartnerInput`

NewSugerCoSellPartnerInputWithDefaults instantiates a new SugerCoSellPartnerInput object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributionRole

`func (o *SugerCoSellPartnerInput) GetAttributionRole() StructsSugerAttributionRole`

GetAttributionRole returns the AttributionRole field if non-nil, zero value otherwise.

### GetAttributionRoleOk

`func (o *SugerCoSellPartnerInput) GetAttributionRoleOk() (*StructsSugerAttributionRole, bool)`

GetAttributionRoleOk returns a tuple with the AttributionRole field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributionRole

`func (o *SugerCoSellPartnerInput) SetAttributionRole(v StructsSugerAttributionRole)`

SetAttributionRole sets AttributionRole field to given value.

### HasAttributionRole

`func (o *SugerCoSellPartnerInput) HasAttributionRole() bool`

HasAttributionRole returns a boolean if a field has been set.

### GetNextSteps

`func (o *SugerCoSellPartnerInput) GetNextSteps() string`

GetNextSteps returns the NextSteps field if non-nil, zero value otherwise.

### GetNextStepsOk

`func (o *SugerCoSellPartnerInput) GetNextStepsOk() (*string, bool)`

GetNextStepsOk returns a tuple with the NextSteps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextSteps

`func (o *SugerCoSellPartnerInput) SetNextSteps(v string)`

SetNextSteps sets NextSteps field to given value.

### HasNextSteps

`func (o *SugerCoSellPartnerInput) HasNextSteps() bool`

HasNextSteps returns a boolean if a field has been set.

### GetNotesForPartner

`func (o *SugerCoSellPartnerInput) GetNotesForPartner() string`

GetNotesForPartner returns the NotesForPartner field if non-nil, zero value otherwise.

### GetNotesForPartnerOk

`func (o *SugerCoSellPartnerInput) GetNotesForPartnerOk() (*string, bool)`

GetNotesForPartnerOk returns a tuple with the NotesForPartner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotesForPartner

`func (o *SugerCoSellPartnerInput) SetNotesForPartner(v string)`

SetNotesForPartner sets NotesForPartner field to given value.

### HasNotesForPartner

`func (o *SugerCoSellPartnerInput) HasNotesForPartner() bool`

HasNotesForPartner returns a boolean if a field has been set.

### GetPartnerNeeds

`func (o *SugerCoSellPartnerInput) GetPartnerNeeds() []string`

GetPartnerNeeds returns the PartnerNeeds field if non-nil, zero value otherwise.

### GetPartnerNeedsOk

`func (o *SugerCoSellPartnerInput) GetPartnerNeedsOk() (*[]string, bool)`

GetPartnerNeedsOk returns a tuple with the PartnerNeeds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerNeeds

`func (o *SugerCoSellPartnerInput) SetPartnerNeeds(v []string)`

SetPartnerNeeds sets PartnerNeeds field to given value.

### HasPartnerNeeds

`func (o *SugerCoSellPartnerInput) HasPartnerNeeds() bool`

HasPartnerNeeds returns a boolean if a field has been set.

### GetPartnerTeam

`func (o *SugerCoSellPartnerInput) GetPartnerTeam() []SugerTeamMember`

GetPartnerTeam returns the PartnerTeam field if non-nil, zero value otherwise.

### GetPartnerTeamOk

`func (o *SugerCoSellPartnerInput) GetPartnerTeamOk() (*[]SugerTeamMember, bool)`

GetPartnerTeamOk returns a tuple with the PartnerTeam field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerTeam

`func (o *SugerCoSellPartnerInput) SetPartnerTeam(v []SugerTeamMember)`

SetPartnerTeam sets PartnerTeam field to given value.

### HasPartnerTeam

`func (o *SugerCoSellPartnerInput) HasPartnerTeam() bool`

HasPartnerTeam returns a boolean if a field has been set.

### GetPartnershipId

`func (o *SugerCoSellPartnerInput) GetPartnershipId() string`

GetPartnershipId returns the PartnershipId field if non-nil, zero value otherwise.

### GetPartnershipIdOk

`func (o *SugerCoSellPartnerInput) GetPartnershipIdOk() (*string, bool)`

GetPartnershipIdOk returns a tuple with the PartnershipId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnershipId

`func (o *SugerCoSellPartnerInput) SetPartnershipId(v string)`

SetPartnershipId sets PartnershipId field to given value.

### HasPartnershipId

`func (o *SugerCoSellPartnerInput) HasPartnershipId() bool`

HasPartnershipId returns a boolean if a field has been set.

### GetRecipientMode

`func (o *SugerCoSellPartnerInput) GetRecipientMode() SugerPartnerRecipientMode`

GetRecipientMode returns the RecipientMode field if non-nil, zero value otherwise.

### GetRecipientModeOk

`func (o *SugerCoSellPartnerInput) GetRecipientModeOk() (*SugerPartnerRecipientMode, bool)`

GetRecipientModeOk returns a tuple with the RecipientMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecipientMode

`func (o *SugerCoSellPartnerInput) SetRecipientMode(v SugerPartnerRecipientMode)`

SetRecipientMode sets RecipientMode field to given value.

### HasRecipientMode

`func (o *SugerCoSellPartnerInput) HasRecipientMode() bool`

HasRecipientMode returns a boolean if a field has been set.

### GetRevenueShareTerms

`func (o *SugerCoSellPartnerInput) GetRevenueShareTerms() SugerRevenueShareTerms`

GetRevenueShareTerms returns the RevenueShareTerms field if non-nil, zero value otherwise.

### GetRevenueShareTermsOk

`func (o *SugerCoSellPartnerInput) GetRevenueShareTermsOk() (*SugerRevenueShareTerms, bool)`

GetRevenueShareTermsOk returns a tuple with the RevenueShareTerms field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevenueShareTerms

`func (o *SugerCoSellPartnerInput) SetRevenueShareTerms(v SugerRevenueShareTerms)`

SetRevenueShareTerms sets RevenueShareTerms field to given value.

### HasRevenueShareTerms

`func (o *SugerCoSellPartnerInput) HasRevenueShareTerms() bool`

HasRevenueShareTerms returns a boolean if a field has been set.

### GetShowDealValueToPartner

`func (o *SugerCoSellPartnerInput) GetShowDealValueToPartner() bool`

GetShowDealValueToPartner returns the ShowDealValueToPartner field if non-nil, zero value otherwise.

### GetShowDealValueToPartnerOk

`func (o *SugerCoSellPartnerInput) GetShowDealValueToPartnerOk() (*bool, bool)`

GetShowDealValueToPartnerOk returns a tuple with the ShowDealValueToPartner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowDealValueToPartner

`func (o *SugerCoSellPartnerInput) SetShowDealValueToPartner(v bool)`

SetShowDealValueToPartner sets ShowDealValueToPartner field to given value.

### HasShowDealValueToPartner

`func (o *SugerCoSellPartnerInput) HasShowDealValueToPartner() bool`

HasShowDealValueToPartner returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


