# CosellLeadEnrichmentConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AutoShare** | Pointer to [**LeadEnrichmentAutoShare**](LeadEnrichmentAutoShare.md) |  | [optional] 
**ContactSelection** | Pointer to [**LeadEnrichmentContactSelection**](LeadEnrichmentContactSelection.md) | ContactSelection is optional; the zero value is the default selection rule. | [optional] 
**CrmPartner** | Pointer to [**Partner**](Partner.md) | CrmPartner is SALESFORCE or HUBSPOT (CS-UNK-257). Reuses the wide Partner enum but is named to communicate that only the CRM subset is valid; Validate rejects anything else rather than silently accepting it. | [optional] 
**FieldMapping** | Pointer to [**LeadEnrichmentFieldMapping**](LeadEnrichmentFieldMapping.md) |  | [optional] 
**IndustryValueMap** | Pointer to **map[string]string** | IndustryValueMap translates a CRM industry picklist value to one of AWS&#39;s closed industry values. Required because AWS enforces an enum and customer picklists are arbitrary. The AWS side is validated against the installed SDK&#39;s Industry enum, never a hand-copied literal, so it cannot drift from what AWS accepts. | [optional] 
**LastValidatedAt** | Pointer to **time.Time** | LastValidatedAt is informational, mirroring CosellAccountMappingConfig. The read path does not consult it. | [optional] 
**SourceObject** | Pointer to **string** | SourceObject is DEPRECATED and quarantine-only. Nothing writes it and no valid config carries it; it exists so a configuration saved under the superseded Lead/Contact model can be RECOGNISED and held back rather than silently reinterpreted as an Account mapping.  Deleting the field outright is what would be unsafe. Industry, Phone and Website are standard fields on BOTH the Salesforce Lead and the Account, so a superseded LEAD mapping would deserialize into something that looks valid, map the wrong columns, and — if its autoShare.enabled was already true — start submitting on the next cron tick with no error shown anywhere.  The save path force-clears it, so a client cannot quarantine its own organization by sending one. | [optional] 

## Methods

### NewCosellLeadEnrichmentConfig

`func NewCosellLeadEnrichmentConfig() *CosellLeadEnrichmentConfig`

NewCosellLeadEnrichmentConfig instantiates a new CosellLeadEnrichmentConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCosellLeadEnrichmentConfigWithDefaults

`func NewCosellLeadEnrichmentConfigWithDefaults() *CosellLeadEnrichmentConfig`

NewCosellLeadEnrichmentConfigWithDefaults instantiates a new CosellLeadEnrichmentConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAutoShare

`func (o *CosellLeadEnrichmentConfig) GetAutoShare() LeadEnrichmentAutoShare`

GetAutoShare returns the AutoShare field if non-nil, zero value otherwise.

### GetAutoShareOk

`func (o *CosellLeadEnrichmentConfig) GetAutoShareOk() (*LeadEnrichmentAutoShare, bool)`

GetAutoShareOk returns a tuple with the AutoShare field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoShare

`func (o *CosellLeadEnrichmentConfig) SetAutoShare(v LeadEnrichmentAutoShare)`

SetAutoShare sets AutoShare field to given value.

### HasAutoShare

`func (o *CosellLeadEnrichmentConfig) HasAutoShare() bool`

HasAutoShare returns a boolean if a field has been set.

### GetContactSelection

`func (o *CosellLeadEnrichmentConfig) GetContactSelection() LeadEnrichmentContactSelection`

GetContactSelection returns the ContactSelection field if non-nil, zero value otherwise.

### GetContactSelectionOk

`func (o *CosellLeadEnrichmentConfig) GetContactSelectionOk() (*LeadEnrichmentContactSelection, bool)`

GetContactSelectionOk returns a tuple with the ContactSelection field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContactSelection

`func (o *CosellLeadEnrichmentConfig) SetContactSelection(v LeadEnrichmentContactSelection)`

SetContactSelection sets ContactSelection field to given value.

### HasContactSelection

`func (o *CosellLeadEnrichmentConfig) HasContactSelection() bool`

HasContactSelection returns a boolean if a field has been set.

### GetCrmPartner

`func (o *CosellLeadEnrichmentConfig) GetCrmPartner() Partner`

GetCrmPartner returns the CrmPartner field if non-nil, zero value otherwise.

### GetCrmPartnerOk

`func (o *CosellLeadEnrichmentConfig) GetCrmPartnerOk() (*Partner, bool)`

GetCrmPartnerOk returns a tuple with the CrmPartner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrmPartner

`func (o *CosellLeadEnrichmentConfig) SetCrmPartner(v Partner)`

SetCrmPartner sets CrmPartner field to given value.

### HasCrmPartner

`func (o *CosellLeadEnrichmentConfig) HasCrmPartner() bool`

HasCrmPartner returns a boolean if a field has been set.

### GetFieldMapping

`func (o *CosellLeadEnrichmentConfig) GetFieldMapping() LeadEnrichmentFieldMapping`

GetFieldMapping returns the FieldMapping field if non-nil, zero value otherwise.

### GetFieldMappingOk

`func (o *CosellLeadEnrichmentConfig) GetFieldMappingOk() (*LeadEnrichmentFieldMapping, bool)`

GetFieldMappingOk returns a tuple with the FieldMapping field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFieldMapping

`func (o *CosellLeadEnrichmentConfig) SetFieldMapping(v LeadEnrichmentFieldMapping)`

SetFieldMapping sets FieldMapping field to given value.

### HasFieldMapping

`func (o *CosellLeadEnrichmentConfig) HasFieldMapping() bool`

HasFieldMapping returns a boolean if a field has been set.

### GetIndustryValueMap

`func (o *CosellLeadEnrichmentConfig) GetIndustryValueMap() map[string]string`

GetIndustryValueMap returns the IndustryValueMap field if non-nil, zero value otherwise.

### GetIndustryValueMapOk

`func (o *CosellLeadEnrichmentConfig) GetIndustryValueMapOk() (*map[string]string, bool)`

GetIndustryValueMapOk returns a tuple with the IndustryValueMap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndustryValueMap

`func (o *CosellLeadEnrichmentConfig) SetIndustryValueMap(v map[string]string)`

SetIndustryValueMap sets IndustryValueMap field to given value.

### HasIndustryValueMap

`func (o *CosellLeadEnrichmentConfig) HasIndustryValueMap() bool`

HasIndustryValueMap returns a boolean if a field has been set.

### GetLastValidatedAt

`func (o *CosellLeadEnrichmentConfig) GetLastValidatedAt() time.Time`

GetLastValidatedAt returns the LastValidatedAt field if non-nil, zero value otherwise.

### GetLastValidatedAtOk

`func (o *CosellLeadEnrichmentConfig) GetLastValidatedAtOk() (*time.Time, bool)`

GetLastValidatedAtOk returns a tuple with the LastValidatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastValidatedAt

`func (o *CosellLeadEnrichmentConfig) SetLastValidatedAt(v time.Time)`

SetLastValidatedAt sets LastValidatedAt field to given value.

### HasLastValidatedAt

`func (o *CosellLeadEnrichmentConfig) HasLastValidatedAt() bool`

HasLastValidatedAt returns a boolean if a field has been set.

### GetSourceObject

`func (o *CosellLeadEnrichmentConfig) GetSourceObject() string`

GetSourceObject returns the SourceObject field if non-nil, zero value otherwise.

### GetSourceObjectOk

`func (o *CosellLeadEnrichmentConfig) GetSourceObjectOk() (*string, bool)`

GetSourceObjectOk returns a tuple with the SourceObject field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceObject

`func (o *CosellLeadEnrichmentConfig) SetSourceObject(v string)`

SetSourceObject sets SourceObject field to given value.

### HasSourceObject

`func (o *CosellLeadEnrichmentConfig) HasSourceObject() bool`

HasSourceObject returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


