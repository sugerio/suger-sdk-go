# StructsCosellFillerFieldMappingInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AoMirroringConfig** | Pointer to [**StructsCosellAOMirroringConfig**](StructsCosellAOMirroringConfig.md) |  | [optional] 
**AutoAcceptEnabled** | Pointer to **bool** | options for AutoAccept referrals from partner (inbound) Deprecated | [optional] 
**AutoCreateInboundContact** | Pointer to **bool** |  | [optional] 
**AutoDeleteEnabled** | Pointer to **bool** | options for AutoDelete rejected referrals (outbound) Deprecated | [optional] 
**AutoEnrichOutboundReferral** | Pointer to **bool** | AutoEnrichOutboundReferral is the option to auto-enrich the outbound referrals by the enrichment service. | [optional] 
**AutoShare** | Pointer to [**StructsCosellAutoShareConfig**](StructsCosellAutoShareConfig.md) |  | [optional] 
**AutoUpdateAccount** | Pointer to [**StructsCosellAutoUpdateAccountConfig**](StructsCosellAutoUpdateAccountConfig.md) | options for AutoUpdate salesforce account upon some condition | [optional] 
**AutoUpdateContact** | Pointer to [**StructsCosellAutoUpdateContactConfig**](StructsCosellAutoUpdateContactConfig.md) | options for AutoUpdate salesforce contact when AWS contacts are available | [optional] 
**AutoUpdateOpportunity** | Pointer to [**StructsCosellAutoUpdateOppConfig**](StructsCosellAutoUpdateOppConfig.md) | options for AutoUpdate salesforce opportunity upon some condition | [optional] 
**Fillers** | Pointer to **[]map[string]interface{}** |  | [optional] 
**PreAcceptanceWebhook** | Pointer to **string** | PreAcceptanceWebhook is the webhook URL to call before accepting the inbound referral. Inbound referrals from Microsoft Partner Center may miss some fields, such as team member, deal value, etc. Without populating them first, the referral acceptance is impossible. And in the async mode where the referral acceptance is triggered by a SFDC flow, we need to rely on this highly customizable webhook to populate the missing fields first. | [optional] 

## Methods

### NewStructsCosellFillerFieldMappingInfo

`func NewStructsCosellFillerFieldMappingInfo() *StructsCosellFillerFieldMappingInfo`

NewStructsCosellFillerFieldMappingInfo instantiates a new StructsCosellFillerFieldMappingInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStructsCosellFillerFieldMappingInfoWithDefaults

`func NewStructsCosellFillerFieldMappingInfoWithDefaults() *StructsCosellFillerFieldMappingInfo`

NewStructsCosellFillerFieldMappingInfoWithDefaults instantiates a new StructsCosellFillerFieldMappingInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAoMirroringConfig

`func (o *StructsCosellFillerFieldMappingInfo) GetAoMirroringConfig() StructsCosellAOMirroringConfig`

GetAoMirroringConfig returns the AoMirroringConfig field if non-nil, zero value otherwise.

### GetAoMirroringConfigOk

`func (o *StructsCosellFillerFieldMappingInfo) GetAoMirroringConfigOk() (*StructsCosellAOMirroringConfig, bool)`

GetAoMirroringConfigOk returns a tuple with the AoMirroringConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAoMirroringConfig

`func (o *StructsCosellFillerFieldMappingInfo) SetAoMirroringConfig(v StructsCosellAOMirroringConfig)`

SetAoMirroringConfig sets AoMirroringConfig field to given value.

### HasAoMirroringConfig

`func (o *StructsCosellFillerFieldMappingInfo) HasAoMirroringConfig() bool`

HasAoMirroringConfig returns a boolean if a field has been set.

### GetAutoAcceptEnabled

`func (o *StructsCosellFillerFieldMappingInfo) GetAutoAcceptEnabled() bool`

GetAutoAcceptEnabled returns the AutoAcceptEnabled field if non-nil, zero value otherwise.

### GetAutoAcceptEnabledOk

`func (o *StructsCosellFillerFieldMappingInfo) GetAutoAcceptEnabledOk() (*bool, bool)`

GetAutoAcceptEnabledOk returns a tuple with the AutoAcceptEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoAcceptEnabled

`func (o *StructsCosellFillerFieldMappingInfo) SetAutoAcceptEnabled(v bool)`

SetAutoAcceptEnabled sets AutoAcceptEnabled field to given value.

### HasAutoAcceptEnabled

`func (o *StructsCosellFillerFieldMappingInfo) HasAutoAcceptEnabled() bool`

HasAutoAcceptEnabled returns a boolean if a field has been set.

### GetAutoCreateInboundContact

`func (o *StructsCosellFillerFieldMappingInfo) GetAutoCreateInboundContact() bool`

GetAutoCreateInboundContact returns the AutoCreateInboundContact field if non-nil, zero value otherwise.

### GetAutoCreateInboundContactOk

`func (o *StructsCosellFillerFieldMappingInfo) GetAutoCreateInboundContactOk() (*bool, bool)`

GetAutoCreateInboundContactOk returns a tuple with the AutoCreateInboundContact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoCreateInboundContact

`func (o *StructsCosellFillerFieldMappingInfo) SetAutoCreateInboundContact(v bool)`

SetAutoCreateInboundContact sets AutoCreateInboundContact field to given value.

### HasAutoCreateInboundContact

`func (o *StructsCosellFillerFieldMappingInfo) HasAutoCreateInboundContact() bool`

HasAutoCreateInboundContact returns a boolean if a field has been set.

### GetAutoDeleteEnabled

`func (o *StructsCosellFillerFieldMappingInfo) GetAutoDeleteEnabled() bool`

GetAutoDeleteEnabled returns the AutoDeleteEnabled field if non-nil, zero value otherwise.

### GetAutoDeleteEnabledOk

`func (o *StructsCosellFillerFieldMappingInfo) GetAutoDeleteEnabledOk() (*bool, bool)`

GetAutoDeleteEnabledOk returns a tuple with the AutoDeleteEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoDeleteEnabled

`func (o *StructsCosellFillerFieldMappingInfo) SetAutoDeleteEnabled(v bool)`

SetAutoDeleteEnabled sets AutoDeleteEnabled field to given value.

### HasAutoDeleteEnabled

`func (o *StructsCosellFillerFieldMappingInfo) HasAutoDeleteEnabled() bool`

HasAutoDeleteEnabled returns a boolean if a field has been set.

### GetAutoEnrichOutboundReferral

`func (o *StructsCosellFillerFieldMappingInfo) GetAutoEnrichOutboundReferral() bool`

GetAutoEnrichOutboundReferral returns the AutoEnrichOutboundReferral field if non-nil, zero value otherwise.

### GetAutoEnrichOutboundReferralOk

`func (o *StructsCosellFillerFieldMappingInfo) GetAutoEnrichOutboundReferralOk() (*bool, bool)`

GetAutoEnrichOutboundReferralOk returns a tuple with the AutoEnrichOutboundReferral field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoEnrichOutboundReferral

`func (o *StructsCosellFillerFieldMappingInfo) SetAutoEnrichOutboundReferral(v bool)`

SetAutoEnrichOutboundReferral sets AutoEnrichOutboundReferral field to given value.

### HasAutoEnrichOutboundReferral

`func (o *StructsCosellFillerFieldMappingInfo) HasAutoEnrichOutboundReferral() bool`

HasAutoEnrichOutboundReferral returns a boolean if a field has been set.

### GetAutoShare

`func (o *StructsCosellFillerFieldMappingInfo) GetAutoShare() StructsCosellAutoShareConfig`

GetAutoShare returns the AutoShare field if non-nil, zero value otherwise.

### GetAutoShareOk

`func (o *StructsCosellFillerFieldMappingInfo) GetAutoShareOk() (*StructsCosellAutoShareConfig, bool)`

GetAutoShareOk returns a tuple with the AutoShare field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoShare

`func (o *StructsCosellFillerFieldMappingInfo) SetAutoShare(v StructsCosellAutoShareConfig)`

SetAutoShare sets AutoShare field to given value.

### HasAutoShare

`func (o *StructsCosellFillerFieldMappingInfo) HasAutoShare() bool`

HasAutoShare returns a boolean if a field has been set.

### GetAutoUpdateAccount

`func (o *StructsCosellFillerFieldMappingInfo) GetAutoUpdateAccount() StructsCosellAutoUpdateAccountConfig`

GetAutoUpdateAccount returns the AutoUpdateAccount field if non-nil, zero value otherwise.

### GetAutoUpdateAccountOk

`func (o *StructsCosellFillerFieldMappingInfo) GetAutoUpdateAccountOk() (*StructsCosellAutoUpdateAccountConfig, bool)`

GetAutoUpdateAccountOk returns a tuple with the AutoUpdateAccount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoUpdateAccount

`func (o *StructsCosellFillerFieldMappingInfo) SetAutoUpdateAccount(v StructsCosellAutoUpdateAccountConfig)`

SetAutoUpdateAccount sets AutoUpdateAccount field to given value.

### HasAutoUpdateAccount

`func (o *StructsCosellFillerFieldMappingInfo) HasAutoUpdateAccount() bool`

HasAutoUpdateAccount returns a boolean if a field has been set.

### GetAutoUpdateContact

`func (o *StructsCosellFillerFieldMappingInfo) GetAutoUpdateContact() StructsCosellAutoUpdateContactConfig`

GetAutoUpdateContact returns the AutoUpdateContact field if non-nil, zero value otherwise.

### GetAutoUpdateContactOk

`func (o *StructsCosellFillerFieldMappingInfo) GetAutoUpdateContactOk() (*StructsCosellAutoUpdateContactConfig, bool)`

GetAutoUpdateContactOk returns a tuple with the AutoUpdateContact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoUpdateContact

`func (o *StructsCosellFillerFieldMappingInfo) SetAutoUpdateContact(v StructsCosellAutoUpdateContactConfig)`

SetAutoUpdateContact sets AutoUpdateContact field to given value.

### HasAutoUpdateContact

`func (o *StructsCosellFillerFieldMappingInfo) HasAutoUpdateContact() bool`

HasAutoUpdateContact returns a boolean if a field has been set.

### GetAutoUpdateOpportunity

`func (o *StructsCosellFillerFieldMappingInfo) GetAutoUpdateOpportunity() StructsCosellAutoUpdateOppConfig`

GetAutoUpdateOpportunity returns the AutoUpdateOpportunity field if non-nil, zero value otherwise.

### GetAutoUpdateOpportunityOk

`func (o *StructsCosellFillerFieldMappingInfo) GetAutoUpdateOpportunityOk() (*StructsCosellAutoUpdateOppConfig, bool)`

GetAutoUpdateOpportunityOk returns a tuple with the AutoUpdateOpportunity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoUpdateOpportunity

`func (o *StructsCosellFillerFieldMappingInfo) SetAutoUpdateOpportunity(v StructsCosellAutoUpdateOppConfig)`

SetAutoUpdateOpportunity sets AutoUpdateOpportunity field to given value.

### HasAutoUpdateOpportunity

`func (o *StructsCosellFillerFieldMappingInfo) HasAutoUpdateOpportunity() bool`

HasAutoUpdateOpportunity returns a boolean if a field has been set.

### GetFillers

`func (o *StructsCosellFillerFieldMappingInfo) GetFillers() []map[string]interface{}`

GetFillers returns the Fillers field if non-nil, zero value otherwise.

### GetFillersOk

`func (o *StructsCosellFillerFieldMappingInfo) GetFillersOk() (*[]map[string]interface{}, bool)`

GetFillersOk returns a tuple with the Fillers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFillers

`func (o *StructsCosellFillerFieldMappingInfo) SetFillers(v []map[string]interface{})`

SetFillers sets Fillers field to given value.

### HasFillers

`func (o *StructsCosellFillerFieldMappingInfo) HasFillers() bool`

HasFillers returns a boolean if a field has been set.

### GetPreAcceptanceWebhook

`func (o *StructsCosellFillerFieldMappingInfo) GetPreAcceptanceWebhook() string`

GetPreAcceptanceWebhook returns the PreAcceptanceWebhook field if non-nil, zero value otherwise.

### GetPreAcceptanceWebhookOk

`func (o *StructsCosellFillerFieldMappingInfo) GetPreAcceptanceWebhookOk() (*string, bool)`

GetPreAcceptanceWebhookOk returns a tuple with the PreAcceptanceWebhook field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreAcceptanceWebhook

`func (o *StructsCosellFillerFieldMappingInfo) SetPreAcceptanceWebhook(v string)`

SetPreAcceptanceWebhook sets PreAcceptanceWebhook field to given value.

### HasPreAcceptanceWebhook

`func (o *StructsCosellFillerFieldMappingInfo) HasPreAcceptanceWebhook() bool`

HasPreAcceptanceWebhook returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


