# SendEngagementInvitationRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Notes** | **string** | Notes is a personalized message to include with the invitation. Length: 1-255 characters. | 
**PartnerAwsAccountId** | **string** | PartnerAwsAccountID is the 12-digit AWS Account ID of the partner to invite. This should be a partner from the partner_connection table. | 
**PartnerEngagementType** | **string** | PartnerEngagementType specifies the engagement type/responsibility expected from the partner. This field is required for sending engagement invitations. Valid values: Distributor, Reseller, Hardware Partner, Managed Service Provider, Software Partner, Services Partner, Training Partner, Co-Sell Facilitator, Facilitator. | 
**ReferralId** | **string** | ReferralID is the Suger referral ID (the referral must already be submitted to AWS and have an engagement ID). | 
**SenderEmail** | **string** | SenderEmail is the email address of the person sending the invitation. This field is required for sending engagement invitations. | 
**SenderFirstName** | Pointer to **string** | SenderFirstName is the first name of the person sending the invitation. | [optional] 
**SenderLastName** | Pointer to **string** | SenderLastName is the last name of the person sending the invitation. | [optional] 
**SenderPhoneNumber** | Pointer to **string** | SenderPhoneNumber is the phone number of the person sending the invitation. | [optional] 
**SenderTitle** | Pointer to **string** | SenderTitle is the job title of the person sending the invitation. | [optional] 

## Methods

### NewSendEngagementInvitationRequest

`func NewSendEngagementInvitationRequest(notes string, partnerAwsAccountId string, partnerEngagementType string, referralId string, senderEmail string, ) *SendEngagementInvitationRequest`

NewSendEngagementInvitationRequest instantiates a new SendEngagementInvitationRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSendEngagementInvitationRequestWithDefaults

`func NewSendEngagementInvitationRequestWithDefaults() *SendEngagementInvitationRequest`

NewSendEngagementInvitationRequestWithDefaults instantiates a new SendEngagementInvitationRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetNotes

`func (o *SendEngagementInvitationRequest) GetNotes() string`

GetNotes returns the Notes field if non-nil, zero value otherwise.

### GetNotesOk

`func (o *SendEngagementInvitationRequest) GetNotesOk() (*string, bool)`

GetNotesOk returns a tuple with the Notes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotes

`func (o *SendEngagementInvitationRequest) SetNotes(v string)`

SetNotes sets Notes field to given value.


### GetPartnerAwsAccountId

`func (o *SendEngagementInvitationRequest) GetPartnerAwsAccountId() string`

GetPartnerAwsAccountId returns the PartnerAwsAccountId field if non-nil, zero value otherwise.

### GetPartnerAwsAccountIdOk

`func (o *SendEngagementInvitationRequest) GetPartnerAwsAccountIdOk() (*string, bool)`

GetPartnerAwsAccountIdOk returns a tuple with the PartnerAwsAccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerAwsAccountId

`func (o *SendEngagementInvitationRequest) SetPartnerAwsAccountId(v string)`

SetPartnerAwsAccountId sets PartnerAwsAccountId field to given value.


### GetPartnerEngagementType

`func (o *SendEngagementInvitationRequest) GetPartnerEngagementType() string`

GetPartnerEngagementType returns the PartnerEngagementType field if non-nil, zero value otherwise.

### GetPartnerEngagementTypeOk

`func (o *SendEngagementInvitationRequest) GetPartnerEngagementTypeOk() (*string, bool)`

GetPartnerEngagementTypeOk returns a tuple with the PartnerEngagementType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerEngagementType

`func (o *SendEngagementInvitationRequest) SetPartnerEngagementType(v string)`

SetPartnerEngagementType sets PartnerEngagementType field to given value.


### GetReferralId

`func (o *SendEngagementInvitationRequest) GetReferralId() string`

GetReferralId returns the ReferralId field if non-nil, zero value otherwise.

### GetReferralIdOk

`func (o *SendEngagementInvitationRequest) GetReferralIdOk() (*string, bool)`

GetReferralIdOk returns a tuple with the ReferralId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferralId

`func (o *SendEngagementInvitationRequest) SetReferralId(v string)`

SetReferralId sets ReferralId field to given value.


### GetSenderEmail

`func (o *SendEngagementInvitationRequest) GetSenderEmail() string`

GetSenderEmail returns the SenderEmail field if non-nil, zero value otherwise.

### GetSenderEmailOk

`func (o *SendEngagementInvitationRequest) GetSenderEmailOk() (*string, bool)`

GetSenderEmailOk returns a tuple with the SenderEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSenderEmail

`func (o *SendEngagementInvitationRequest) SetSenderEmail(v string)`

SetSenderEmail sets SenderEmail field to given value.


### GetSenderFirstName

`func (o *SendEngagementInvitationRequest) GetSenderFirstName() string`

GetSenderFirstName returns the SenderFirstName field if non-nil, zero value otherwise.

### GetSenderFirstNameOk

`func (o *SendEngagementInvitationRequest) GetSenderFirstNameOk() (*string, bool)`

GetSenderFirstNameOk returns a tuple with the SenderFirstName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSenderFirstName

`func (o *SendEngagementInvitationRequest) SetSenderFirstName(v string)`

SetSenderFirstName sets SenderFirstName field to given value.

### HasSenderFirstName

`func (o *SendEngagementInvitationRequest) HasSenderFirstName() bool`

HasSenderFirstName returns a boolean if a field has been set.

### GetSenderLastName

`func (o *SendEngagementInvitationRequest) GetSenderLastName() string`

GetSenderLastName returns the SenderLastName field if non-nil, zero value otherwise.

### GetSenderLastNameOk

`func (o *SendEngagementInvitationRequest) GetSenderLastNameOk() (*string, bool)`

GetSenderLastNameOk returns a tuple with the SenderLastName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSenderLastName

`func (o *SendEngagementInvitationRequest) SetSenderLastName(v string)`

SetSenderLastName sets SenderLastName field to given value.

### HasSenderLastName

`func (o *SendEngagementInvitationRequest) HasSenderLastName() bool`

HasSenderLastName returns a boolean if a field has been set.

### GetSenderPhoneNumber

`func (o *SendEngagementInvitationRequest) GetSenderPhoneNumber() string`

GetSenderPhoneNumber returns the SenderPhoneNumber field if non-nil, zero value otherwise.

### GetSenderPhoneNumberOk

`func (o *SendEngagementInvitationRequest) GetSenderPhoneNumberOk() (*string, bool)`

GetSenderPhoneNumberOk returns a tuple with the SenderPhoneNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSenderPhoneNumber

`func (o *SendEngagementInvitationRequest) SetSenderPhoneNumber(v string)`

SetSenderPhoneNumber sets SenderPhoneNumber field to given value.

### HasSenderPhoneNumber

`func (o *SendEngagementInvitationRequest) HasSenderPhoneNumber() bool`

HasSenderPhoneNumber returns a boolean if a field has been set.

### GetSenderTitle

`func (o *SendEngagementInvitationRequest) GetSenderTitle() string`

GetSenderTitle returns the SenderTitle field if non-nil, zero value otherwise.

### GetSenderTitleOk

`func (o *SendEngagementInvitationRequest) GetSenderTitleOk() (*string, bool)`

GetSenderTitleOk returns a tuple with the SenderTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSenderTitle

`func (o *SendEngagementInvitationRequest) SetSenderTitle(v string)`

SetSenderTitle sets SenderTitle field to given value.

### HasSenderTitle

`func (o *SendEngagementInvitationRequest) HasSenderTitle() bool`

HasSenderTitle returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


