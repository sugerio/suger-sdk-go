# TypesEngagementInvitation

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Arn** | Pointer to **string** |  | [optional] 
**Catalog** | Pointer to **string** |  | [optional] 
**EngagementDescription** | Pointer to **string** |  | [optional] 
**EngagementId** | Pointer to **string** |  | [optional] 
**EngagementTitle** | Pointer to **string** |  | [optional] 
**ExistingMembers** | Pointer to [**[]GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementMember**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementMember.md) |  | [optional] 
**ExpirationDate** | Pointer to **string** |  | [optional] 
**Id** | Pointer to **string** |  | [optional] 
**InvitationDate** | Pointer to **string** |  | [optional] 
**InvitationMessage** | Pointer to **string** |  | [optional] 
**Payload** | Pointer to [**TypesEngagementInvitationPayload**](TypesEngagementInvitationPayload.md) | Represents the data payload of an Engagement Invitation for a specific opportunity. This contains detailed information that partners use to evaluate the engagement. | [optional] 
**PayloadType** | Pointer to **string** |  | [optional] 
**Receiver** | Pointer to [**GithubComSugerioMarketplaceServicePkgIntegrationAceTypesReceiver**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesReceiver.md) |  | [optional] 
**RejectionReason** | Pointer to **string** |  | [optional] 
**SenderAwsAccountId** | Pointer to **string** |  | [optional] 
**SenderCompanyName** | Pointer to **string** |  | [optional] 
**Status** | Pointer to **string** |  | [optional] 

## Methods

### NewTypesEngagementInvitation

`func NewTypesEngagementInvitation() *TypesEngagementInvitation`

NewTypesEngagementInvitation instantiates a new TypesEngagementInvitation object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTypesEngagementInvitationWithDefaults

`func NewTypesEngagementInvitationWithDefaults() *TypesEngagementInvitation`

NewTypesEngagementInvitationWithDefaults instantiates a new TypesEngagementInvitation object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetArn

`func (o *TypesEngagementInvitation) GetArn() string`

GetArn returns the Arn field if non-nil, zero value otherwise.

### GetArnOk

`func (o *TypesEngagementInvitation) GetArnOk() (*string, bool)`

GetArnOk returns a tuple with the Arn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArn

`func (o *TypesEngagementInvitation) SetArn(v string)`

SetArn sets Arn field to given value.

### HasArn

`func (o *TypesEngagementInvitation) HasArn() bool`

HasArn returns a boolean if a field has been set.

### GetCatalog

`func (o *TypesEngagementInvitation) GetCatalog() string`

GetCatalog returns the Catalog field if non-nil, zero value otherwise.

### GetCatalogOk

`func (o *TypesEngagementInvitation) GetCatalogOk() (*string, bool)`

GetCatalogOk returns a tuple with the Catalog field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCatalog

`func (o *TypesEngagementInvitation) SetCatalog(v string)`

SetCatalog sets Catalog field to given value.

### HasCatalog

`func (o *TypesEngagementInvitation) HasCatalog() bool`

HasCatalog returns a boolean if a field has been set.

### GetEngagementDescription

`func (o *TypesEngagementInvitation) GetEngagementDescription() string`

GetEngagementDescription returns the EngagementDescription field if non-nil, zero value otherwise.

### GetEngagementDescriptionOk

`func (o *TypesEngagementInvitation) GetEngagementDescriptionOk() (*string, bool)`

GetEngagementDescriptionOk returns a tuple with the EngagementDescription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEngagementDescription

`func (o *TypesEngagementInvitation) SetEngagementDescription(v string)`

SetEngagementDescription sets EngagementDescription field to given value.

### HasEngagementDescription

`func (o *TypesEngagementInvitation) HasEngagementDescription() bool`

HasEngagementDescription returns a boolean if a field has been set.

### GetEngagementId

`func (o *TypesEngagementInvitation) GetEngagementId() string`

GetEngagementId returns the EngagementId field if non-nil, zero value otherwise.

### GetEngagementIdOk

`func (o *TypesEngagementInvitation) GetEngagementIdOk() (*string, bool)`

GetEngagementIdOk returns a tuple with the EngagementId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEngagementId

`func (o *TypesEngagementInvitation) SetEngagementId(v string)`

SetEngagementId sets EngagementId field to given value.

### HasEngagementId

`func (o *TypesEngagementInvitation) HasEngagementId() bool`

HasEngagementId returns a boolean if a field has been set.

### GetEngagementTitle

`func (o *TypesEngagementInvitation) GetEngagementTitle() string`

GetEngagementTitle returns the EngagementTitle field if non-nil, zero value otherwise.

### GetEngagementTitleOk

`func (o *TypesEngagementInvitation) GetEngagementTitleOk() (*string, bool)`

GetEngagementTitleOk returns a tuple with the EngagementTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEngagementTitle

`func (o *TypesEngagementInvitation) SetEngagementTitle(v string)`

SetEngagementTitle sets EngagementTitle field to given value.

### HasEngagementTitle

`func (o *TypesEngagementInvitation) HasEngagementTitle() bool`

HasEngagementTitle returns a boolean if a field has been set.

### GetExistingMembers

`func (o *TypesEngagementInvitation) GetExistingMembers() []GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementMember`

GetExistingMembers returns the ExistingMembers field if non-nil, zero value otherwise.

### GetExistingMembersOk

`func (o *TypesEngagementInvitation) GetExistingMembersOk() (*[]GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementMember, bool)`

GetExistingMembersOk returns a tuple with the ExistingMembers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExistingMembers

`func (o *TypesEngagementInvitation) SetExistingMembers(v []GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementMember)`

SetExistingMembers sets ExistingMembers field to given value.

### HasExistingMembers

`func (o *TypesEngagementInvitation) HasExistingMembers() bool`

HasExistingMembers returns a boolean if a field has been set.

### GetExpirationDate

`func (o *TypesEngagementInvitation) GetExpirationDate() string`

GetExpirationDate returns the ExpirationDate field if non-nil, zero value otherwise.

### GetExpirationDateOk

`func (o *TypesEngagementInvitation) GetExpirationDateOk() (*string, bool)`

GetExpirationDateOk returns a tuple with the ExpirationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpirationDate

`func (o *TypesEngagementInvitation) SetExpirationDate(v string)`

SetExpirationDate sets ExpirationDate field to given value.

### HasExpirationDate

`func (o *TypesEngagementInvitation) HasExpirationDate() bool`

HasExpirationDate returns a boolean if a field has been set.

### GetId

`func (o *TypesEngagementInvitation) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *TypesEngagementInvitation) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *TypesEngagementInvitation) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *TypesEngagementInvitation) HasId() bool`

HasId returns a boolean if a field has been set.

### GetInvitationDate

`func (o *TypesEngagementInvitation) GetInvitationDate() string`

GetInvitationDate returns the InvitationDate field if non-nil, zero value otherwise.

### GetInvitationDateOk

`func (o *TypesEngagementInvitation) GetInvitationDateOk() (*string, bool)`

GetInvitationDateOk returns a tuple with the InvitationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvitationDate

`func (o *TypesEngagementInvitation) SetInvitationDate(v string)`

SetInvitationDate sets InvitationDate field to given value.

### HasInvitationDate

`func (o *TypesEngagementInvitation) HasInvitationDate() bool`

HasInvitationDate returns a boolean if a field has been set.

### GetInvitationMessage

`func (o *TypesEngagementInvitation) GetInvitationMessage() string`

GetInvitationMessage returns the InvitationMessage field if non-nil, zero value otherwise.

### GetInvitationMessageOk

`func (o *TypesEngagementInvitation) GetInvitationMessageOk() (*string, bool)`

GetInvitationMessageOk returns a tuple with the InvitationMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvitationMessage

`func (o *TypesEngagementInvitation) SetInvitationMessage(v string)`

SetInvitationMessage sets InvitationMessage field to given value.

### HasInvitationMessage

`func (o *TypesEngagementInvitation) HasInvitationMessage() bool`

HasInvitationMessage returns a boolean if a field has been set.

### GetPayload

`func (o *TypesEngagementInvitation) GetPayload() TypesEngagementInvitationPayload`

GetPayload returns the Payload field if non-nil, zero value otherwise.

### GetPayloadOk

`func (o *TypesEngagementInvitation) GetPayloadOk() (*TypesEngagementInvitationPayload, bool)`

GetPayloadOk returns a tuple with the Payload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPayload

`func (o *TypesEngagementInvitation) SetPayload(v TypesEngagementInvitationPayload)`

SetPayload sets Payload field to given value.

### HasPayload

`func (o *TypesEngagementInvitation) HasPayload() bool`

HasPayload returns a boolean if a field has been set.

### GetPayloadType

`func (o *TypesEngagementInvitation) GetPayloadType() string`

GetPayloadType returns the PayloadType field if non-nil, zero value otherwise.

### GetPayloadTypeOk

`func (o *TypesEngagementInvitation) GetPayloadTypeOk() (*string, bool)`

GetPayloadTypeOk returns a tuple with the PayloadType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPayloadType

`func (o *TypesEngagementInvitation) SetPayloadType(v string)`

SetPayloadType sets PayloadType field to given value.

### HasPayloadType

`func (o *TypesEngagementInvitation) HasPayloadType() bool`

HasPayloadType returns a boolean if a field has been set.

### GetReceiver

`func (o *TypesEngagementInvitation) GetReceiver() GithubComSugerioMarketplaceServicePkgIntegrationAceTypesReceiver`

GetReceiver returns the Receiver field if non-nil, zero value otherwise.

### GetReceiverOk

`func (o *TypesEngagementInvitation) GetReceiverOk() (*GithubComSugerioMarketplaceServicePkgIntegrationAceTypesReceiver, bool)`

GetReceiverOk returns a tuple with the Receiver field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceiver

`func (o *TypesEngagementInvitation) SetReceiver(v GithubComSugerioMarketplaceServicePkgIntegrationAceTypesReceiver)`

SetReceiver sets Receiver field to given value.

### HasReceiver

`func (o *TypesEngagementInvitation) HasReceiver() bool`

HasReceiver returns a boolean if a field has been set.

### GetRejectionReason

`func (o *TypesEngagementInvitation) GetRejectionReason() string`

GetRejectionReason returns the RejectionReason field if non-nil, zero value otherwise.

### GetRejectionReasonOk

`func (o *TypesEngagementInvitation) GetRejectionReasonOk() (*string, bool)`

GetRejectionReasonOk returns a tuple with the RejectionReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRejectionReason

`func (o *TypesEngagementInvitation) SetRejectionReason(v string)`

SetRejectionReason sets RejectionReason field to given value.

### HasRejectionReason

`func (o *TypesEngagementInvitation) HasRejectionReason() bool`

HasRejectionReason returns a boolean if a field has been set.

### GetSenderAwsAccountId

`func (o *TypesEngagementInvitation) GetSenderAwsAccountId() string`

GetSenderAwsAccountId returns the SenderAwsAccountId field if non-nil, zero value otherwise.

### GetSenderAwsAccountIdOk

`func (o *TypesEngagementInvitation) GetSenderAwsAccountIdOk() (*string, bool)`

GetSenderAwsAccountIdOk returns a tuple with the SenderAwsAccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSenderAwsAccountId

`func (o *TypesEngagementInvitation) SetSenderAwsAccountId(v string)`

SetSenderAwsAccountId sets SenderAwsAccountId field to given value.

### HasSenderAwsAccountId

`func (o *TypesEngagementInvitation) HasSenderAwsAccountId() bool`

HasSenderAwsAccountId returns a boolean if a field has been set.

### GetSenderCompanyName

`func (o *TypesEngagementInvitation) GetSenderCompanyName() string`

GetSenderCompanyName returns the SenderCompanyName field if non-nil, zero value otherwise.

### GetSenderCompanyNameOk

`func (o *TypesEngagementInvitation) GetSenderCompanyNameOk() (*string, bool)`

GetSenderCompanyNameOk returns a tuple with the SenderCompanyName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSenderCompanyName

`func (o *TypesEngagementInvitation) SetSenderCompanyName(v string)`

SetSenderCompanyName sets SenderCompanyName field to given value.

### HasSenderCompanyName

`func (o *TypesEngagementInvitation) HasSenderCompanyName() bool`

HasSenderCompanyName returns a boolean if a field has been set.

### GetStatus

`func (o *TypesEngagementInvitation) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *TypesEngagementInvitation) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *TypesEngagementInvitation) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *TypesEngagementInvitation) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


