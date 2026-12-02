# OrganizationConfigInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AiConfig** | Pointer to [**AIConfig**](AIConfig.md) | AIConfig is the org-level AI routing policy (an ordered allow-list of AI integrations + the Suger-fallback gate). nil means \&quot;use safe defaults\&quot;: no provider restriction, Suger fallback enabled. Readers must go through AIConfig.AllowsSugerFallback() to honour the nil-means-baseline default safely. | [optional] 
**Auth0OrganizationId** | Pointer to **string** | Auth0 Organization ID when using Auth0 Organizations (new SSO configuration) | [optional] 
**AuthProvider** | Pointer to [**AuthProvider**](AuthProvider.md) | Authentication provider. e.g., Auth0 | [optional] 
**EnableProductWhitelist** | Pointer to **bool** | Enable the product whitelist for the organization. | [optional] 
**EnableReseller** | Pointer to **bool** | Whether to enable reseller (CPPO-in) UI for the organization. When false (default), all \&quot;As Reseller\&quot; toggles, \&quot;Show Resale\&quot; toggles for CPPO-in products, and the \&quot;Received\&quot; tab on the Resale page are hidden. When true, the organization can act as a reseller and create CPPO-in offers. | [optional] 
**EnableSalesforceAwsFieldMappingV2** | Pointer to **bool** | Whether to use new filler filed mapping | [optional] 
**EnableSugerHookTrigger** | Pointer to **bool** | Whether to enable Suger hook trigger | [optional] 
**ProductWhitelist** | Pointer to **[]string** | The product whitelist for the organization. | [optional] 

## Methods

### NewOrganizationConfigInfo

`func NewOrganizationConfigInfo() *OrganizationConfigInfo`

NewOrganizationConfigInfo instantiates a new OrganizationConfigInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrganizationConfigInfoWithDefaults

`func NewOrganizationConfigInfoWithDefaults() *OrganizationConfigInfo`

NewOrganizationConfigInfoWithDefaults instantiates a new OrganizationConfigInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAiConfig

`func (o *OrganizationConfigInfo) GetAiConfig() AIConfig`

GetAiConfig returns the AiConfig field if non-nil, zero value otherwise.

### GetAiConfigOk

`func (o *OrganizationConfigInfo) GetAiConfigOk() (*AIConfig, bool)`

GetAiConfigOk returns a tuple with the AiConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAiConfig

`func (o *OrganizationConfigInfo) SetAiConfig(v AIConfig)`

SetAiConfig sets AiConfig field to given value.

### HasAiConfig

`func (o *OrganizationConfigInfo) HasAiConfig() bool`

HasAiConfig returns a boolean if a field has been set.

### GetAuth0OrganizationId

`func (o *OrganizationConfigInfo) GetAuth0OrganizationId() string`

GetAuth0OrganizationId returns the Auth0OrganizationId field if non-nil, zero value otherwise.

### GetAuth0OrganizationIdOk

`func (o *OrganizationConfigInfo) GetAuth0OrganizationIdOk() (*string, bool)`

GetAuth0OrganizationIdOk returns a tuple with the Auth0OrganizationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuth0OrganizationId

`func (o *OrganizationConfigInfo) SetAuth0OrganizationId(v string)`

SetAuth0OrganizationId sets Auth0OrganizationId field to given value.

### HasAuth0OrganizationId

`func (o *OrganizationConfigInfo) HasAuth0OrganizationId() bool`

HasAuth0OrganizationId returns a boolean if a field has been set.

### GetAuthProvider

`func (o *OrganizationConfigInfo) GetAuthProvider() AuthProvider`

GetAuthProvider returns the AuthProvider field if non-nil, zero value otherwise.

### GetAuthProviderOk

`func (o *OrganizationConfigInfo) GetAuthProviderOk() (*AuthProvider, bool)`

GetAuthProviderOk returns a tuple with the AuthProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthProvider

`func (o *OrganizationConfigInfo) SetAuthProvider(v AuthProvider)`

SetAuthProvider sets AuthProvider field to given value.

### HasAuthProvider

`func (o *OrganizationConfigInfo) HasAuthProvider() bool`

HasAuthProvider returns a boolean if a field has been set.

### GetEnableProductWhitelist

`func (o *OrganizationConfigInfo) GetEnableProductWhitelist() bool`

GetEnableProductWhitelist returns the EnableProductWhitelist field if non-nil, zero value otherwise.

### GetEnableProductWhitelistOk

`func (o *OrganizationConfigInfo) GetEnableProductWhitelistOk() (*bool, bool)`

GetEnableProductWhitelistOk returns a tuple with the EnableProductWhitelist field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableProductWhitelist

`func (o *OrganizationConfigInfo) SetEnableProductWhitelist(v bool)`

SetEnableProductWhitelist sets EnableProductWhitelist field to given value.

### HasEnableProductWhitelist

`func (o *OrganizationConfigInfo) HasEnableProductWhitelist() bool`

HasEnableProductWhitelist returns a boolean if a field has been set.

### GetEnableReseller

`func (o *OrganizationConfigInfo) GetEnableReseller() bool`

GetEnableReseller returns the EnableReseller field if non-nil, zero value otherwise.

### GetEnableResellerOk

`func (o *OrganizationConfigInfo) GetEnableResellerOk() (*bool, bool)`

GetEnableResellerOk returns a tuple with the EnableReseller field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableReseller

`func (o *OrganizationConfigInfo) SetEnableReseller(v bool)`

SetEnableReseller sets EnableReseller field to given value.

### HasEnableReseller

`func (o *OrganizationConfigInfo) HasEnableReseller() bool`

HasEnableReseller returns a boolean if a field has been set.

### GetEnableSalesforceAwsFieldMappingV2

`func (o *OrganizationConfigInfo) GetEnableSalesforceAwsFieldMappingV2() bool`

GetEnableSalesforceAwsFieldMappingV2 returns the EnableSalesforceAwsFieldMappingV2 field if non-nil, zero value otherwise.

### GetEnableSalesforceAwsFieldMappingV2Ok

`func (o *OrganizationConfigInfo) GetEnableSalesforceAwsFieldMappingV2Ok() (*bool, bool)`

GetEnableSalesforceAwsFieldMappingV2Ok returns a tuple with the EnableSalesforceAwsFieldMappingV2 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableSalesforceAwsFieldMappingV2

`func (o *OrganizationConfigInfo) SetEnableSalesforceAwsFieldMappingV2(v bool)`

SetEnableSalesforceAwsFieldMappingV2 sets EnableSalesforceAwsFieldMappingV2 field to given value.

### HasEnableSalesforceAwsFieldMappingV2

`func (o *OrganizationConfigInfo) HasEnableSalesforceAwsFieldMappingV2() bool`

HasEnableSalesforceAwsFieldMappingV2 returns a boolean if a field has been set.

### GetEnableSugerHookTrigger

`func (o *OrganizationConfigInfo) GetEnableSugerHookTrigger() bool`

GetEnableSugerHookTrigger returns the EnableSugerHookTrigger field if non-nil, zero value otherwise.

### GetEnableSugerHookTriggerOk

`func (o *OrganizationConfigInfo) GetEnableSugerHookTriggerOk() (*bool, bool)`

GetEnableSugerHookTriggerOk returns a tuple with the EnableSugerHookTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableSugerHookTrigger

`func (o *OrganizationConfigInfo) SetEnableSugerHookTrigger(v bool)`

SetEnableSugerHookTrigger sets EnableSugerHookTrigger field to given value.

### HasEnableSugerHookTrigger

`func (o *OrganizationConfigInfo) HasEnableSugerHookTrigger() bool`

HasEnableSugerHookTrigger returns a boolean if a field has been set.

### GetProductWhitelist

`func (o *OrganizationConfigInfo) GetProductWhitelist() []string`

GetProductWhitelist returns the ProductWhitelist field if non-nil, zero value otherwise.

### GetProductWhitelistOk

`func (o *OrganizationConfigInfo) GetProductWhitelistOk() (*[]string, bool)`

GetProductWhitelistOk returns a tuple with the ProductWhitelist field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductWhitelist

`func (o *OrganizationConfigInfo) SetProductWhitelist(v []string)`

SetProductWhitelist sets ProductWhitelist field to given value.

### HasProductWhitelist

`func (o *OrganizationConfigInfo) HasProductWhitelist() bool`

HasProductWhitelist returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


