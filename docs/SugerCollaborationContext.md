# SugerCollaborationContext

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DealRole** | Pointer to [**StructsSugerDealRole**](StructsSugerDealRole.md) | DealRole here is the COUNTERPARTY&#39;s role on this copy — the inverse of SugerOpportunity.DealRole on the same row. Stored so each copy carries its own self-contained view of the engagement; not the source of truth for \&quot;my role\&quot; (that lives on the outer SugerOpportunity.DealRole). | [optional] 
**InvitedBy** | Pointer to [**SugerInvitedByInfo**](SugerInvitedByInfo.md) | InvitedBy is the originating party that invited the partner. | [optional] 
**Notes** | Pointer to **string** | Notes are free-form notes from the originating party to the partner. | [optional] 
**PartnerNeeds** | Pointer to **[]string** | PartnerNeeds enumerates what the originating party needs from the partner. | [optional] 

## Methods

### NewSugerCollaborationContext

`func NewSugerCollaborationContext() *SugerCollaborationContext`

NewSugerCollaborationContext instantiates a new SugerCollaborationContext object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSugerCollaborationContextWithDefaults

`func NewSugerCollaborationContextWithDefaults() *SugerCollaborationContext`

NewSugerCollaborationContextWithDefaults instantiates a new SugerCollaborationContext object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDealRole

`func (o *SugerCollaborationContext) GetDealRole() StructsSugerDealRole`

GetDealRole returns the DealRole field if non-nil, zero value otherwise.

### GetDealRoleOk

`func (o *SugerCollaborationContext) GetDealRoleOk() (*StructsSugerDealRole, bool)`

GetDealRoleOk returns a tuple with the DealRole field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDealRole

`func (o *SugerCollaborationContext) SetDealRole(v StructsSugerDealRole)`

SetDealRole sets DealRole field to given value.

### HasDealRole

`func (o *SugerCollaborationContext) HasDealRole() bool`

HasDealRole returns a boolean if a field has been set.

### GetInvitedBy

`func (o *SugerCollaborationContext) GetInvitedBy() SugerInvitedByInfo`

GetInvitedBy returns the InvitedBy field if non-nil, zero value otherwise.

### GetInvitedByOk

`func (o *SugerCollaborationContext) GetInvitedByOk() (*SugerInvitedByInfo, bool)`

GetInvitedByOk returns a tuple with the InvitedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvitedBy

`func (o *SugerCollaborationContext) SetInvitedBy(v SugerInvitedByInfo)`

SetInvitedBy sets InvitedBy field to given value.

### HasInvitedBy

`func (o *SugerCollaborationContext) HasInvitedBy() bool`

HasInvitedBy returns a boolean if a field has been set.

### GetNotes

`func (o *SugerCollaborationContext) GetNotes() string`

GetNotes returns the Notes field if non-nil, zero value otherwise.

### GetNotesOk

`func (o *SugerCollaborationContext) GetNotesOk() (*string, bool)`

GetNotesOk returns a tuple with the Notes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotes

`func (o *SugerCollaborationContext) SetNotes(v string)`

SetNotes sets Notes field to given value.

### HasNotes

`func (o *SugerCollaborationContext) HasNotes() bool`

HasNotes returns a boolean if a field has been set.

### GetPartnerNeeds

`func (o *SugerCollaborationContext) GetPartnerNeeds() []string`

GetPartnerNeeds returns the PartnerNeeds field if non-nil, zero value otherwise.

### GetPartnerNeedsOk

`func (o *SugerCollaborationContext) GetPartnerNeedsOk() (*[]string, bool)`

GetPartnerNeedsOk returns a tuple with the PartnerNeeds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerNeeds

`func (o *SugerCollaborationContext) SetPartnerNeeds(v []string)`

SetPartnerNeeds sets PartnerNeeds field to given value.

### HasPartnerNeeds

`func (o *SugerCollaborationContext) HasPartnerNeeds() bool`

HasPartnerNeeds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


