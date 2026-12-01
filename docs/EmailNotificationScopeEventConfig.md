# EmailNotificationScopeEventConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BccRecipients** | Pointer to [**[]LibIdentityUser**](LibIdentityUser.md) | The BCC email recipients for this scope. | [optional] 
**CcRecipients** | Pointer to [**[]LibIdentityUser**](LibIdentityUser.md) | The CC email recipients for this scope. | [optional] 
**CrmFieldBccRecipients** | Pointer to [**[]CrmFieldRecipient**](CrmFieldRecipient.md) |  | [optional] 
**CrmFieldCcRecipients** | Pointer to [**[]CrmFieldRecipient**](CrmFieldRecipient.md) |  | [optional] 
**CrmFieldRecipients** | Pointer to [**[]CrmFieldRecipient**](CrmFieldRecipient.md) | CRM-resolved recipients evaluated at notification send time. Each entry is paired to one of TO/CC/BCC by the slice it lives in. | [optional] 
**Enabled** | Pointer to **bool** | Whether this specific scope is enabled for email notifications. When false, no emails are sent for events matching this scope. | [optional] 
**EntityFieldBccRecipients** | Pointer to [**[]EntityFieldRecipient**](EntityFieldRecipient.md) |  | [optional] 
**EntityFieldCcRecipients** | Pointer to [**[]EntityFieldRecipient**](EntityFieldRecipient.md) |  | [optional] 
**EntityFieldRecipients** | Pointer to [**[]EntityFieldRecipient**](EntityFieldRecipient.md) | Entity-resolved recipients evaluated at notification send time against the trigger entity (offer / entitlement → parent offer / referral / revenue record + chain). Same channel-by-slice convention as the CRM slices. | [optional] 
**Recipients** | Pointer to [**[]LibIdentityUser**](LibIdentityUser.md) | The TO email recipients for this scope. | [optional] 
**RoleGroupBccRecipients** | Pointer to [**[]RoleGroupRecipient**](RoleGroupRecipient.md) |  | [optional] 
**RoleGroupCcRecipients** | Pointer to [**[]RoleGroupRecipient**](RoleGroupRecipient.md) |  | [optional] 
**RoleGroupRecipients** | Pointer to [**[]RoleGroupRecipient**](RoleGroupRecipient.md) | Role-group recipients evaluated at notification send time against the org&#39;s user-membership table. No trigger-entity dependency — works on any scope whose entity type is in RoleGroupOptionsByEntityType. | [optional] 
**SenderEmailProvider** | Pointer to [**NotificationSenderProvider**](NotificationSenderProvider.md) | Sender identity for this scope&#39;s emails. Empty means Suger&#39;s legacy SES no-reply sender (NotificationConfigInfo.DefaultSenderEmail; backwards- compatible default). FOURS is Suger&#39;s SES sender on the Fours notification domain (NotificationConfigInfo.FoursSenderEmail, CS-96853). Any other value sends \&quot;from\&quot; the org&#39;s connected integration. Notification senders are org-level only -- org Gmail (GOOGLE) or the org&#39;s verified custom domain (DNS). | [optional] 
**TemplateId** | Pointer to **string** | The ID of the notification template assigned to this scope. Empty string means no custom template -- use default. | [optional] 

## Methods

### NewEmailNotificationScopeEventConfig

`func NewEmailNotificationScopeEventConfig() *EmailNotificationScopeEventConfig`

NewEmailNotificationScopeEventConfig instantiates a new EmailNotificationScopeEventConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEmailNotificationScopeEventConfigWithDefaults

`func NewEmailNotificationScopeEventConfigWithDefaults() *EmailNotificationScopeEventConfig`

NewEmailNotificationScopeEventConfigWithDefaults instantiates a new EmailNotificationScopeEventConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBccRecipients

`func (o *EmailNotificationScopeEventConfig) GetBccRecipients() []LibIdentityUser`

GetBccRecipients returns the BccRecipients field if non-nil, zero value otherwise.

### GetBccRecipientsOk

`func (o *EmailNotificationScopeEventConfig) GetBccRecipientsOk() (*[]LibIdentityUser, bool)`

GetBccRecipientsOk returns a tuple with the BccRecipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBccRecipients

`func (o *EmailNotificationScopeEventConfig) SetBccRecipients(v []LibIdentityUser)`

SetBccRecipients sets BccRecipients field to given value.

### HasBccRecipients

`func (o *EmailNotificationScopeEventConfig) HasBccRecipients() bool`

HasBccRecipients returns a boolean if a field has been set.

### GetCcRecipients

`func (o *EmailNotificationScopeEventConfig) GetCcRecipients() []LibIdentityUser`

GetCcRecipients returns the CcRecipients field if non-nil, zero value otherwise.

### GetCcRecipientsOk

`func (o *EmailNotificationScopeEventConfig) GetCcRecipientsOk() (*[]LibIdentityUser, bool)`

GetCcRecipientsOk returns a tuple with the CcRecipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCcRecipients

`func (o *EmailNotificationScopeEventConfig) SetCcRecipients(v []LibIdentityUser)`

SetCcRecipients sets CcRecipients field to given value.

### HasCcRecipients

`func (o *EmailNotificationScopeEventConfig) HasCcRecipients() bool`

HasCcRecipients returns a boolean if a field has been set.

### GetCrmFieldBccRecipients

`func (o *EmailNotificationScopeEventConfig) GetCrmFieldBccRecipients() []CrmFieldRecipient`

GetCrmFieldBccRecipients returns the CrmFieldBccRecipients field if non-nil, zero value otherwise.

### GetCrmFieldBccRecipientsOk

`func (o *EmailNotificationScopeEventConfig) GetCrmFieldBccRecipientsOk() (*[]CrmFieldRecipient, bool)`

GetCrmFieldBccRecipientsOk returns a tuple with the CrmFieldBccRecipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrmFieldBccRecipients

`func (o *EmailNotificationScopeEventConfig) SetCrmFieldBccRecipients(v []CrmFieldRecipient)`

SetCrmFieldBccRecipients sets CrmFieldBccRecipients field to given value.

### HasCrmFieldBccRecipients

`func (o *EmailNotificationScopeEventConfig) HasCrmFieldBccRecipients() bool`

HasCrmFieldBccRecipients returns a boolean if a field has been set.

### GetCrmFieldCcRecipients

`func (o *EmailNotificationScopeEventConfig) GetCrmFieldCcRecipients() []CrmFieldRecipient`

GetCrmFieldCcRecipients returns the CrmFieldCcRecipients field if non-nil, zero value otherwise.

### GetCrmFieldCcRecipientsOk

`func (o *EmailNotificationScopeEventConfig) GetCrmFieldCcRecipientsOk() (*[]CrmFieldRecipient, bool)`

GetCrmFieldCcRecipientsOk returns a tuple with the CrmFieldCcRecipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrmFieldCcRecipients

`func (o *EmailNotificationScopeEventConfig) SetCrmFieldCcRecipients(v []CrmFieldRecipient)`

SetCrmFieldCcRecipients sets CrmFieldCcRecipients field to given value.

### HasCrmFieldCcRecipients

`func (o *EmailNotificationScopeEventConfig) HasCrmFieldCcRecipients() bool`

HasCrmFieldCcRecipients returns a boolean if a field has been set.

### GetCrmFieldRecipients

`func (o *EmailNotificationScopeEventConfig) GetCrmFieldRecipients() []CrmFieldRecipient`

GetCrmFieldRecipients returns the CrmFieldRecipients field if non-nil, zero value otherwise.

### GetCrmFieldRecipientsOk

`func (o *EmailNotificationScopeEventConfig) GetCrmFieldRecipientsOk() (*[]CrmFieldRecipient, bool)`

GetCrmFieldRecipientsOk returns a tuple with the CrmFieldRecipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrmFieldRecipients

`func (o *EmailNotificationScopeEventConfig) SetCrmFieldRecipients(v []CrmFieldRecipient)`

SetCrmFieldRecipients sets CrmFieldRecipients field to given value.

### HasCrmFieldRecipients

`func (o *EmailNotificationScopeEventConfig) HasCrmFieldRecipients() bool`

HasCrmFieldRecipients returns a boolean if a field has been set.

### GetEnabled

`func (o *EmailNotificationScopeEventConfig) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *EmailNotificationScopeEventConfig) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *EmailNotificationScopeEventConfig) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *EmailNotificationScopeEventConfig) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetEntityFieldBccRecipients

`func (o *EmailNotificationScopeEventConfig) GetEntityFieldBccRecipients() []EntityFieldRecipient`

GetEntityFieldBccRecipients returns the EntityFieldBccRecipients field if non-nil, zero value otherwise.

### GetEntityFieldBccRecipientsOk

`func (o *EmailNotificationScopeEventConfig) GetEntityFieldBccRecipientsOk() (*[]EntityFieldRecipient, bool)`

GetEntityFieldBccRecipientsOk returns a tuple with the EntityFieldBccRecipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntityFieldBccRecipients

`func (o *EmailNotificationScopeEventConfig) SetEntityFieldBccRecipients(v []EntityFieldRecipient)`

SetEntityFieldBccRecipients sets EntityFieldBccRecipients field to given value.

### HasEntityFieldBccRecipients

`func (o *EmailNotificationScopeEventConfig) HasEntityFieldBccRecipients() bool`

HasEntityFieldBccRecipients returns a boolean if a field has been set.

### GetEntityFieldCcRecipients

`func (o *EmailNotificationScopeEventConfig) GetEntityFieldCcRecipients() []EntityFieldRecipient`

GetEntityFieldCcRecipients returns the EntityFieldCcRecipients field if non-nil, zero value otherwise.

### GetEntityFieldCcRecipientsOk

`func (o *EmailNotificationScopeEventConfig) GetEntityFieldCcRecipientsOk() (*[]EntityFieldRecipient, bool)`

GetEntityFieldCcRecipientsOk returns a tuple with the EntityFieldCcRecipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntityFieldCcRecipients

`func (o *EmailNotificationScopeEventConfig) SetEntityFieldCcRecipients(v []EntityFieldRecipient)`

SetEntityFieldCcRecipients sets EntityFieldCcRecipients field to given value.

### HasEntityFieldCcRecipients

`func (o *EmailNotificationScopeEventConfig) HasEntityFieldCcRecipients() bool`

HasEntityFieldCcRecipients returns a boolean if a field has been set.

### GetEntityFieldRecipients

`func (o *EmailNotificationScopeEventConfig) GetEntityFieldRecipients() []EntityFieldRecipient`

GetEntityFieldRecipients returns the EntityFieldRecipients field if non-nil, zero value otherwise.

### GetEntityFieldRecipientsOk

`func (o *EmailNotificationScopeEventConfig) GetEntityFieldRecipientsOk() (*[]EntityFieldRecipient, bool)`

GetEntityFieldRecipientsOk returns a tuple with the EntityFieldRecipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntityFieldRecipients

`func (o *EmailNotificationScopeEventConfig) SetEntityFieldRecipients(v []EntityFieldRecipient)`

SetEntityFieldRecipients sets EntityFieldRecipients field to given value.

### HasEntityFieldRecipients

`func (o *EmailNotificationScopeEventConfig) HasEntityFieldRecipients() bool`

HasEntityFieldRecipients returns a boolean if a field has been set.

### GetRecipients

`func (o *EmailNotificationScopeEventConfig) GetRecipients() []LibIdentityUser`

GetRecipients returns the Recipients field if non-nil, zero value otherwise.

### GetRecipientsOk

`func (o *EmailNotificationScopeEventConfig) GetRecipientsOk() (*[]LibIdentityUser, bool)`

GetRecipientsOk returns a tuple with the Recipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecipients

`func (o *EmailNotificationScopeEventConfig) SetRecipients(v []LibIdentityUser)`

SetRecipients sets Recipients field to given value.

### HasRecipients

`func (o *EmailNotificationScopeEventConfig) HasRecipients() bool`

HasRecipients returns a boolean if a field has been set.

### GetRoleGroupBccRecipients

`func (o *EmailNotificationScopeEventConfig) GetRoleGroupBccRecipients() []RoleGroupRecipient`

GetRoleGroupBccRecipients returns the RoleGroupBccRecipients field if non-nil, zero value otherwise.

### GetRoleGroupBccRecipientsOk

`func (o *EmailNotificationScopeEventConfig) GetRoleGroupBccRecipientsOk() (*[]RoleGroupRecipient, bool)`

GetRoleGroupBccRecipientsOk returns a tuple with the RoleGroupBccRecipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoleGroupBccRecipients

`func (o *EmailNotificationScopeEventConfig) SetRoleGroupBccRecipients(v []RoleGroupRecipient)`

SetRoleGroupBccRecipients sets RoleGroupBccRecipients field to given value.

### HasRoleGroupBccRecipients

`func (o *EmailNotificationScopeEventConfig) HasRoleGroupBccRecipients() bool`

HasRoleGroupBccRecipients returns a boolean if a field has been set.

### GetRoleGroupCcRecipients

`func (o *EmailNotificationScopeEventConfig) GetRoleGroupCcRecipients() []RoleGroupRecipient`

GetRoleGroupCcRecipients returns the RoleGroupCcRecipients field if non-nil, zero value otherwise.

### GetRoleGroupCcRecipientsOk

`func (o *EmailNotificationScopeEventConfig) GetRoleGroupCcRecipientsOk() (*[]RoleGroupRecipient, bool)`

GetRoleGroupCcRecipientsOk returns a tuple with the RoleGroupCcRecipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoleGroupCcRecipients

`func (o *EmailNotificationScopeEventConfig) SetRoleGroupCcRecipients(v []RoleGroupRecipient)`

SetRoleGroupCcRecipients sets RoleGroupCcRecipients field to given value.

### HasRoleGroupCcRecipients

`func (o *EmailNotificationScopeEventConfig) HasRoleGroupCcRecipients() bool`

HasRoleGroupCcRecipients returns a boolean if a field has been set.

### GetRoleGroupRecipients

`func (o *EmailNotificationScopeEventConfig) GetRoleGroupRecipients() []RoleGroupRecipient`

GetRoleGroupRecipients returns the RoleGroupRecipients field if non-nil, zero value otherwise.

### GetRoleGroupRecipientsOk

`func (o *EmailNotificationScopeEventConfig) GetRoleGroupRecipientsOk() (*[]RoleGroupRecipient, bool)`

GetRoleGroupRecipientsOk returns a tuple with the RoleGroupRecipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoleGroupRecipients

`func (o *EmailNotificationScopeEventConfig) SetRoleGroupRecipients(v []RoleGroupRecipient)`

SetRoleGroupRecipients sets RoleGroupRecipients field to given value.

### HasRoleGroupRecipients

`func (o *EmailNotificationScopeEventConfig) HasRoleGroupRecipients() bool`

HasRoleGroupRecipients returns a boolean if a field has been set.

### GetSenderEmailProvider

`func (o *EmailNotificationScopeEventConfig) GetSenderEmailProvider() NotificationSenderProvider`

GetSenderEmailProvider returns the SenderEmailProvider field if non-nil, zero value otherwise.

### GetSenderEmailProviderOk

`func (o *EmailNotificationScopeEventConfig) GetSenderEmailProviderOk() (*NotificationSenderProvider, bool)`

GetSenderEmailProviderOk returns a tuple with the SenderEmailProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSenderEmailProvider

`func (o *EmailNotificationScopeEventConfig) SetSenderEmailProvider(v NotificationSenderProvider)`

SetSenderEmailProvider sets SenderEmailProvider field to given value.

### HasSenderEmailProvider

`func (o *EmailNotificationScopeEventConfig) HasSenderEmailProvider() bool`

HasSenderEmailProvider returns a boolean if a field has been set.

### GetTemplateId

`func (o *EmailNotificationScopeEventConfig) GetTemplateId() string`

GetTemplateId returns the TemplateId field if non-nil, zero value otherwise.

### GetTemplateIdOk

`func (o *EmailNotificationScopeEventConfig) GetTemplateIdOk() (*string, bool)`

GetTemplateIdOk returns a tuple with the TemplateId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplateId

`func (o *EmailNotificationScopeEventConfig) SetTemplateId(v string)`

SetTemplateId sets TemplateId field to given value.

### HasTemplateId

`func (o *EmailNotificationScopeEventConfig) HasTemplateId() bool`

HasTemplateId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


