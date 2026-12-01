# CosellAccountMappingConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Account** | Pointer to [**AccountFieldMapping**](AccountFieldMapping.md) |  | [optional] 
**CrmPartner** | Pointer to [**Partner**](Partner.md) |  | [optional] 
**LastValidatedAt** | Pointer to **time.Time** |  | [optional] 
**Opportunity** | Pointer to [**OpportunityFieldMapping**](OpportunityFieldMapping.md) |  | [optional] 

## Methods

### NewCosellAccountMappingConfig

`func NewCosellAccountMappingConfig() *CosellAccountMappingConfig`

NewCosellAccountMappingConfig instantiates a new CosellAccountMappingConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCosellAccountMappingConfigWithDefaults

`func NewCosellAccountMappingConfigWithDefaults() *CosellAccountMappingConfig`

NewCosellAccountMappingConfigWithDefaults instantiates a new CosellAccountMappingConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccount

`func (o *CosellAccountMappingConfig) GetAccount() AccountFieldMapping`

GetAccount returns the Account field if non-nil, zero value otherwise.

### GetAccountOk

`func (o *CosellAccountMappingConfig) GetAccountOk() (*AccountFieldMapping, bool)`

GetAccountOk returns a tuple with the Account field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccount

`func (o *CosellAccountMappingConfig) SetAccount(v AccountFieldMapping)`

SetAccount sets Account field to given value.

### HasAccount

`func (o *CosellAccountMappingConfig) HasAccount() bool`

HasAccount returns a boolean if a field has been set.

### GetCrmPartner

`func (o *CosellAccountMappingConfig) GetCrmPartner() Partner`

GetCrmPartner returns the CrmPartner field if non-nil, zero value otherwise.

### GetCrmPartnerOk

`func (o *CosellAccountMappingConfig) GetCrmPartnerOk() (*Partner, bool)`

GetCrmPartnerOk returns a tuple with the CrmPartner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrmPartner

`func (o *CosellAccountMappingConfig) SetCrmPartner(v Partner)`

SetCrmPartner sets CrmPartner field to given value.

### HasCrmPartner

`func (o *CosellAccountMappingConfig) HasCrmPartner() bool`

HasCrmPartner returns a boolean if a field has been set.

### GetLastValidatedAt

`func (o *CosellAccountMappingConfig) GetLastValidatedAt() time.Time`

GetLastValidatedAt returns the LastValidatedAt field if non-nil, zero value otherwise.

### GetLastValidatedAtOk

`func (o *CosellAccountMappingConfig) GetLastValidatedAtOk() (*time.Time, bool)`

GetLastValidatedAtOk returns a tuple with the LastValidatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastValidatedAt

`func (o *CosellAccountMappingConfig) SetLastValidatedAt(v time.Time)`

SetLastValidatedAt sets LastValidatedAt field to given value.

### HasLastValidatedAt

`func (o *CosellAccountMappingConfig) HasLastValidatedAt() bool`

HasLastValidatedAt returns a boolean if a field has been set.

### GetOpportunity

`func (o *CosellAccountMappingConfig) GetOpportunity() OpportunityFieldMapping`

GetOpportunity returns the Opportunity field if non-nil, zero value otherwise.

### GetOpportunityOk

`func (o *CosellAccountMappingConfig) GetOpportunityOk() (*OpportunityFieldMapping, bool)`

GetOpportunityOk returns a tuple with the Opportunity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpportunity

`func (o *CosellAccountMappingConfig) SetOpportunity(v OpportunityFieldMapping)`

SetOpportunity sets Opportunity field to given value.

### HasOpportunity

`func (o *CosellAccountMappingConfig) HasOpportunity() bool`

HasOpportunity returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


