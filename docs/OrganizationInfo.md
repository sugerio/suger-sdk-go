# OrganizationInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AiBillingConfig** | Pointer to [**AIBillingConfig**](AIBillingConfig.md) | Store the AI billing configuration information of the organization. Used for Stripe-based AI usage billing. | [optional] 
**ClientSignupPageConfigInfo** | Pointer to [**ClientSignupPageConfigInfo**](ClientSignupPageConfigInfo.md) | Store the new client signup page configuration information of the organization. | [optional] 
**CosellAccountMappingConfigs** | Pointer to [**[]CosellAccountMappingConfig**](CosellAccountMappingConfig.md) | CosellAccountMappingConfigs store the per-CRM Account / Opportunity field-name overrides consumed by partner-contact-metrics and other PRM read paths. One entry per (organization, CrmPartner). Nil or absent entry for a partner ⇒ no override saved ⇒ all slots default to standard field names. See pkg/structs/cosell_mapping.go. | [optional] 
**CosellAgentBlockedTerms** | Pointer to **[]string** | CosellAgentBlockedTerms are terms this org&#39;s AI agents may never send to a cloud partner, on top of Suger&#39;s never-share list. Set by Suger staff, not part of the customer-editable agent settings. | [optional] 
**CosellAgentConfigInfo** | Pointer to [**StructsCosellAgentConfigInfo**](StructsCosellAgentConfigInfo.md) | CosellAgentConfigInfo is the Co-sell Agent settings (see CosellAgentConfigInfo). | [optional] 
**CosellConfigInfoV2** | Pointer to [**[]StructsCosellConfigInfo**](StructsCosellConfigInfo.md) | Store the cosell configuration information of the organization. | [optional] 
**CosellFillerConfigInfo** | Pointer to [**[]StructsCosellFillerConfigInfo**](StructsCosellFillerConfigInfo.md) | Store the cosell configuration fillers | [optional] 
**CosellIntelligenceConfigInfo** | Pointer to [**CosellIntelligenceConfigInfo**](CosellIntelligenceConfigInfo.md) | Store the cosell intelligence configuration information of the organization. | [optional] 
**CosellLeadEnrichmentConfigs** | Pointer to [**[]CosellLeadEnrichmentConfig**](CosellLeadEnrichmentConfig.md) | CosellLeadEnrichmentConfigs store the AWS lead-enrichment mappings (PE-11196): which CRM field or fixed value feeds each AWS lead input, the CRM-to-AWS industry translation, and the automation rule. One entry per (CrmPartner, SourceObject) — at most two, since a Salesforce Lead and a Salesforce Contact need separate mappings. Absent ⇒ the organization has not configured lead enrichment and the scheduled run skips it. See pkg/structs/cosell_lead_enrichment.go. | [optional] 
**FundingApplicationFieldMappingConfigInfo** | Pointer to [**[]StructsFundingApplicationFieldMappingConfigInfo**](StructsFundingApplicationFieldMappingConfigInfo.md) | Store funding application field mapping config info list. | [optional] 
**HiddenNavigationItems** | Pointer to [**[]StructsNavigationItemID**](StructsNavigationItemID.md) | HiddenNavigationItems lists the left-navigation entries the org&#39;s admin has hidden from the Service Quota panel. An entry renders only when its service is enabled AND it is not in this set; absent/empty means every entry of an enabled service is shown. Customer-writable (org admin) via PATCH /org/:orgId/navigationVisibility. See pkg/structs/navigation.go. | [optional] 
**NotificationConfigInfo** | Pointer to [**NotificationConfigInfo**](NotificationConfigInfo.md) | Store the notification configuration information of the organization. | [optional] 
**OfferFillerConfigInfos** | Pointer to [**[]OfferFillerConfigInfo**](OfferFillerConfigInfo.md) | Store the offer preview by field-mapping-v2 filler configs Deprecated | [optional] 
**OfferFillerCrmPartnerConfigInfos** | Pointer to [**map[string]OfferFillerCrmPartnerConfigInfo**](OfferFillerCrmPartnerConfigInfo.md) | Deprecated | [optional] 
**OnboardingInfo** | Pointer to [**OnboardingInfo**](OnboardingInfo.md) | Store the Get Started onboarding intent + notification markers. Completion state is never stored — it is derived (see OnboardingStatus). | [optional] 
**OrganizationConfigInfo** | Pointer to [**OrganizationConfigInfo**](OrganizationConfigInfo.md) | Store the basic configuration information of the organization. | [optional] 
**PrivateOfferConfigInfo** | Pointer to [**PrivateOfferConfigInfo**](PrivateOfferConfigInfo.md) | Store the private offer configuration information of the organization. TODO: migrate the OfferFillerConfigInfos &amp; OfferFillerCrmPartnerConfigInfos to PrivateOfferConfigInfo. | [optional] 
**SsoConfigInfo** | Pointer to [**SSOConfigInfo**](SSOConfigInfo.md) | Store the SSO configuration information of the organization. | [optional] 
**Subdomains** | Pointer to **[]string** | Subdomains are a PARTNER org&#39;s other email domains (e.g. thinkahead.com for ahead.com), PE-12922. Each is treated as the org&#39;s own email domain when people are matched to it, and belongs to one org across Suger. Only Suger support adds one, by approving an ADD_ORGANIZATION_SUBDOMAIN manage request (prmshared.AddOrgSubdomain); org admins cannot set them. | [optional] 
**UsageMeteringConfigInfo** | Pointer to [**UsageMeteringConfigInfo**](UsageMeteringConfigInfo.md) | Store the usage metering configuration information of the organization. | [optional] 

## Methods

### NewOrganizationInfo

`func NewOrganizationInfo() *OrganizationInfo`

NewOrganizationInfo instantiates a new OrganizationInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrganizationInfoWithDefaults

`func NewOrganizationInfoWithDefaults() *OrganizationInfo`

NewOrganizationInfoWithDefaults instantiates a new OrganizationInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAiBillingConfig

`func (o *OrganizationInfo) GetAiBillingConfig() AIBillingConfig`

GetAiBillingConfig returns the AiBillingConfig field if non-nil, zero value otherwise.

### GetAiBillingConfigOk

`func (o *OrganizationInfo) GetAiBillingConfigOk() (*AIBillingConfig, bool)`

GetAiBillingConfigOk returns a tuple with the AiBillingConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAiBillingConfig

`func (o *OrganizationInfo) SetAiBillingConfig(v AIBillingConfig)`

SetAiBillingConfig sets AiBillingConfig field to given value.

### HasAiBillingConfig

`func (o *OrganizationInfo) HasAiBillingConfig() bool`

HasAiBillingConfig returns a boolean if a field has been set.

### GetClientSignupPageConfigInfo

`func (o *OrganizationInfo) GetClientSignupPageConfigInfo() ClientSignupPageConfigInfo`

GetClientSignupPageConfigInfo returns the ClientSignupPageConfigInfo field if non-nil, zero value otherwise.

### GetClientSignupPageConfigInfoOk

`func (o *OrganizationInfo) GetClientSignupPageConfigInfoOk() (*ClientSignupPageConfigInfo, bool)`

GetClientSignupPageConfigInfoOk returns a tuple with the ClientSignupPageConfigInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientSignupPageConfigInfo

`func (o *OrganizationInfo) SetClientSignupPageConfigInfo(v ClientSignupPageConfigInfo)`

SetClientSignupPageConfigInfo sets ClientSignupPageConfigInfo field to given value.

### HasClientSignupPageConfigInfo

`func (o *OrganizationInfo) HasClientSignupPageConfigInfo() bool`

HasClientSignupPageConfigInfo returns a boolean if a field has been set.

### GetCosellAccountMappingConfigs

`func (o *OrganizationInfo) GetCosellAccountMappingConfigs() []CosellAccountMappingConfig`

GetCosellAccountMappingConfigs returns the CosellAccountMappingConfigs field if non-nil, zero value otherwise.

### GetCosellAccountMappingConfigsOk

`func (o *OrganizationInfo) GetCosellAccountMappingConfigsOk() (*[]CosellAccountMappingConfig, bool)`

GetCosellAccountMappingConfigsOk returns a tuple with the CosellAccountMappingConfigs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCosellAccountMappingConfigs

`func (o *OrganizationInfo) SetCosellAccountMappingConfigs(v []CosellAccountMappingConfig)`

SetCosellAccountMappingConfigs sets CosellAccountMappingConfigs field to given value.

### HasCosellAccountMappingConfigs

`func (o *OrganizationInfo) HasCosellAccountMappingConfigs() bool`

HasCosellAccountMappingConfigs returns a boolean if a field has been set.

### GetCosellAgentBlockedTerms

`func (o *OrganizationInfo) GetCosellAgentBlockedTerms() []string`

GetCosellAgentBlockedTerms returns the CosellAgentBlockedTerms field if non-nil, zero value otherwise.

### GetCosellAgentBlockedTermsOk

`func (o *OrganizationInfo) GetCosellAgentBlockedTermsOk() (*[]string, bool)`

GetCosellAgentBlockedTermsOk returns a tuple with the CosellAgentBlockedTerms field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCosellAgentBlockedTerms

`func (o *OrganizationInfo) SetCosellAgentBlockedTerms(v []string)`

SetCosellAgentBlockedTerms sets CosellAgentBlockedTerms field to given value.

### HasCosellAgentBlockedTerms

`func (o *OrganizationInfo) HasCosellAgentBlockedTerms() bool`

HasCosellAgentBlockedTerms returns a boolean if a field has been set.

### GetCosellAgentConfigInfo

`func (o *OrganizationInfo) GetCosellAgentConfigInfo() StructsCosellAgentConfigInfo`

GetCosellAgentConfigInfo returns the CosellAgentConfigInfo field if non-nil, zero value otherwise.

### GetCosellAgentConfigInfoOk

`func (o *OrganizationInfo) GetCosellAgentConfigInfoOk() (*StructsCosellAgentConfigInfo, bool)`

GetCosellAgentConfigInfoOk returns a tuple with the CosellAgentConfigInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCosellAgentConfigInfo

`func (o *OrganizationInfo) SetCosellAgentConfigInfo(v StructsCosellAgentConfigInfo)`

SetCosellAgentConfigInfo sets CosellAgentConfigInfo field to given value.

### HasCosellAgentConfigInfo

`func (o *OrganizationInfo) HasCosellAgentConfigInfo() bool`

HasCosellAgentConfigInfo returns a boolean if a field has been set.

### GetCosellConfigInfoV2

`func (o *OrganizationInfo) GetCosellConfigInfoV2() []StructsCosellConfigInfo`

GetCosellConfigInfoV2 returns the CosellConfigInfoV2 field if non-nil, zero value otherwise.

### GetCosellConfigInfoV2Ok

`func (o *OrganizationInfo) GetCosellConfigInfoV2Ok() (*[]StructsCosellConfigInfo, bool)`

GetCosellConfigInfoV2Ok returns a tuple with the CosellConfigInfoV2 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCosellConfigInfoV2

`func (o *OrganizationInfo) SetCosellConfigInfoV2(v []StructsCosellConfigInfo)`

SetCosellConfigInfoV2 sets CosellConfigInfoV2 field to given value.

### HasCosellConfigInfoV2

`func (o *OrganizationInfo) HasCosellConfigInfoV2() bool`

HasCosellConfigInfoV2 returns a boolean if a field has been set.

### GetCosellFillerConfigInfo

`func (o *OrganizationInfo) GetCosellFillerConfigInfo() []StructsCosellFillerConfigInfo`

GetCosellFillerConfigInfo returns the CosellFillerConfigInfo field if non-nil, zero value otherwise.

### GetCosellFillerConfigInfoOk

`func (o *OrganizationInfo) GetCosellFillerConfigInfoOk() (*[]StructsCosellFillerConfigInfo, bool)`

GetCosellFillerConfigInfoOk returns a tuple with the CosellFillerConfigInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCosellFillerConfigInfo

`func (o *OrganizationInfo) SetCosellFillerConfigInfo(v []StructsCosellFillerConfigInfo)`

SetCosellFillerConfigInfo sets CosellFillerConfigInfo field to given value.

### HasCosellFillerConfigInfo

`func (o *OrganizationInfo) HasCosellFillerConfigInfo() bool`

HasCosellFillerConfigInfo returns a boolean if a field has been set.

### GetCosellIntelligenceConfigInfo

`func (o *OrganizationInfo) GetCosellIntelligenceConfigInfo() CosellIntelligenceConfigInfo`

GetCosellIntelligenceConfigInfo returns the CosellIntelligenceConfigInfo field if non-nil, zero value otherwise.

### GetCosellIntelligenceConfigInfoOk

`func (o *OrganizationInfo) GetCosellIntelligenceConfigInfoOk() (*CosellIntelligenceConfigInfo, bool)`

GetCosellIntelligenceConfigInfoOk returns a tuple with the CosellIntelligenceConfigInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCosellIntelligenceConfigInfo

`func (o *OrganizationInfo) SetCosellIntelligenceConfigInfo(v CosellIntelligenceConfigInfo)`

SetCosellIntelligenceConfigInfo sets CosellIntelligenceConfigInfo field to given value.

### HasCosellIntelligenceConfigInfo

`func (o *OrganizationInfo) HasCosellIntelligenceConfigInfo() bool`

HasCosellIntelligenceConfigInfo returns a boolean if a field has been set.

### GetCosellLeadEnrichmentConfigs

`func (o *OrganizationInfo) GetCosellLeadEnrichmentConfigs() []CosellLeadEnrichmentConfig`

GetCosellLeadEnrichmentConfigs returns the CosellLeadEnrichmentConfigs field if non-nil, zero value otherwise.

### GetCosellLeadEnrichmentConfigsOk

`func (o *OrganizationInfo) GetCosellLeadEnrichmentConfigsOk() (*[]CosellLeadEnrichmentConfig, bool)`

GetCosellLeadEnrichmentConfigsOk returns a tuple with the CosellLeadEnrichmentConfigs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCosellLeadEnrichmentConfigs

`func (o *OrganizationInfo) SetCosellLeadEnrichmentConfigs(v []CosellLeadEnrichmentConfig)`

SetCosellLeadEnrichmentConfigs sets CosellLeadEnrichmentConfigs field to given value.

### HasCosellLeadEnrichmentConfigs

`func (o *OrganizationInfo) HasCosellLeadEnrichmentConfigs() bool`

HasCosellLeadEnrichmentConfigs returns a boolean if a field has been set.

### GetFundingApplicationFieldMappingConfigInfo

`func (o *OrganizationInfo) GetFundingApplicationFieldMappingConfigInfo() []StructsFundingApplicationFieldMappingConfigInfo`

GetFundingApplicationFieldMappingConfigInfo returns the FundingApplicationFieldMappingConfigInfo field if non-nil, zero value otherwise.

### GetFundingApplicationFieldMappingConfigInfoOk

`func (o *OrganizationInfo) GetFundingApplicationFieldMappingConfigInfoOk() (*[]StructsFundingApplicationFieldMappingConfigInfo, bool)`

GetFundingApplicationFieldMappingConfigInfoOk returns a tuple with the FundingApplicationFieldMappingConfigInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFundingApplicationFieldMappingConfigInfo

`func (o *OrganizationInfo) SetFundingApplicationFieldMappingConfigInfo(v []StructsFundingApplicationFieldMappingConfigInfo)`

SetFundingApplicationFieldMappingConfigInfo sets FundingApplicationFieldMappingConfigInfo field to given value.

### HasFundingApplicationFieldMappingConfigInfo

`func (o *OrganizationInfo) HasFundingApplicationFieldMappingConfigInfo() bool`

HasFundingApplicationFieldMappingConfigInfo returns a boolean if a field has been set.

### GetHiddenNavigationItems

`func (o *OrganizationInfo) GetHiddenNavigationItems() []StructsNavigationItemID`

GetHiddenNavigationItems returns the HiddenNavigationItems field if non-nil, zero value otherwise.

### GetHiddenNavigationItemsOk

`func (o *OrganizationInfo) GetHiddenNavigationItemsOk() (*[]StructsNavigationItemID, bool)`

GetHiddenNavigationItemsOk returns a tuple with the HiddenNavigationItems field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHiddenNavigationItems

`func (o *OrganizationInfo) SetHiddenNavigationItems(v []StructsNavigationItemID)`

SetHiddenNavigationItems sets HiddenNavigationItems field to given value.

### HasHiddenNavigationItems

`func (o *OrganizationInfo) HasHiddenNavigationItems() bool`

HasHiddenNavigationItems returns a boolean if a field has been set.

### GetNotificationConfigInfo

`func (o *OrganizationInfo) GetNotificationConfigInfo() NotificationConfigInfo`

GetNotificationConfigInfo returns the NotificationConfigInfo field if non-nil, zero value otherwise.

### GetNotificationConfigInfoOk

`func (o *OrganizationInfo) GetNotificationConfigInfoOk() (*NotificationConfigInfo, bool)`

GetNotificationConfigInfoOk returns a tuple with the NotificationConfigInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotificationConfigInfo

`func (o *OrganizationInfo) SetNotificationConfigInfo(v NotificationConfigInfo)`

SetNotificationConfigInfo sets NotificationConfigInfo field to given value.

### HasNotificationConfigInfo

`func (o *OrganizationInfo) HasNotificationConfigInfo() bool`

HasNotificationConfigInfo returns a boolean if a field has been set.

### GetOfferFillerConfigInfos

`func (o *OrganizationInfo) GetOfferFillerConfigInfos() []OfferFillerConfigInfo`

GetOfferFillerConfigInfos returns the OfferFillerConfigInfos field if non-nil, zero value otherwise.

### GetOfferFillerConfigInfosOk

`func (o *OrganizationInfo) GetOfferFillerConfigInfosOk() (*[]OfferFillerConfigInfo, bool)`

GetOfferFillerConfigInfosOk returns a tuple with the OfferFillerConfigInfos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOfferFillerConfigInfos

`func (o *OrganizationInfo) SetOfferFillerConfigInfos(v []OfferFillerConfigInfo)`

SetOfferFillerConfigInfos sets OfferFillerConfigInfos field to given value.

### HasOfferFillerConfigInfos

`func (o *OrganizationInfo) HasOfferFillerConfigInfos() bool`

HasOfferFillerConfigInfos returns a boolean if a field has been set.

### GetOfferFillerCrmPartnerConfigInfos

`func (o *OrganizationInfo) GetOfferFillerCrmPartnerConfigInfos() map[string]OfferFillerCrmPartnerConfigInfo`

GetOfferFillerCrmPartnerConfigInfos returns the OfferFillerCrmPartnerConfigInfos field if non-nil, zero value otherwise.

### GetOfferFillerCrmPartnerConfigInfosOk

`func (o *OrganizationInfo) GetOfferFillerCrmPartnerConfigInfosOk() (*map[string]OfferFillerCrmPartnerConfigInfo, bool)`

GetOfferFillerCrmPartnerConfigInfosOk returns a tuple with the OfferFillerCrmPartnerConfigInfos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOfferFillerCrmPartnerConfigInfos

`func (o *OrganizationInfo) SetOfferFillerCrmPartnerConfigInfos(v map[string]OfferFillerCrmPartnerConfigInfo)`

SetOfferFillerCrmPartnerConfigInfos sets OfferFillerCrmPartnerConfigInfos field to given value.

### HasOfferFillerCrmPartnerConfigInfos

`func (o *OrganizationInfo) HasOfferFillerCrmPartnerConfigInfos() bool`

HasOfferFillerCrmPartnerConfigInfos returns a boolean if a field has been set.

### GetOnboardingInfo

`func (o *OrganizationInfo) GetOnboardingInfo() OnboardingInfo`

GetOnboardingInfo returns the OnboardingInfo field if non-nil, zero value otherwise.

### GetOnboardingInfoOk

`func (o *OrganizationInfo) GetOnboardingInfoOk() (*OnboardingInfo, bool)`

GetOnboardingInfoOk returns a tuple with the OnboardingInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnboardingInfo

`func (o *OrganizationInfo) SetOnboardingInfo(v OnboardingInfo)`

SetOnboardingInfo sets OnboardingInfo field to given value.

### HasOnboardingInfo

`func (o *OrganizationInfo) HasOnboardingInfo() bool`

HasOnboardingInfo returns a boolean if a field has been set.

### GetOrganizationConfigInfo

`func (o *OrganizationInfo) GetOrganizationConfigInfo() OrganizationConfigInfo`

GetOrganizationConfigInfo returns the OrganizationConfigInfo field if non-nil, zero value otherwise.

### GetOrganizationConfigInfoOk

`func (o *OrganizationInfo) GetOrganizationConfigInfoOk() (*OrganizationConfigInfo, bool)`

GetOrganizationConfigInfoOk returns a tuple with the OrganizationConfigInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationConfigInfo

`func (o *OrganizationInfo) SetOrganizationConfigInfo(v OrganizationConfigInfo)`

SetOrganizationConfigInfo sets OrganizationConfigInfo field to given value.

### HasOrganizationConfigInfo

`func (o *OrganizationInfo) HasOrganizationConfigInfo() bool`

HasOrganizationConfigInfo returns a boolean if a field has been set.

### GetPrivateOfferConfigInfo

`func (o *OrganizationInfo) GetPrivateOfferConfigInfo() PrivateOfferConfigInfo`

GetPrivateOfferConfigInfo returns the PrivateOfferConfigInfo field if non-nil, zero value otherwise.

### GetPrivateOfferConfigInfoOk

`func (o *OrganizationInfo) GetPrivateOfferConfigInfoOk() (*PrivateOfferConfigInfo, bool)`

GetPrivateOfferConfigInfoOk returns a tuple with the PrivateOfferConfigInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivateOfferConfigInfo

`func (o *OrganizationInfo) SetPrivateOfferConfigInfo(v PrivateOfferConfigInfo)`

SetPrivateOfferConfigInfo sets PrivateOfferConfigInfo field to given value.

### HasPrivateOfferConfigInfo

`func (o *OrganizationInfo) HasPrivateOfferConfigInfo() bool`

HasPrivateOfferConfigInfo returns a boolean if a field has been set.

### GetSsoConfigInfo

`func (o *OrganizationInfo) GetSsoConfigInfo() SSOConfigInfo`

GetSsoConfigInfo returns the SsoConfigInfo field if non-nil, zero value otherwise.

### GetSsoConfigInfoOk

`func (o *OrganizationInfo) GetSsoConfigInfoOk() (*SSOConfigInfo, bool)`

GetSsoConfigInfoOk returns a tuple with the SsoConfigInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSsoConfigInfo

`func (o *OrganizationInfo) SetSsoConfigInfo(v SSOConfigInfo)`

SetSsoConfigInfo sets SsoConfigInfo field to given value.

### HasSsoConfigInfo

`func (o *OrganizationInfo) HasSsoConfigInfo() bool`

HasSsoConfigInfo returns a boolean if a field has been set.

### GetSubdomains

`func (o *OrganizationInfo) GetSubdomains() []string`

GetSubdomains returns the Subdomains field if non-nil, zero value otherwise.

### GetSubdomainsOk

`func (o *OrganizationInfo) GetSubdomainsOk() (*[]string, bool)`

GetSubdomainsOk returns a tuple with the Subdomains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubdomains

`func (o *OrganizationInfo) SetSubdomains(v []string)`

SetSubdomains sets Subdomains field to given value.

### HasSubdomains

`func (o *OrganizationInfo) HasSubdomains() bool`

HasSubdomains returns a boolean if a field has been set.

### GetUsageMeteringConfigInfo

`func (o *OrganizationInfo) GetUsageMeteringConfigInfo() UsageMeteringConfigInfo`

GetUsageMeteringConfigInfo returns the UsageMeteringConfigInfo field if non-nil, zero value otherwise.

### GetUsageMeteringConfigInfoOk

`func (o *OrganizationInfo) GetUsageMeteringConfigInfoOk() (*UsageMeteringConfigInfo, bool)`

GetUsageMeteringConfigInfoOk returns a tuple with the UsageMeteringConfigInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageMeteringConfigInfo

`func (o *OrganizationInfo) SetUsageMeteringConfigInfo(v UsageMeteringConfigInfo)`

SetUsageMeteringConfigInfo sets UsageMeteringConfigInfo field to given value.

### HasUsageMeteringConfigInfo

`func (o *OrganizationInfo) HasUsageMeteringConfigInfo() bool`

HasUsageMeteringConfigInfo returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


