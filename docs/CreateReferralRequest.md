# CreateReferralRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to **map[string]interface{}** |  | [optional] 
**CallToAction** | Pointer to **string** |  | [optional] 
**CampaignId** | Pointer to **string** |  | [optional] 
**Consent** | Pointer to [**MicrosoftPartnerReferralConsent**](MicrosoftPartnerReferralConsent.md) |  | [optional] 
**Contract** | Pointer to [**MicrosoftPartnerReferralContract**](MicrosoftPartnerReferralContract.md) | Contract fields from deal registration, populated by field mapping. NOT sent to Microsoft API directly (MicrosoftPartnerReferral has no Contract field, so this is dropped during PrepareReferralRequests conversion). | [optional] 
**CustomerProfile** | Pointer to [**MicrosoftPartnerReferralProfile**](MicrosoftPartnerReferralProfile.md) |  | [optional] 
**DealType** | Pointer to [**DealType**](DealType.md) |  | [optional] 
**Details** | Pointer to [**MicrosoftPartnerReferralDetail**](MicrosoftPartnerReferralDetail.md) |  | [optional] 
**EngagementId** | Pointer to **string** |  | [optional] 
**ExpirationDateTime** | Pointer to **string** |  | [optional] 
**ExternalReferenceId** | Pointer to **string** |  | [optional] 
**Invitations** | Pointer to [**[]InvitationToPartner**](InvitationToPartner.md) | Additional properties from Suger, used to generate connected referrals Details and Team are mandatory for non-msft invitations | [optional] 
**InviteContext** | Pointer to [**MicrosoftPartnerReferralInviteContext**](MicrosoftPartnerReferralInviteContext.md) |  | [optional] 
**MpnId** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**OrganizationId** | Pointer to **string** |  | [optional] 
**OrganizationName** | Pointer to **string** |  | [optional] 
**Qualification** | Pointer to [**MicrosoftPartnerReferralQualification**](MicrosoftPartnerReferralQualification.md) |  | [optional] 
**Status** | Pointer to [**MicrosoftPartnerReferralStatus**](MicrosoftPartnerReferralStatus.md) |  | [optional] 
**StatusReason** | Pointer to **string** |  | [optional] 
**Substatus** | Pointer to [**MicrosoftPartnerReferralSubStatus**](MicrosoftPartnerReferralSubStatus.md) |  | [optional] 
**Target** | Pointer to [**[]MicrosoftPartnerReferralTarget**](MicrosoftPartnerReferralTarget.md) |  | [optional] 
**Team** | Pointer to [**[]MicrosoftPartnerReferralPerson**](MicrosoftPartnerReferralPerson.md) |  | [optional] 
**Type** | Pointer to [**MicrosoftPartnerReferralType**](MicrosoftPartnerReferralType.md) |  | [optional] 

## Methods

### NewCreateReferralRequest

`func NewCreateReferralRequest() *CreateReferralRequest`

NewCreateReferralRequest instantiates a new CreateReferralRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateReferralRequestWithDefaults

`func NewCreateReferralRequestWithDefaults() *CreateReferralRequest`

NewCreateReferralRequestWithDefaults instantiates a new CreateReferralRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CreateReferralRequest) GetAttributes() map[string]interface{}`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CreateReferralRequest) GetAttributesOk() (*map[string]interface{}, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CreateReferralRequest) SetAttributes(v map[string]interface{})`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *CreateReferralRequest) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetCallToAction

`func (o *CreateReferralRequest) GetCallToAction() string`

GetCallToAction returns the CallToAction field if non-nil, zero value otherwise.

### GetCallToActionOk

`func (o *CreateReferralRequest) GetCallToActionOk() (*string, bool)`

GetCallToActionOk returns a tuple with the CallToAction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallToAction

`func (o *CreateReferralRequest) SetCallToAction(v string)`

SetCallToAction sets CallToAction field to given value.

### HasCallToAction

`func (o *CreateReferralRequest) HasCallToAction() bool`

HasCallToAction returns a boolean if a field has been set.

### GetCampaignId

`func (o *CreateReferralRequest) GetCampaignId() string`

GetCampaignId returns the CampaignId field if non-nil, zero value otherwise.

### GetCampaignIdOk

`func (o *CreateReferralRequest) GetCampaignIdOk() (*string, bool)`

GetCampaignIdOk returns a tuple with the CampaignId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCampaignId

`func (o *CreateReferralRequest) SetCampaignId(v string)`

SetCampaignId sets CampaignId field to given value.

### HasCampaignId

`func (o *CreateReferralRequest) HasCampaignId() bool`

HasCampaignId returns a boolean if a field has been set.

### GetConsent

`func (o *CreateReferralRequest) GetConsent() MicrosoftPartnerReferralConsent`

GetConsent returns the Consent field if non-nil, zero value otherwise.

### GetConsentOk

`func (o *CreateReferralRequest) GetConsentOk() (*MicrosoftPartnerReferralConsent, bool)`

GetConsentOk returns a tuple with the Consent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsent

`func (o *CreateReferralRequest) SetConsent(v MicrosoftPartnerReferralConsent)`

SetConsent sets Consent field to given value.

### HasConsent

`func (o *CreateReferralRequest) HasConsent() bool`

HasConsent returns a boolean if a field has been set.

### GetContract

`func (o *CreateReferralRequest) GetContract() MicrosoftPartnerReferralContract`

GetContract returns the Contract field if non-nil, zero value otherwise.

### GetContractOk

`func (o *CreateReferralRequest) GetContractOk() (*MicrosoftPartnerReferralContract, bool)`

GetContractOk returns a tuple with the Contract field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContract

`func (o *CreateReferralRequest) SetContract(v MicrosoftPartnerReferralContract)`

SetContract sets Contract field to given value.

### HasContract

`func (o *CreateReferralRequest) HasContract() bool`

HasContract returns a boolean if a field has been set.

### GetCustomerProfile

`func (o *CreateReferralRequest) GetCustomerProfile() MicrosoftPartnerReferralProfile`

GetCustomerProfile returns the CustomerProfile field if non-nil, zero value otherwise.

### GetCustomerProfileOk

`func (o *CreateReferralRequest) GetCustomerProfileOk() (*MicrosoftPartnerReferralProfile, bool)`

GetCustomerProfileOk returns a tuple with the CustomerProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerProfile

`func (o *CreateReferralRequest) SetCustomerProfile(v MicrosoftPartnerReferralProfile)`

SetCustomerProfile sets CustomerProfile field to given value.

### HasCustomerProfile

`func (o *CreateReferralRequest) HasCustomerProfile() bool`

HasCustomerProfile returns a boolean if a field has been set.

### GetDealType

`func (o *CreateReferralRequest) GetDealType() DealType`

GetDealType returns the DealType field if non-nil, zero value otherwise.

### GetDealTypeOk

`func (o *CreateReferralRequest) GetDealTypeOk() (*DealType, bool)`

GetDealTypeOk returns a tuple with the DealType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDealType

`func (o *CreateReferralRequest) SetDealType(v DealType)`

SetDealType sets DealType field to given value.

### HasDealType

`func (o *CreateReferralRequest) HasDealType() bool`

HasDealType returns a boolean if a field has been set.

### GetDetails

`func (o *CreateReferralRequest) GetDetails() MicrosoftPartnerReferralDetail`

GetDetails returns the Details field if non-nil, zero value otherwise.

### GetDetailsOk

`func (o *CreateReferralRequest) GetDetailsOk() (*MicrosoftPartnerReferralDetail, bool)`

GetDetailsOk returns a tuple with the Details field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDetails

`func (o *CreateReferralRequest) SetDetails(v MicrosoftPartnerReferralDetail)`

SetDetails sets Details field to given value.

### HasDetails

`func (o *CreateReferralRequest) HasDetails() bool`

HasDetails returns a boolean if a field has been set.

### GetEngagementId

`func (o *CreateReferralRequest) GetEngagementId() string`

GetEngagementId returns the EngagementId field if non-nil, zero value otherwise.

### GetEngagementIdOk

`func (o *CreateReferralRequest) GetEngagementIdOk() (*string, bool)`

GetEngagementIdOk returns a tuple with the EngagementId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEngagementId

`func (o *CreateReferralRequest) SetEngagementId(v string)`

SetEngagementId sets EngagementId field to given value.

### HasEngagementId

`func (o *CreateReferralRequest) HasEngagementId() bool`

HasEngagementId returns a boolean if a field has been set.

### GetExpirationDateTime

`func (o *CreateReferralRequest) GetExpirationDateTime() string`

GetExpirationDateTime returns the ExpirationDateTime field if non-nil, zero value otherwise.

### GetExpirationDateTimeOk

`func (o *CreateReferralRequest) GetExpirationDateTimeOk() (*string, bool)`

GetExpirationDateTimeOk returns a tuple with the ExpirationDateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpirationDateTime

`func (o *CreateReferralRequest) SetExpirationDateTime(v string)`

SetExpirationDateTime sets ExpirationDateTime field to given value.

### HasExpirationDateTime

`func (o *CreateReferralRequest) HasExpirationDateTime() bool`

HasExpirationDateTime returns a boolean if a field has been set.

### GetExternalReferenceId

`func (o *CreateReferralRequest) GetExternalReferenceId() string`

GetExternalReferenceId returns the ExternalReferenceId field if non-nil, zero value otherwise.

### GetExternalReferenceIdOk

`func (o *CreateReferralRequest) GetExternalReferenceIdOk() (*string, bool)`

GetExternalReferenceIdOk returns a tuple with the ExternalReferenceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalReferenceId

`func (o *CreateReferralRequest) SetExternalReferenceId(v string)`

SetExternalReferenceId sets ExternalReferenceId field to given value.

### HasExternalReferenceId

`func (o *CreateReferralRequest) HasExternalReferenceId() bool`

HasExternalReferenceId returns a boolean if a field has been set.

### GetInvitations

`func (o *CreateReferralRequest) GetInvitations() []InvitationToPartner`

GetInvitations returns the Invitations field if non-nil, zero value otherwise.

### GetInvitationsOk

`func (o *CreateReferralRequest) GetInvitationsOk() (*[]InvitationToPartner, bool)`

GetInvitationsOk returns a tuple with the Invitations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvitations

`func (o *CreateReferralRequest) SetInvitations(v []InvitationToPartner)`

SetInvitations sets Invitations field to given value.

### HasInvitations

`func (o *CreateReferralRequest) HasInvitations() bool`

HasInvitations returns a boolean if a field has been set.

### GetInviteContext

`func (o *CreateReferralRequest) GetInviteContext() MicrosoftPartnerReferralInviteContext`

GetInviteContext returns the InviteContext field if non-nil, zero value otherwise.

### GetInviteContextOk

`func (o *CreateReferralRequest) GetInviteContextOk() (*MicrosoftPartnerReferralInviteContext, bool)`

GetInviteContextOk returns a tuple with the InviteContext field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInviteContext

`func (o *CreateReferralRequest) SetInviteContext(v MicrosoftPartnerReferralInviteContext)`

SetInviteContext sets InviteContext field to given value.

### HasInviteContext

`func (o *CreateReferralRequest) HasInviteContext() bool`

HasInviteContext returns a boolean if a field has been set.

### GetMpnId

`func (o *CreateReferralRequest) GetMpnId() string`

GetMpnId returns the MpnId field if non-nil, zero value otherwise.

### GetMpnIdOk

`func (o *CreateReferralRequest) GetMpnIdOk() (*string, bool)`

GetMpnIdOk returns a tuple with the MpnId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMpnId

`func (o *CreateReferralRequest) SetMpnId(v string)`

SetMpnId sets MpnId field to given value.

### HasMpnId

`func (o *CreateReferralRequest) HasMpnId() bool`

HasMpnId returns a boolean if a field has been set.

### GetName

`func (o *CreateReferralRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CreateReferralRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CreateReferralRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *CreateReferralRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOrganizationId

`func (o *CreateReferralRequest) GetOrganizationId() string`

GetOrganizationId returns the OrganizationId field if non-nil, zero value otherwise.

### GetOrganizationIdOk

`func (o *CreateReferralRequest) GetOrganizationIdOk() (*string, bool)`

GetOrganizationIdOk returns a tuple with the OrganizationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationId

`func (o *CreateReferralRequest) SetOrganizationId(v string)`

SetOrganizationId sets OrganizationId field to given value.

### HasOrganizationId

`func (o *CreateReferralRequest) HasOrganizationId() bool`

HasOrganizationId returns a boolean if a field has been set.

### GetOrganizationName

`func (o *CreateReferralRequest) GetOrganizationName() string`

GetOrganizationName returns the OrganizationName field if non-nil, zero value otherwise.

### GetOrganizationNameOk

`func (o *CreateReferralRequest) GetOrganizationNameOk() (*string, bool)`

GetOrganizationNameOk returns a tuple with the OrganizationName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationName

`func (o *CreateReferralRequest) SetOrganizationName(v string)`

SetOrganizationName sets OrganizationName field to given value.

### HasOrganizationName

`func (o *CreateReferralRequest) HasOrganizationName() bool`

HasOrganizationName returns a boolean if a field has been set.

### GetQualification

`func (o *CreateReferralRequest) GetQualification() MicrosoftPartnerReferralQualification`

GetQualification returns the Qualification field if non-nil, zero value otherwise.

### GetQualificationOk

`func (o *CreateReferralRequest) GetQualificationOk() (*MicrosoftPartnerReferralQualification, bool)`

GetQualificationOk returns a tuple with the Qualification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQualification

`func (o *CreateReferralRequest) SetQualification(v MicrosoftPartnerReferralQualification)`

SetQualification sets Qualification field to given value.

### HasQualification

`func (o *CreateReferralRequest) HasQualification() bool`

HasQualification returns a boolean if a field has been set.

### GetStatus

`func (o *CreateReferralRequest) GetStatus() MicrosoftPartnerReferralStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CreateReferralRequest) GetStatusOk() (*MicrosoftPartnerReferralStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CreateReferralRequest) SetStatus(v MicrosoftPartnerReferralStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *CreateReferralRequest) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetStatusReason

`func (o *CreateReferralRequest) GetStatusReason() string`

GetStatusReason returns the StatusReason field if non-nil, zero value otherwise.

### GetStatusReasonOk

`func (o *CreateReferralRequest) GetStatusReasonOk() (*string, bool)`

GetStatusReasonOk returns a tuple with the StatusReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusReason

`func (o *CreateReferralRequest) SetStatusReason(v string)`

SetStatusReason sets StatusReason field to given value.

### HasStatusReason

`func (o *CreateReferralRequest) HasStatusReason() bool`

HasStatusReason returns a boolean if a field has been set.

### GetSubstatus

`func (o *CreateReferralRequest) GetSubstatus() MicrosoftPartnerReferralSubStatus`

GetSubstatus returns the Substatus field if non-nil, zero value otherwise.

### GetSubstatusOk

`func (o *CreateReferralRequest) GetSubstatusOk() (*MicrosoftPartnerReferralSubStatus, bool)`

GetSubstatusOk returns a tuple with the Substatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubstatus

`func (o *CreateReferralRequest) SetSubstatus(v MicrosoftPartnerReferralSubStatus)`

SetSubstatus sets Substatus field to given value.

### HasSubstatus

`func (o *CreateReferralRequest) HasSubstatus() bool`

HasSubstatus returns a boolean if a field has been set.

### GetTarget

`func (o *CreateReferralRequest) GetTarget() []MicrosoftPartnerReferralTarget`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *CreateReferralRequest) GetTargetOk() (*[]MicrosoftPartnerReferralTarget, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *CreateReferralRequest) SetTarget(v []MicrosoftPartnerReferralTarget)`

SetTarget sets Target field to given value.

### HasTarget

`func (o *CreateReferralRequest) HasTarget() bool`

HasTarget returns a boolean if a field has been set.

### GetTeam

`func (o *CreateReferralRequest) GetTeam() []MicrosoftPartnerReferralPerson`

GetTeam returns the Team field if non-nil, zero value otherwise.

### GetTeamOk

`func (o *CreateReferralRequest) GetTeamOk() (*[]MicrosoftPartnerReferralPerson, bool)`

GetTeamOk returns a tuple with the Team field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeam

`func (o *CreateReferralRequest) SetTeam(v []MicrosoftPartnerReferralPerson)`

SetTeam sets Team field to given value.

### HasTeam

`func (o *CreateReferralRequest) HasTeam() bool`

HasTeam returns a boolean if a field has been set.

### GetType

`func (o *CreateReferralRequest) GetType() MicrosoftPartnerReferralType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CreateReferralRequest) GetTypeOk() (*MicrosoftPartnerReferralType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CreateReferralRequest) SetType(v MicrosoftPartnerReferralType)`

SetType sets Type field to given value.

### HasType

`func (o *CreateReferralRequest) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


