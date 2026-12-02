# TypesEngagementInvitationPayload

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Customer** | Pointer to [**GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer.md) | Contains information about the customer related to the opportunity in the Engagement Invitation. This data helps partners understand the customer’s profile and requirements. Type: EngagementCustomer object | [optional] 
**Project** | Pointer to [**GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails.md) | Describes the project details associated with the opportunity, including the customer’s needs and the scope of work expected to be performed. Type: ProjectDetails object Required: No | [optional] 
**ReceiverResponsibilities** | Pointer to **[]string** | ReceiverResponsibilities Outlines the responsibilities or expectations of the receiver in the context of the invitation. Type: Array of strings Valid Values: Distributor | Reseller | Hardware Partner | Managed Service Provider | Software Partner             | Services Partner | Training Partner | Co-Sell Facilitator | Facilitator Required: Yes | [optional] 
**SenderContacts** | Pointer to [**[]GithubComSugerioMarketplaceServicePkgIntegrationAceTypesContact**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesContact.md) | Represents the contact details of the AWS representatives involved in sending the Engagement Invitation. These contacts are key stakeholders for the opportunity. Type: Array of SenderContact objects Array Members: Minimum number of 1 item. Maximum number of 3 items. Required: No | [optional] 

## Methods

### NewTypesEngagementInvitationPayload

`func NewTypesEngagementInvitationPayload() *TypesEngagementInvitationPayload`

NewTypesEngagementInvitationPayload instantiates a new TypesEngagementInvitationPayload object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTypesEngagementInvitationPayloadWithDefaults

`func NewTypesEngagementInvitationPayloadWithDefaults() *TypesEngagementInvitationPayload`

NewTypesEngagementInvitationPayloadWithDefaults instantiates a new TypesEngagementInvitationPayload object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCustomer

`func (o *TypesEngagementInvitationPayload) GetCustomer() GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer`

GetCustomer returns the Customer field if non-nil, zero value otherwise.

### GetCustomerOk

`func (o *TypesEngagementInvitationPayload) GetCustomerOk() (*GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer, bool)`

GetCustomerOk returns a tuple with the Customer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomer

`func (o *TypesEngagementInvitationPayload) SetCustomer(v GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer)`

SetCustomer sets Customer field to given value.

### HasCustomer

`func (o *TypesEngagementInvitationPayload) HasCustomer() bool`

HasCustomer returns a boolean if a field has been set.

### GetProject

`func (o *TypesEngagementInvitationPayload) GetProject() GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails`

GetProject returns the Project field if non-nil, zero value otherwise.

### GetProjectOk

`func (o *TypesEngagementInvitationPayload) GetProjectOk() (*GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails, bool)`

GetProjectOk returns a tuple with the Project field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProject

`func (o *TypesEngagementInvitationPayload) SetProject(v GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails)`

SetProject sets Project field to given value.

### HasProject

`func (o *TypesEngagementInvitationPayload) HasProject() bool`

HasProject returns a boolean if a field has been set.

### GetReceiverResponsibilities

`func (o *TypesEngagementInvitationPayload) GetReceiverResponsibilities() []string`

GetReceiverResponsibilities returns the ReceiverResponsibilities field if non-nil, zero value otherwise.

### GetReceiverResponsibilitiesOk

`func (o *TypesEngagementInvitationPayload) GetReceiverResponsibilitiesOk() (*[]string, bool)`

GetReceiverResponsibilitiesOk returns a tuple with the ReceiverResponsibilities field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceiverResponsibilities

`func (o *TypesEngagementInvitationPayload) SetReceiverResponsibilities(v []string)`

SetReceiverResponsibilities sets ReceiverResponsibilities field to given value.

### HasReceiverResponsibilities

`func (o *TypesEngagementInvitationPayload) HasReceiverResponsibilities() bool`

HasReceiverResponsibilities returns a boolean if a field has been set.

### GetSenderContacts

`func (o *TypesEngagementInvitationPayload) GetSenderContacts() []GithubComSugerioMarketplaceServicePkgIntegrationAceTypesContact`

GetSenderContacts returns the SenderContacts field if non-nil, zero value otherwise.

### GetSenderContactsOk

`func (o *TypesEngagementInvitationPayload) GetSenderContactsOk() (*[]GithubComSugerioMarketplaceServicePkgIntegrationAceTypesContact, bool)`

GetSenderContactsOk returns a tuple with the SenderContacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSenderContacts

`func (o *TypesEngagementInvitationPayload) SetSenderContacts(v []GithubComSugerioMarketplaceServicePkgIntegrationAceTypesContact)`

SetSenderContacts sets SenderContacts field to given value.

### HasSenderContacts

`func (o *TypesEngagementInvitationPayload) HasSenderContacts() bool`

HasSenderContacts returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


