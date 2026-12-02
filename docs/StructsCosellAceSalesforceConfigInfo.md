# StructsCosellAceSalesforceConfigInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountAddressSyncMode** | Pointer to **string** |  | [optional] 
**AccountAddressType** | Pointer to **string** | shipping or billing | [optional] 
**AccountRecordType** | Pointer to **string** | options for \&quot;Customer Company\&quot; | [optional] 
**AceDefaultIndustry** | Pointer to **string** |  | [optional] 
**AceDefaultIndustryOther** | Pointer to **string** |  | [optional] 
**AutoShareConditions** | Pointer to **string** |  | [optional] 
**AutoShareEnabled** | Pointer to **bool** | options for AutoShare | [optional] 
**CloudPartnerDefaultValues** | Pointer to **map[string]interface{}** |  | [optional] 
**ContactRecordType** | Pointer to **string** | options for \&quot;Customer End User Contact\&quot; | [optional] 
**ContactRole** | Pointer to **string** |  | [optional] 
**ContactSyncMode** | Pointer to **string** |  | [optional] 
**CrmPartnerDefaultValues** | Pointer to **map[string]interface{}** | Default values. They take precedence over field mappings. | [optional] 
**CustomerContactSharingEnabled** | Pointer to **bool** | options for sharing contacts outbound | [optional] 
**Enabled** | Pointer to **bool** | Overall switch - nothing will be applied if not enabled. | [optional] 
**ExpectedMonthlyAwsRevenueFactor** | Pointer to **float32** | options for expectedMonthlyAwsRevenue Whatever field mapped to &#x60;expectedMonthlyAwsRevenue&#x60;, apply this factor on that field to auto-calculate the value. | [optional] 
**FieldMappings** | Pointer to [**[]StructsCosellFieldMapping**](StructsCosellFieldMapping.md) |  | [optional] 
**Hashtags** | Pointer to **[]string** | options for applying hashtags in the project title | [optional] 
**IsvPrimaryContactSharingEnabled** | Pointer to **bool** |  | [optional] 
**OpportunityRecordType** | Pointer to **string** |  | [optional] 
**SetCustomerContactAsPrimary** | Pointer to **bool** |  | [optional] 

## Methods

### NewStructsCosellAceSalesforceConfigInfo

`func NewStructsCosellAceSalesforceConfigInfo() *StructsCosellAceSalesforceConfigInfo`

NewStructsCosellAceSalesforceConfigInfo instantiates a new StructsCosellAceSalesforceConfigInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStructsCosellAceSalesforceConfigInfoWithDefaults

`func NewStructsCosellAceSalesforceConfigInfoWithDefaults() *StructsCosellAceSalesforceConfigInfo`

NewStructsCosellAceSalesforceConfigInfoWithDefaults instantiates a new StructsCosellAceSalesforceConfigInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountAddressSyncMode

`func (o *StructsCosellAceSalesforceConfigInfo) GetAccountAddressSyncMode() string`

GetAccountAddressSyncMode returns the AccountAddressSyncMode field if non-nil, zero value otherwise.

### GetAccountAddressSyncModeOk

`func (o *StructsCosellAceSalesforceConfigInfo) GetAccountAddressSyncModeOk() (*string, bool)`

GetAccountAddressSyncModeOk returns a tuple with the AccountAddressSyncMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountAddressSyncMode

`func (o *StructsCosellAceSalesforceConfigInfo) SetAccountAddressSyncMode(v string)`

SetAccountAddressSyncMode sets AccountAddressSyncMode field to given value.

### HasAccountAddressSyncMode

`func (o *StructsCosellAceSalesforceConfigInfo) HasAccountAddressSyncMode() bool`

HasAccountAddressSyncMode returns a boolean if a field has been set.

### GetAccountAddressType

`func (o *StructsCosellAceSalesforceConfigInfo) GetAccountAddressType() string`

GetAccountAddressType returns the AccountAddressType field if non-nil, zero value otherwise.

### GetAccountAddressTypeOk

`func (o *StructsCosellAceSalesforceConfigInfo) GetAccountAddressTypeOk() (*string, bool)`

GetAccountAddressTypeOk returns a tuple with the AccountAddressType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountAddressType

`func (o *StructsCosellAceSalesforceConfigInfo) SetAccountAddressType(v string)`

SetAccountAddressType sets AccountAddressType field to given value.

### HasAccountAddressType

`func (o *StructsCosellAceSalesforceConfigInfo) HasAccountAddressType() bool`

HasAccountAddressType returns a boolean if a field has been set.

### GetAccountRecordType

`func (o *StructsCosellAceSalesforceConfigInfo) GetAccountRecordType() string`

GetAccountRecordType returns the AccountRecordType field if non-nil, zero value otherwise.

### GetAccountRecordTypeOk

`func (o *StructsCosellAceSalesforceConfigInfo) GetAccountRecordTypeOk() (*string, bool)`

GetAccountRecordTypeOk returns a tuple with the AccountRecordType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountRecordType

`func (o *StructsCosellAceSalesforceConfigInfo) SetAccountRecordType(v string)`

SetAccountRecordType sets AccountRecordType field to given value.

### HasAccountRecordType

`func (o *StructsCosellAceSalesforceConfigInfo) HasAccountRecordType() bool`

HasAccountRecordType returns a boolean if a field has been set.

### GetAceDefaultIndustry

`func (o *StructsCosellAceSalesforceConfigInfo) GetAceDefaultIndustry() string`

GetAceDefaultIndustry returns the AceDefaultIndustry field if non-nil, zero value otherwise.

### GetAceDefaultIndustryOk

`func (o *StructsCosellAceSalesforceConfigInfo) GetAceDefaultIndustryOk() (*string, bool)`

GetAceDefaultIndustryOk returns a tuple with the AceDefaultIndustry field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAceDefaultIndustry

`func (o *StructsCosellAceSalesforceConfigInfo) SetAceDefaultIndustry(v string)`

SetAceDefaultIndustry sets AceDefaultIndustry field to given value.

### HasAceDefaultIndustry

`func (o *StructsCosellAceSalesforceConfigInfo) HasAceDefaultIndustry() bool`

HasAceDefaultIndustry returns a boolean if a field has been set.

### GetAceDefaultIndustryOther

`func (o *StructsCosellAceSalesforceConfigInfo) GetAceDefaultIndustryOther() string`

GetAceDefaultIndustryOther returns the AceDefaultIndustryOther field if non-nil, zero value otherwise.

### GetAceDefaultIndustryOtherOk

`func (o *StructsCosellAceSalesforceConfigInfo) GetAceDefaultIndustryOtherOk() (*string, bool)`

GetAceDefaultIndustryOtherOk returns a tuple with the AceDefaultIndustryOther field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAceDefaultIndustryOther

`func (o *StructsCosellAceSalesforceConfigInfo) SetAceDefaultIndustryOther(v string)`

SetAceDefaultIndustryOther sets AceDefaultIndustryOther field to given value.

### HasAceDefaultIndustryOther

`func (o *StructsCosellAceSalesforceConfigInfo) HasAceDefaultIndustryOther() bool`

HasAceDefaultIndustryOther returns a boolean if a field has been set.

### GetAutoShareConditions

`func (o *StructsCosellAceSalesforceConfigInfo) GetAutoShareConditions() string`

GetAutoShareConditions returns the AutoShareConditions field if non-nil, zero value otherwise.

### GetAutoShareConditionsOk

`func (o *StructsCosellAceSalesforceConfigInfo) GetAutoShareConditionsOk() (*string, bool)`

GetAutoShareConditionsOk returns a tuple with the AutoShareConditions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoShareConditions

`func (o *StructsCosellAceSalesforceConfigInfo) SetAutoShareConditions(v string)`

SetAutoShareConditions sets AutoShareConditions field to given value.

### HasAutoShareConditions

`func (o *StructsCosellAceSalesforceConfigInfo) HasAutoShareConditions() bool`

HasAutoShareConditions returns a boolean if a field has been set.

### GetAutoShareEnabled

`func (o *StructsCosellAceSalesforceConfigInfo) GetAutoShareEnabled() bool`

GetAutoShareEnabled returns the AutoShareEnabled field if non-nil, zero value otherwise.

### GetAutoShareEnabledOk

`func (o *StructsCosellAceSalesforceConfigInfo) GetAutoShareEnabledOk() (*bool, bool)`

GetAutoShareEnabledOk returns a tuple with the AutoShareEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoShareEnabled

`func (o *StructsCosellAceSalesforceConfigInfo) SetAutoShareEnabled(v bool)`

SetAutoShareEnabled sets AutoShareEnabled field to given value.

### HasAutoShareEnabled

`func (o *StructsCosellAceSalesforceConfigInfo) HasAutoShareEnabled() bool`

HasAutoShareEnabled returns a boolean if a field has been set.

### GetCloudPartnerDefaultValues

`func (o *StructsCosellAceSalesforceConfigInfo) GetCloudPartnerDefaultValues() map[string]interface{}`

GetCloudPartnerDefaultValues returns the CloudPartnerDefaultValues field if non-nil, zero value otherwise.

### GetCloudPartnerDefaultValuesOk

`func (o *StructsCosellAceSalesforceConfigInfo) GetCloudPartnerDefaultValuesOk() (*map[string]interface{}, bool)`

GetCloudPartnerDefaultValuesOk returns a tuple with the CloudPartnerDefaultValues field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudPartnerDefaultValues

`func (o *StructsCosellAceSalesforceConfigInfo) SetCloudPartnerDefaultValues(v map[string]interface{})`

SetCloudPartnerDefaultValues sets CloudPartnerDefaultValues field to given value.

### HasCloudPartnerDefaultValues

`func (o *StructsCosellAceSalesforceConfigInfo) HasCloudPartnerDefaultValues() bool`

HasCloudPartnerDefaultValues returns a boolean if a field has been set.

### GetContactRecordType

`func (o *StructsCosellAceSalesforceConfigInfo) GetContactRecordType() string`

GetContactRecordType returns the ContactRecordType field if non-nil, zero value otherwise.

### GetContactRecordTypeOk

`func (o *StructsCosellAceSalesforceConfigInfo) GetContactRecordTypeOk() (*string, bool)`

GetContactRecordTypeOk returns a tuple with the ContactRecordType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContactRecordType

`func (o *StructsCosellAceSalesforceConfigInfo) SetContactRecordType(v string)`

SetContactRecordType sets ContactRecordType field to given value.

### HasContactRecordType

`func (o *StructsCosellAceSalesforceConfigInfo) HasContactRecordType() bool`

HasContactRecordType returns a boolean if a field has been set.

### GetContactRole

`func (o *StructsCosellAceSalesforceConfigInfo) GetContactRole() string`

GetContactRole returns the ContactRole field if non-nil, zero value otherwise.

### GetContactRoleOk

`func (o *StructsCosellAceSalesforceConfigInfo) GetContactRoleOk() (*string, bool)`

GetContactRoleOk returns a tuple with the ContactRole field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContactRole

`func (o *StructsCosellAceSalesforceConfigInfo) SetContactRole(v string)`

SetContactRole sets ContactRole field to given value.

### HasContactRole

`func (o *StructsCosellAceSalesforceConfigInfo) HasContactRole() bool`

HasContactRole returns a boolean if a field has been set.

### GetContactSyncMode

`func (o *StructsCosellAceSalesforceConfigInfo) GetContactSyncMode() string`

GetContactSyncMode returns the ContactSyncMode field if non-nil, zero value otherwise.

### GetContactSyncModeOk

`func (o *StructsCosellAceSalesforceConfigInfo) GetContactSyncModeOk() (*string, bool)`

GetContactSyncModeOk returns a tuple with the ContactSyncMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContactSyncMode

`func (o *StructsCosellAceSalesforceConfigInfo) SetContactSyncMode(v string)`

SetContactSyncMode sets ContactSyncMode field to given value.

### HasContactSyncMode

`func (o *StructsCosellAceSalesforceConfigInfo) HasContactSyncMode() bool`

HasContactSyncMode returns a boolean if a field has been set.

### GetCrmPartnerDefaultValues

`func (o *StructsCosellAceSalesforceConfigInfo) GetCrmPartnerDefaultValues() map[string]interface{}`

GetCrmPartnerDefaultValues returns the CrmPartnerDefaultValues field if non-nil, zero value otherwise.

### GetCrmPartnerDefaultValuesOk

`func (o *StructsCosellAceSalesforceConfigInfo) GetCrmPartnerDefaultValuesOk() (*map[string]interface{}, bool)`

GetCrmPartnerDefaultValuesOk returns a tuple with the CrmPartnerDefaultValues field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrmPartnerDefaultValues

`func (o *StructsCosellAceSalesforceConfigInfo) SetCrmPartnerDefaultValues(v map[string]interface{})`

SetCrmPartnerDefaultValues sets CrmPartnerDefaultValues field to given value.

### HasCrmPartnerDefaultValues

`func (o *StructsCosellAceSalesforceConfigInfo) HasCrmPartnerDefaultValues() bool`

HasCrmPartnerDefaultValues returns a boolean if a field has been set.

### GetCustomerContactSharingEnabled

`func (o *StructsCosellAceSalesforceConfigInfo) GetCustomerContactSharingEnabled() bool`

GetCustomerContactSharingEnabled returns the CustomerContactSharingEnabled field if non-nil, zero value otherwise.

### GetCustomerContactSharingEnabledOk

`func (o *StructsCosellAceSalesforceConfigInfo) GetCustomerContactSharingEnabledOk() (*bool, bool)`

GetCustomerContactSharingEnabledOk returns a tuple with the CustomerContactSharingEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerContactSharingEnabled

`func (o *StructsCosellAceSalesforceConfigInfo) SetCustomerContactSharingEnabled(v bool)`

SetCustomerContactSharingEnabled sets CustomerContactSharingEnabled field to given value.

### HasCustomerContactSharingEnabled

`func (o *StructsCosellAceSalesforceConfigInfo) HasCustomerContactSharingEnabled() bool`

HasCustomerContactSharingEnabled returns a boolean if a field has been set.

### GetEnabled

`func (o *StructsCosellAceSalesforceConfigInfo) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *StructsCosellAceSalesforceConfigInfo) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *StructsCosellAceSalesforceConfigInfo) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *StructsCosellAceSalesforceConfigInfo) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetExpectedMonthlyAwsRevenueFactor

`func (o *StructsCosellAceSalesforceConfigInfo) GetExpectedMonthlyAwsRevenueFactor() float32`

GetExpectedMonthlyAwsRevenueFactor returns the ExpectedMonthlyAwsRevenueFactor field if non-nil, zero value otherwise.

### GetExpectedMonthlyAwsRevenueFactorOk

`func (o *StructsCosellAceSalesforceConfigInfo) GetExpectedMonthlyAwsRevenueFactorOk() (*float32, bool)`

GetExpectedMonthlyAwsRevenueFactorOk returns a tuple with the ExpectedMonthlyAwsRevenueFactor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpectedMonthlyAwsRevenueFactor

`func (o *StructsCosellAceSalesforceConfigInfo) SetExpectedMonthlyAwsRevenueFactor(v float32)`

SetExpectedMonthlyAwsRevenueFactor sets ExpectedMonthlyAwsRevenueFactor field to given value.

### HasExpectedMonthlyAwsRevenueFactor

`func (o *StructsCosellAceSalesforceConfigInfo) HasExpectedMonthlyAwsRevenueFactor() bool`

HasExpectedMonthlyAwsRevenueFactor returns a boolean if a field has been set.

### GetFieldMappings

`func (o *StructsCosellAceSalesforceConfigInfo) GetFieldMappings() []StructsCosellFieldMapping`

GetFieldMappings returns the FieldMappings field if non-nil, zero value otherwise.

### GetFieldMappingsOk

`func (o *StructsCosellAceSalesforceConfigInfo) GetFieldMappingsOk() (*[]StructsCosellFieldMapping, bool)`

GetFieldMappingsOk returns a tuple with the FieldMappings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFieldMappings

`func (o *StructsCosellAceSalesforceConfigInfo) SetFieldMappings(v []StructsCosellFieldMapping)`

SetFieldMappings sets FieldMappings field to given value.

### HasFieldMappings

`func (o *StructsCosellAceSalesforceConfigInfo) HasFieldMappings() bool`

HasFieldMappings returns a boolean if a field has been set.

### GetHashtags

`func (o *StructsCosellAceSalesforceConfigInfo) GetHashtags() []string`

GetHashtags returns the Hashtags field if non-nil, zero value otherwise.

### GetHashtagsOk

`func (o *StructsCosellAceSalesforceConfigInfo) GetHashtagsOk() (*[]string, bool)`

GetHashtagsOk returns a tuple with the Hashtags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHashtags

`func (o *StructsCosellAceSalesforceConfigInfo) SetHashtags(v []string)`

SetHashtags sets Hashtags field to given value.

### HasHashtags

`func (o *StructsCosellAceSalesforceConfigInfo) HasHashtags() bool`

HasHashtags returns a boolean if a field has been set.

### GetIsvPrimaryContactSharingEnabled

`func (o *StructsCosellAceSalesforceConfigInfo) GetIsvPrimaryContactSharingEnabled() bool`

GetIsvPrimaryContactSharingEnabled returns the IsvPrimaryContactSharingEnabled field if non-nil, zero value otherwise.

### GetIsvPrimaryContactSharingEnabledOk

`func (o *StructsCosellAceSalesforceConfigInfo) GetIsvPrimaryContactSharingEnabledOk() (*bool, bool)`

GetIsvPrimaryContactSharingEnabledOk returns a tuple with the IsvPrimaryContactSharingEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsvPrimaryContactSharingEnabled

`func (o *StructsCosellAceSalesforceConfigInfo) SetIsvPrimaryContactSharingEnabled(v bool)`

SetIsvPrimaryContactSharingEnabled sets IsvPrimaryContactSharingEnabled field to given value.

### HasIsvPrimaryContactSharingEnabled

`func (o *StructsCosellAceSalesforceConfigInfo) HasIsvPrimaryContactSharingEnabled() bool`

HasIsvPrimaryContactSharingEnabled returns a boolean if a field has been set.

### GetOpportunityRecordType

`func (o *StructsCosellAceSalesforceConfigInfo) GetOpportunityRecordType() string`

GetOpportunityRecordType returns the OpportunityRecordType field if non-nil, zero value otherwise.

### GetOpportunityRecordTypeOk

`func (o *StructsCosellAceSalesforceConfigInfo) GetOpportunityRecordTypeOk() (*string, bool)`

GetOpportunityRecordTypeOk returns a tuple with the OpportunityRecordType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpportunityRecordType

`func (o *StructsCosellAceSalesforceConfigInfo) SetOpportunityRecordType(v string)`

SetOpportunityRecordType sets OpportunityRecordType field to given value.

### HasOpportunityRecordType

`func (o *StructsCosellAceSalesforceConfigInfo) HasOpportunityRecordType() bool`

HasOpportunityRecordType returns a boolean if a field has been set.

### GetSetCustomerContactAsPrimary

`func (o *StructsCosellAceSalesforceConfigInfo) GetSetCustomerContactAsPrimary() bool`

GetSetCustomerContactAsPrimary returns the SetCustomerContactAsPrimary field if non-nil, zero value otherwise.

### GetSetCustomerContactAsPrimaryOk

`func (o *StructsCosellAceSalesforceConfigInfo) GetSetCustomerContactAsPrimaryOk() (*bool, bool)`

GetSetCustomerContactAsPrimaryOk returns a tuple with the SetCustomerContactAsPrimary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSetCustomerContactAsPrimary

`func (o *StructsCosellAceSalesforceConfigInfo) SetSetCustomerContactAsPrimary(v bool)`

SetSetCustomerContactAsPrimary sets SetCustomerContactAsPrimary field to given value.

### HasSetCustomerContactAsPrimary

`func (o *StructsCosellAceSalesforceConfigInfo) HasSetCustomerContactAsPrimary() bool`

HasSetCustomerContactAsPrimary returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


