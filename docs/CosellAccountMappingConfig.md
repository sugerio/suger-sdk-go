# CosellAccountMappingConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Account** | Pointer to [**AccountFieldMapping**](AccountFieldMapping.md) | Account and Opportunity are the old six-slot mappings. Read only while Fields is not saved. | [optional] 
**AwsAccountMappingAutoShare** | Pointer to [**StructsCosellAwsAccountMappingConfig**](StructsCosellAwsAccountMappingConfig.md) | AwsAccountMappingAutoShare shares the Salesforce Accounts that match a condition to AWS Account Mapping. Salesforce only. | [optional] 
**CrmPartner** | Pointer to [**Partner**](Partner.md) |  | [optional] 
**Fields** | Pointer to **[]map[string]interface{}** | Fields is the unified Salesforce mapping read by Contacts, Lead Enrichment and AWS Account Mapping: one field-mapping row per target. Absent (null) means not saved yet: every feature then reads its old mapping (the Account and Opportunity slots above, and Lead Enrichment&#39;s own field mapping). An empty list ([]) is a saved mapping with no rows, which stays apart from never saved. Salesforce only. See cosell_account_mapping_fields.go for the targets and the row forms. | [optional] 
**LastValidatedAt** | Pointer to **time.Time** |  | [optional] 
**Opportunity** | Pointer to [**OpportunityFieldMapping**](OpportunityFieldMapping.md) |  | [optional] 
**SavedAt** | Pointer to **time.Time** | SavedAt is when a Salesforce entry was last saved (server time, set on save). Until the unified rows are first saved, a target the Contacts slots and Lead Enrichment&#39;s mapping set differently goes to the one saved last (see LegacyAccountMappingFields). Zero for an entry saved before this existed. | [optional] 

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

### GetAwsAccountMappingAutoShare

`func (o *CosellAccountMappingConfig) GetAwsAccountMappingAutoShare() StructsCosellAwsAccountMappingConfig`

GetAwsAccountMappingAutoShare returns the AwsAccountMappingAutoShare field if non-nil, zero value otherwise.

### GetAwsAccountMappingAutoShareOk

`func (o *CosellAccountMappingConfig) GetAwsAccountMappingAutoShareOk() (*StructsCosellAwsAccountMappingConfig, bool)`

GetAwsAccountMappingAutoShareOk returns a tuple with the AwsAccountMappingAutoShare field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsAccountMappingAutoShare

`func (o *CosellAccountMappingConfig) SetAwsAccountMappingAutoShare(v StructsCosellAwsAccountMappingConfig)`

SetAwsAccountMappingAutoShare sets AwsAccountMappingAutoShare field to given value.

### HasAwsAccountMappingAutoShare

`func (o *CosellAccountMappingConfig) HasAwsAccountMappingAutoShare() bool`

HasAwsAccountMappingAutoShare returns a boolean if a field has been set.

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

### GetFields

`func (o *CosellAccountMappingConfig) GetFields() []map[string]interface{}`

GetFields returns the Fields field if non-nil, zero value otherwise.

### GetFieldsOk

`func (o *CosellAccountMappingConfig) GetFieldsOk() (*[]map[string]interface{}, bool)`

GetFieldsOk returns a tuple with the Fields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFields

`func (o *CosellAccountMappingConfig) SetFields(v []map[string]interface{})`

SetFields sets Fields field to given value.

### HasFields

`func (o *CosellAccountMappingConfig) HasFields() bool`

HasFields returns a boolean if a field has been set.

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

### GetSavedAt

`func (o *CosellAccountMappingConfig) GetSavedAt() time.Time`

GetSavedAt returns the SavedAt field if non-nil, zero value otherwise.

### GetSavedAtOk

`func (o *CosellAccountMappingConfig) GetSavedAtOk() (*time.Time, bool)`

GetSavedAtOk returns a tuple with the SavedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSavedAt

`func (o *CosellAccountMappingConfig) SetSavedAt(v time.Time)`

SetSavedAt sets SavedAt field to given value.

### HasSavedAt

`func (o *CosellAccountMappingConfig) HasSavedAt() bool`

HasSavedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


