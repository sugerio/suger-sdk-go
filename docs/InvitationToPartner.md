# InvitationToPartner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AssistanceRequestCode** | Pointer to **string** |  | [optional] 
**Details** | Pointer to [**MicrosoftPartnerReferralDetail**](MicrosoftPartnerReferralDetail.md) |  | [optional] 
**Notes** | Pointer to **string** |  | [optional] 
**OrganizationId** | Pointer to **string** |  | [optional] 
**OrganizationName** | Pointer to **string** |  | [optional] 
**Team** | Pointer to [**[]MicrosoftPartnerReferralPerson**](MicrosoftPartnerReferralPerson.md) |  | [optional] 

## Methods

### NewInvitationToPartner

`func NewInvitationToPartner() *InvitationToPartner`

NewInvitationToPartner instantiates a new InvitationToPartner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInvitationToPartnerWithDefaults

`func NewInvitationToPartnerWithDefaults() *InvitationToPartner`

NewInvitationToPartnerWithDefaults instantiates a new InvitationToPartner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAssistanceRequestCode

`func (o *InvitationToPartner) GetAssistanceRequestCode() string`

GetAssistanceRequestCode returns the AssistanceRequestCode field if non-nil, zero value otherwise.

### GetAssistanceRequestCodeOk

`func (o *InvitationToPartner) GetAssistanceRequestCodeOk() (*string, bool)`

GetAssistanceRequestCodeOk returns a tuple with the AssistanceRequestCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssistanceRequestCode

`func (o *InvitationToPartner) SetAssistanceRequestCode(v string)`

SetAssistanceRequestCode sets AssistanceRequestCode field to given value.

### HasAssistanceRequestCode

`func (o *InvitationToPartner) HasAssistanceRequestCode() bool`

HasAssistanceRequestCode returns a boolean if a field has been set.

### GetDetails

`func (o *InvitationToPartner) GetDetails() MicrosoftPartnerReferralDetail`

GetDetails returns the Details field if non-nil, zero value otherwise.

### GetDetailsOk

`func (o *InvitationToPartner) GetDetailsOk() (*MicrosoftPartnerReferralDetail, bool)`

GetDetailsOk returns a tuple with the Details field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDetails

`func (o *InvitationToPartner) SetDetails(v MicrosoftPartnerReferralDetail)`

SetDetails sets Details field to given value.

### HasDetails

`func (o *InvitationToPartner) HasDetails() bool`

HasDetails returns a boolean if a field has been set.

### GetNotes

`func (o *InvitationToPartner) GetNotes() string`

GetNotes returns the Notes field if non-nil, zero value otherwise.

### GetNotesOk

`func (o *InvitationToPartner) GetNotesOk() (*string, bool)`

GetNotesOk returns a tuple with the Notes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotes

`func (o *InvitationToPartner) SetNotes(v string)`

SetNotes sets Notes field to given value.

### HasNotes

`func (o *InvitationToPartner) HasNotes() bool`

HasNotes returns a boolean if a field has been set.

### GetOrganizationId

`func (o *InvitationToPartner) GetOrganizationId() string`

GetOrganizationId returns the OrganizationId field if non-nil, zero value otherwise.

### GetOrganizationIdOk

`func (o *InvitationToPartner) GetOrganizationIdOk() (*string, bool)`

GetOrganizationIdOk returns a tuple with the OrganizationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationId

`func (o *InvitationToPartner) SetOrganizationId(v string)`

SetOrganizationId sets OrganizationId field to given value.

### HasOrganizationId

`func (o *InvitationToPartner) HasOrganizationId() bool`

HasOrganizationId returns a boolean if a field has been set.

### GetOrganizationName

`func (o *InvitationToPartner) GetOrganizationName() string`

GetOrganizationName returns the OrganizationName field if non-nil, zero value otherwise.

### GetOrganizationNameOk

`func (o *InvitationToPartner) GetOrganizationNameOk() (*string, bool)`

GetOrganizationNameOk returns a tuple with the OrganizationName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationName

`func (o *InvitationToPartner) SetOrganizationName(v string)`

SetOrganizationName sets OrganizationName field to given value.

### HasOrganizationName

`func (o *InvitationToPartner) HasOrganizationName() bool`

HasOrganizationName returns a boolean if a field has been set.

### GetTeam

`func (o *InvitationToPartner) GetTeam() []MicrosoftPartnerReferralPerson`

GetTeam returns the Team field if non-nil, zero value otherwise.

### GetTeamOk

`func (o *InvitationToPartner) GetTeamOk() (*[]MicrosoftPartnerReferralPerson, bool)`

GetTeamOk returns a tuple with the Team field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeam

`func (o *InvitationToPartner) SetTeam(v []MicrosoftPartnerReferralPerson)`

SetTeam sets Team field to given value.

### HasTeam

`func (o *InvitationToPartner) HasTeam() bool`

HasTeam returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


