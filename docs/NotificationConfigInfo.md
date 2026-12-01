# NotificationConfigInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AllEmailNotificationScopes** | Pointer to [**[]NotificationScope**](NotificationScope.md) | All available email notification scopes for the organization. It is used to populate the UI. | [optional] 
**CrmFieldOptionsByCrm** | Pointer to [**map[string][]CrmFieldOption**](array.md) | CrmFieldOptionsByCrm is a read-only capability map keyed by CrmSource. Per-org integration-filtered: only CRM keys whose service&#x3D;CRM integration exists for the org are emitted. Drives the FE&#39;s \&quot;+ Add dynamic recipient ▾ → Salesforce / HubSpot ▸\&quot; branches. Ignored on inbound (PATCH) requests. | [optional] 
**DaysToExpireSoonOfferWorkflowNotification** | Pointer to **int32** | The number of days before offer expiration to trigger the workflow notification. Only applicable when EnableExpireSoonOfferWorkflowNotification is true. Default is 7 days if not specified. | [optional] 
**DefaultSenderEmail** | Pointer to **string** | DefaultSenderEmail is the read-only \&quot;from\&quot; address used when a scope&#39;s senderEmailProvider is empty: Suger&#39;s legacy SES no-reply address, e.g. \&quot;no-reply@suger.cloud\&quot; (\&quot;Fours legacy\&quot; in the console). Set by the GetNotificationConfigInfo handler from the environment&#39;s SES domain so the FE can show the concrete address. Ignored on inbound (PATCH) requests. | [optional] 
**DisableEmailNotificationOnOfferReady** | Pointer to **bool** | Deprecated: retired control with no readers. It was the off-switch for the automatic offer-ready / resale-authorization-active contact emails; under config-governed enforcement (sugerio/artifacts:designs/email-config-enforcement) those emails are the PENDING_ACCEPTANCE.OFFER and ACTIVE.OFFER rows, governed by their toggle and recipients. Kept only so stored organization JSON keeps round-tripping; delete after post-cutover burn-in. | [optional] 
**EmailNotificationScopeEventConfigs** | Pointer to [**map[string]EmailNotificationScopeEventConfig**](EmailNotificationScopeEventConfig.md) | The per-scope-event email notification configurations. The key is the NotificationScope (e.g., \&quot;CREATE.OFFER\&quot;). Each scope has its own independent config with enabled state, recipients, and optional template override. | [optional] 
**EnableEmailNotification** | Pointer to **bool** | Enable to email notification events to organization admins/editors. The default is false, and does not send emails to organization admins/editors. | [optional] 
**EnableExpireSoonOfferWorkflowNotification** | Pointer to **bool** | Enable to send workflow notifications when offers are expiring soon. The default is false, and does not send expire soon offer workflow notifications. | [optional] 
**EnableWebhookNotification** | Pointer to **bool** | Enable the product whitelist for the webhook notification. The default is false, and allow all the products notifications sent via webhook. | [optional] 
**EntityFieldOptions** | Pointer to [**map[string][]EntityFieldOption**](array.md) | EntityFieldOptions is a read-only capability map keyed by EntityType. Set by the GetNotificationConfigInfo handler from the package constant EntityFieldOptionsByEntityType. Drives the FE&#39;s \&quot;+ Add dynamic recipient ▾ → Offer ▸\&quot; branch. Ignored on inbound (PATCH) requests. | [optional] 
**FoursSenderEmail** | Pointer to **string** | FoursSenderEmail is the read-only \&quot;from\&quot; address used when a scope&#39;s senderEmailProvider is FOURS: Suger&#39;s SES no-reply address on the Fours notification domain, e.g. \&quot;no-reply@notification.fours.com\&quot; (\&quot;Fours default\&quot;, the recommended sender, CS-96853). Set by the GetNotificationConfigInfo handler from the environment&#39;s notification SES domain; omitted when the environment has none, in which case the FOURS provider is rejected on save. Ignored on inbound (PATCH) requests. | [optional] 
**RoleGroupOptionsByEntityType** | Pointer to [**map[string][]RoleGroupOption**](array.md) | RoleGroupOptionsByEntityType is a read-only capability map keyed by EntityType. Set by the GetNotificationConfigInfo handler from the package constant RoleGroupOptionsByEntityType. Drives the FE&#39;s \&quot;+ Add dynamic recipient ▾ → Role Group ▸\&quot; branch. Ignored on inbound (PATCH) requests. | [optional] 
**SupportSlackChannelID** | Pointer to **string** | ID of slack channel for suger customer support | [optional] 
**WebhookProductWhitelist** | Pointer to **[]string** | The product whitelist (suger Product Id) for the webhook notification. If the product is not in the whitelist, the notification will be sent via webhook. | [optional] 

## Methods

### NewNotificationConfigInfo

`func NewNotificationConfigInfo() *NotificationConfigInfo`

NewNotificationConfigInfo instantiates a new NotificationConfigInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNotificationConfigInfoWithDefaults

`func NewNotificationConfigInfoWithDefaults() *NotificationConfigInfo`

NewNotificationConfigInfoWithDefaults instantiates a new NotificationConfigInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAllEmailNotificationScopes

`func (o *NotificationConfigInfo) GetAllEmailNotificationScopes() []NotificationScope`

GetAllEmailNotificationScopes returns the AllEmailNotificationScopes field if non-nil, zero value otherwise.

### GetAllEmailNotificationScopesOk

`func (o *NotificationConfigInfo) GetAllEmailNotificationScopesOk() (*[]NotificationScope, bool)`

GetAllEmailNotificationScopesOk returns a tuple with the AllEmailNotificationScopes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllEmailNotificationScopes

`func (o *NotificationConfigInfo) SetAllEmailNotificationScopes(v []NotificationScope)`

SetAllEmailNotificationScopes sets AllEmailNotificationScopes field to given value.

### HasAllEmailNotificationScopes

`func (o *NotificationConfigInfo) HasAllEmailNotificationScopes() bool`

HasAllEmailNotificationScopes returns a boolean if a field has been set.

### GetCrmFieldOptionsByCrm

`func (o *NotificationConfigInfo) GetCrmFieldOptionsByCrm() map[string][]CrmFieldOption`

GetCrmFieldOptionsByCrm returns the CrmFieldOptionsByCrm field if non-nil, zero value otherwise.

### GetCrmFieldOptionsByCrmOk

`func (o *NotificationConfigInfo) GetCrmFieldOptionsByCrmOk() (*map[string][]CrmFieldOption, bool)`

GetCrmFieldOptionsByCrmOk returns a tuple with the CrmFieldOptionsByCrm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrmFieldOptionsByCrm

`func (o *NotificationConfigInfo) SetCrmFieldOptionsByCrm(v map[string][]CrmFieldOption)`

SetCrmFieldOptionsByCrm sets CrmFieldOptionsByCrm field to given value.

### HasCrmFieldOptionsByCrm

`func (o *NotificationConfigInfo) HasCrmFieldOptionsByCrm() bool`

HasCrmFieldOptionsByCrm returns a boolean if a field has been set.

### GetDaysToExpireSoonOfferWorkflowNotification

`func (o *NotificationConfigInfo) GetDaysToExpireSoonOfferWorkflowNotification() int32`

GetDaysToExpireSoonOfferWorkflowNotification returns the DaysToExpireSoonOfferWorkflowNotification field if non-nil, zero value otherwise.

### GetDaysToExpireSoonOfferWorkflowNotificationOk

`func (o *NotificationConfigInfo) GetDaysToExpireSoonOfferWorkflowNotificationOk() (*int32, bool)`

GetDaysToExpireSoonOfferWorkflowNotificationOk returns a tuple with the DaysToExpireSoonOfferWorkflowNotification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDaysToExpireSoonOfferWorkflowNotification

`func (o *NotificationConfigInfo) SetDaysToExpireSoonOfferWorkflowNotification(v int32)`

SetDaysToExpireSoonOfferWorkflowNotification sets DaysToExpireSoonOfferWorkflowNotification field to given value.

### HasDaysToExpireSoonOfferWorkflowNotification

`func (o *NotificationConfigInfo) HasDaysToExpireSoonOfferWorkflowNotification() bool`

HasDaysToExpireSoonOfferWorkflowNotification returns a boolean if a field has been set.

### GetDefaultSenderEmail

`func (o *NotificationConfigInfo) GetDefaultSenderEmail() string`

GetDefaultSenderEmail returns the DefaultSenderEmail field if non-nil, zero value otherwise.

### GetDefaultSenderEmailOk

`func (o *NotificationConfigInfo) GetDefaultSenderEmailOk() (*string, bool)`

GetDefaultSenderEmailOk returns a tuple with the DefaultSenderEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultSenderEmail

`func (o *NotificationConfigInfo) SetDefaultSenderEmail(v string)`

SetDefaultSenderEmail sets DefaultSenderEmail field to given value.

### HasDefaultSenderEmail

`func (o *NotificationConfigInfo) HasDefaultSenderEmail() bool`

HasDefaultSenderEmail returns a boolean if a field has been set.

### GetDisableEmailNotificationOnOfferReady

`func (o *NotificationConfigInfo) GetDisableEmailNotificationOnOfferReady() bool`

GetDisableEmailNotificationOnOfferReady returns the DisableEmailNotificationOnOfferReady field if non-nil, zero value otherwise.

### GetDisableEmailNotificationOnOfferReadyOk

`func (o *NotificationConfigInfo) GetDisableEmailNotificationOnOfferReadyOk() (*bool, bool)`

GetDisableEmailNotificationOnOfferReadyOk returns a tuple with the DisableEmailNotificationOnOfferReady field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisableEmailNotificationOnOfferReady

`func (o *NotificationConfigInfo) SetDisableEmailNotificationOnOfferReady(v bool)`

SetDisableEmailNotificationOnOfferReady sets DisableEmailNotificationOnOfferReady field to given value.

### HasDisableEmailNotificationOnOfferReady

`func (o *NotificationConfigInfo) HasDisableEmailNotificationOnOfferReady() bool`

HasDisableEmailNotificationOnOfferReady returns a boolean if a field has been set.

### GetEmailNotificationScopeEventConfigs

`func (o *NotificationConfigInfo) GetEmailNotificationScopeEventConfigs() map[string]EmailNotificationScopeEventConfig`

GetEmailNotificationScopeEventConfigs returns the EmailNotificationScopeEventConfigs field if non-nil, zero value otherwise.

### GetEmailNotificationScopeEventConfigsOk

`func (o *NotificationConfigInfo) GetEmailNotificationScopeEventConfigsOk() (*map[string]EmailNotificationScopeEventConfig, bool)`

GetEmailNotificationScopeEventConfigsOk returns a tuple with the EmailNotificationScopeEventConfigs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailNotificationScopeEventConfigs

`func (o *NotificationConfigInfo) SetEmailNotificationScopeEventConfigs(v map[string]EmailNotificationScopeEventConfig)`

SetEmailNotificationScopeEventConfigs sets EmailNotificationScopeEventConfigs field to given value.

### HasEmailNotificationScopeEventConfigs

`func (o *NotificationConfigInfo) HasEmailNotificationScopeEventConfigs() bool`

HasEmailNotificationScopeEventConfigs returns a boolean if a field has been set.

### GetEnableEmailNotification

`func (o *NotificationConfigInfo) GetEnableEmailNotification() bool`

GetEnableEmailNotification returns the EnableEmailNotification field if non-nil, zero value otherwise.

### GetEnableEmailNotificationOk

`func (o *NotificationConfigInfo) GetEnableEmailNotificationOk() (*bool, bool)`

GetEnableEmailNotificationOk returns a tuple with the EnableEmailNotification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableEmailNotification

`func (o *NotificationConfigInfo) SetEnableEmailNotification(v bool)`

SetEnableEmailNotification sets EnableEmailNotification field to given value.

### HasEnableEmailNotification

`func (o *NotificationConfigInfo) HasEnableEmailNotification() bool`

HasEnableEmailNotification returns a boolean if a field has been set.

### GetEnableExpireSoonOfferWorkflowNotification

`func (o *NotificationConfigInfo) GetEnableExpireSoonOfferWorkflowNotification() bool`

GetEnableExpireSoonOfferWorkflowNotification returns the EnableExpireSoonOfferWorkflowNotification field if non-nil, zero value otherwise.

### GetEnableExpireSoonOfferWorkflowNotificationOk

`func (o *NotificationConfigInfo) GetEnableExpireSoonOfferWorkflowNotificationOk() (*bool, bool)`

GetEnableExpireSoonOfferWorkflowNotificationOk returns a tuple with the EnableExpireSoonOfferWorkflowNotification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableExpireSoonOfferWorkflowNotification

`func (o *NotificationConfigInfo) SetEnableExpireSoonOfferWorkflowNotification(v bool)`

SetEnableExpireSoonOfferWorkflowNotification sets EnableExpireSoonOfferWorkflowNotification field to given value.

### HasEnableExpireSoonOfferWorkflowNotification

`func (o *NotificationConfigInfo) HasEnableExpireSoonOfferWorkflowNotification() bool`

HasEnableExpireSoonOfferWorkflowNotification returns a boolean if a field has been set.

### GetEnableWebhookNotification

`func (o *NotificationConfigInfo) GetEnableWebhookNotification() bool`

GetEnableWebhookNotification returns the EnableWebhookNotification field if non-nil, zero value otherwise.

### GetEnableWebhookNotificationOk

`func (o *NotificationConfigInfo) GetEnableWebhookNotificationOk() (*bool, bool)`

GetEnableWebhookNotificationOk returns a tuple with the EnableWebhookNotification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableWebhookNotification

`func (o *NotificationConfigInfo) SetEnableWebhookNotification(v bool)`

SetEnableWebhookNotification sets EnableWebhookNotification field to given value.

### HasEnableWebhookNotification

`func (o *NotificationConfigInfo) HasEnableWebhookNotification() bool`

HasEnableWebhookNotification returns a boolean if a field has been set.

### GetEntityFieldOptions

`func (o *NotificationConfigInfo) GetEntityFieldOptions() map[string][]EntityFieldOption`

GetEntityFieldOptions returns the EntityFieldOptions field if non-nil, zero value otherwise.

### GetEntityFieldOptionsOk

`func (o *NotificationConfigInfo) GetEntityFieldOptionsOk() (*map[string][]EntityFieldOption, bool)`

GetEntityFieldOptionsOk returns a tuple with the EntityFieldOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntityFieldOptions

`func (o *NotificationConfigInfo) SetEntityFieldOptions(v map[string][]EntityFieldOption)`

SetEntityFieldOptions sets EntityFieldOptions field to given value.

### HasEntityFieldOptions

`func (o *NotificationConfigInfo) HasEntityFieldOptions() bool`

HasEntityFieldOptions returns a boolean if a field has been set.

### GetFoursSenderEmail

`func (o *NotificationConfigInfo) GetFoursSenderEmail() string`

GetFoursSenderEmail returns the FoursSenderEmail field if non-nil, zero value otherwise.

### GetFoursSenderEmailOk

`func (o *NotificationConfigInfo) GetFoursSenderEmailOk() (*string, bool)`

GetFoursSenderEmailOk returns a tuple with the FoursSenderEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFoursSenderEmail

`func (o *NotificationConfigInfo) SetFoursSenderEmail(v string)`

SetFoursSenderEmail sets FoursSenderEmail field to given value.

### HasFoursSenderEmail

`func (o *NotificationConfigInfo) HasFoursSenderEmail() bool`

HasFoursSenderEmail returns a boolean if a field has been set.

### GetRoleGroupOptionsByEntityType

`func (o *NotificationConfigInfo) GetRoleGroupOptionsByEntityType() map[string][]RoleGroupOption`

GetRoleGroupOptionsByEntityType returns the RoleGroupOptionsByEntityType field if non-nil, zero value otherwise.

### GetRoleGroupOptionsByEntityTypeOk

`func (o *NotificationConfigInfo) GetRoleGroupOptionsByEntityTypeOk() (*map[string][]RoleGroupOption, bool)`

GetRoleGroupOptionsByEntityTypeOk returns a tuple with the RoleGroupOptionsByEntityType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoleGroupOptionsByEntityType

`func (o *NotificationConfigInfo) SetRoleGroupOptionsByEntityType(v map[string][]RoleGroupOption)`

SetRoleGroupOptionsByEntityType sets RoleGroupOptionsByEntityType field to given value.

### HasRoleGroupOptionsByEntityType

`func (o *NotificationConfigInfo) HasRoleGroupOptionsByEntityType() bool`

HasRoleGroupOptionsByEntityType returns a boolean if a field has been set.

### GetSupportSlackChannelID

`func (o *NotificationConfigInfo) GetSupportSlackChannelID() string`

GetSupportSlackChannelID returns the SupportSlackChannelID field if non-nil, zero value otherwise.

### GetSupportSlackChannelIDOk

`func (o *NotificationConfigInfo) GetSupportSlackChannelIDOk() (*string, bool)`

GetSupportSlackChannelIDOk returns a tuple with the SupportSlackChannelID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportSlackChannelID

`func (o *NotificationConfigInfo) SetSupportSlackChannelID(v string)`

SetSupportSlackChannelID sets SupportSlackChannelID field to given value.

### HasSupportSlackChannelID

`func (o *NotificationConfigInfo) HasSupportSlackChannelID() bool`

HasSupportSlackChannelID returns a boolean if a field has been set.

### GetWebhookProductWhitelist

`func (o *NotificationConfigInfo) GetWebhookProductWhitelist() []string`

GetWebhookProductWhitelist returns the WebhookProductWhitelist field if non-nil, zero value otherwise.

### GetWebhookProductWhitelistOk

`func (o *NotificationConfigInfo) GetWebhookProductWhitelistOk() (*[]string, bool)`

GetWebhookProductWhitelistOk returns a tuple with the WebhookProductWhitelist field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookProductWhitelist

`func (o *NotificationConfigInfo) SetWebhookProductWhitelist(v []string)`

SetWebhookProductWhitelist sets WebhookProductWhitelist field to given value.

### HasWebhookProductWhitelist

`func (o *NotificationConfigInfo) HasWebhookProductWhitelist() bool`

HasWebhookProductWhitelist returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


