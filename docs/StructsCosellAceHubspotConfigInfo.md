# StructsCosellAceHubspotConfigInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AutoShareEnabled** | Pointer to **bool** | options for AutoShare | [optional] 
**AutoShareHubspotLists** | Pointer to [**[]HubspotList**](HubspotList.md) |  | [optional] 
**CheckToLaunchField** | Pointer to **string** |  | [optional] 
**CloudPartnerDefaultValues** | Pointer to **map[string]interface{}** |  | [optional] 
**CompanyAssociationType** | Pointer to **int32** | Other options | [optional] 
**CompanySyncMode** | Pointer to **string** |  | [optional] 
**ContactAssociationType** | Pointer to **int32** |  | [optional] 
**ContactSyncMode** | Pointer to **string** |  | [optional] 
**CrmPartnerDefaultValues** | Pointer to **map[string]interface{}** |  | [optional] 
**DealPipelineIdToStageMapping** | Pointer to [**map[string]StructsBiStrMap**](StructsBiStrMap.md) | Key: Deal pipeline ID. Value: Bi-directional map between AWS stage and deal stage. No need to store default stage for contacts and companies. We can use the CRMPartnerDefaultValue to store that. | [optional] 
**ExpectedMonthlyAwsRevenueFactor** | Pointer to **float32** | options for expectedMonthlyAwsRevenue Whatever field mapped to &#x60;expectedMonthlyAwsRevenue&#x60;, apply this factor on that field to auto-calculate the value. | [optional] 
**FieldMappings** | Pointer to [**[]StructsCosellFieldMapping**](StructsCosellFieldMapping.md) |  | [optional] 
**ObjectTypeToDefaultPipelineId** | Pointer to **map[string]string** | Key: Object Type (deals, companies, contacts). Value: Default pipeline ID to use when accepting inbound referrals. | [optional] 

## Methods

### NewStructsCosellAceHubspotConfigInfo

`func NewStructsCosellAceHubspotConfigInfo() *StructsCosellAceHubspotConfigInfo`

NewStructsCosellAceHubspotConfigInfo instantiates a new StructsCosellAceHubspotConfigInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStructsCosellAceHubspotConfigInfoWithDefaults

`func NewStructsCosellAceHubspotConfigInfoWithDefaults() *StructsCosellAceHubspotConfigInfo`

NewStructsCosellAceHubspotConfigInfoWithDefaults instantiates a new StructsCosellAceHubspotConfigInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAutoShareEnabled

`func (o *StructsCosellAceHubspotConfigInfo) GetAutoShareEnabled() bool`

GetAutoShareEnabled returns the AutoShareEnabled field if non-nil, zero value otherwise.

### GetAutoShareEnabledOk

`func (o *StructsCosellAceHubspotConfigInfo) GetAutoShareEnabledOk() (*bool, bool)`

GetAutoShareEnabledOk returns a tuple with the AutoShareEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoShareEnabled

`func (o *StructsCosellAceHubspotConfigInfo) SetAutoShareEnabled(v bool)`

SetAutoShareEnabled sets AutoShareEnabled field to given value.

### HasAutoShareEnabled

`func (o *StructsCosellAceHubspotConfigInfo) HasAutoShareEnabled() bool`

HasAutoShareEnabled returns a boolean if a field has been set.

### GetAutoShareHubspotLists

`func (o *StructsCosellAceHubspotConfigInfo) GetAutoShareHubspotLists() []HubspotList`

GetAutoShareHubspotLists returns the AutoShareHubspotLists field if non-nil, zero value otherwise.

### GetAutoShareHubspotListsOk

`func (o *StructsCosellAceHubspotConfigInfo) GetAutoShareHubspotListsOk() (*[]HubspotList, bool)`

GetAutoShareHubspotListsOk returns a tuple with the AutoShareHubspotLists field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoShareHubspotLists

`func (o *StructsCosellAceHubspotConfigInfo) SetAutoShareHubspotLists(v []HubspotList)`

SetAutoShareHubspotLists sets AutoShareHubspotLists field to given value.

### HasAutoShareHubspotLists

`func (o *StructsCosellAceHubspotConfigInfo) HasAutoShareHubspotLists() bool`

HasAutoShareHubspotLists returns a boolean if a field has been set.

### GetCheckToLaunchField

`func (o *StructsCosellAceHubspotConfigInfo) GetCheckToLaunchField() string`

GetCheckToLaunchField returns the CheckToLaunchField field if non-nil, zero value otherwise.

### GetCheckToLaunchFieldOk

`func (o *StructsCosellAceHubspotConfigInfo) GetCheckToLaunchFieldOk() (*string, bool)`

GetCheckToLaunchFieldOk returns a tuple with the CheckToLaunchField field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCheckToLaunchField

`func (o *StructsCosellAceHubspotConfigInfo) SetCheckToLaunchField(v string)`

SetCheckToLaunchField sets CheckToLaunchField field to given value.

### HasCheckToLaunchField

`func (o *StructsCosellAceHubspotConfigInfo) HasCheckToLaunchField() bool`

HasCheckToLaunchField returns a boolean if a field has been set.

### GetCloudPartnerDefaultValues

`func (o *StructsCosellAceHubspotConfigInfo) GetCloudPartnerDefaultValues() map[string]interface{}`

GetCloudPartnerDefaultValues returns the CloudPartnerDefaultValues field if non-nil, zero value otherwise.

### GetCloudPartnerDefaultValuesOk

`func (o *StructsCosellAceHubspotConfigInfo) GetCloudPartnerDefaultValuesOk() (*map[string]interface{}, bool)`

GetCloudPartnerDefaultValuesOk returns a tuple with the CloudPartnerDefaultValues field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudPartnerDefaultValues

`func (o *StructsCosellAceHubspotConfigInfo) SetCloudPartnerDefaultValues(v map[string]interface{})`

SetCloudPartnerDefaultValues sets CloudPartnerDefaultValues field to given value.

### HasCloudPartnerDefaultValues

`func (o *StructsCosellAceHubspotConfigInfo) HasCloudPartnerDefaultValues() bool`

HasCloudPartnerDefaultValues returns a boolean if a field has been set.

### GetCompanyAssociationType

`func (o *StructsCosellAceHubspotConfigInfo) GetCompanyAssociationType() int32`

GetCompanyAssociationType returns the CompanyAssociationType field if non-nil, zero value otherwise.

### GetCompanyAssociationTypeOk

`func (o *StructsCosellAceHubspotConfigInfo) GetCompanyAssociationTypeOk() (*int32, bool)`

GetCompanyAssociationTypeOk returns a tuple with the CompanyAssociationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanyAssociationType

`func (o *StructsCosellAceHubspotConfigInfo) SetCompanyAssociationType(v int32)`

SetCompanyAssociationType sets CompanyAssociationType field to given value.

### HasCompanyAssociationType

`func (o *StructsCosellAceHubspotConfigInfo) HasCompanyAssociationType() bool`

HasCompanyAssociationType returns a boolean if a field has been set.

### GetCompanySyncMode

`func (o *StructsCosellAceHubspotConfigInfo) GetCompanySyncMode() string`

GetCompanySyncMode returns the CompanySyncMode field if non-nil, zero value otherwise.

### GetCompanySyncModeOk

`func (o *StructsCosellAceHubspotConfigInfo) GetCompanySyncModeOk() (*string, bool)`

GetCompanySyncModeOk returns a tuple with the CompanySyncMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanySyncMode

`func (o *StructsCosellAceHubspotConfigInfo) SetCompanySyncMode(v string)`

SetCompanySyncMode sets CompanySyncMode field to given value.

### HasCompanySyncMode

`func (o *StructsCosellAceHubspotConfigInfo) HasCompanySyncMode() bool`

HasCompanySyncMode returns a boolean if a field has been set.

### GetContactAssociationType

`func (o *StructsCosellAceHubspotConfigInfo) GetContactAssociationType() int32`

GetContactAssociationType returns the ContactAssociationType field if non-nil, zero value otherwise.

### GetContactAssociationTypeOk

`func (o *StructsCosellAceHubspotConfigInfo) GetContactAssociationTypeOk() (*int32, bool)`

GetContactAssociationTypeOk returns a tuple with the ContactAssociationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContactAssociationType

`func (o *StructsCosellAceHubspotConfigInfo) SetContactAssociationType(v int32)`

SetContactAssociationType sets ContactAssociationType field to given value.

### HasContactAssociationType

`func (o *StructsCosellAceHubspotConfigInfo) HasContactAssociationType() bool`

HasContactAssociationType returns a boolean if a field has been set.

### GetContactSyncMode

`func (o *StructsCosellAceHubspotConfigInfo) GetContactSyncMode() string`

GetContactSyncMode returns the ContactSyncMode field if non-nil, zero value otherwise.

### GetContactSyncModeOk

`func (o *StructsCosellAceHubspotConfigInfo) GetContactSyncModeOk() (*string, bool)`

GetContactSyncModeOk returns a tuple with the ContactSyncMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContactSyncMode

`func (o *StructsCosellAceHubspotConfigInfo) SetContactSyncMode(v string)`

SetContactSyncMode sets ContactSyncMode field to given value.

### HasContactSyncMode

`func (o *StructsCosellAceHubspotConfigInfo) HasContactSyncMode() bool`

HasContactSyncMode returns a boolean if a field has been set.

### GetCrmPartnerDefaultValues

`func (o *StructsCosellAceHubspotConfigInfo) GetCrmPartnerDefaultValues() map[string]interface{}`

GetCrmPartnerDefaultValues returns the CrmPartnerDefaultValues field if non-nil, zero value otherwise.

### GetCrmPartnerDefaultValuesOk

`func (o *StructsCosellAceHubspotConfigInfo) GetCrmPartnerDefaultValuesOk() (*map[string]interface{}, bool)`

GetCrmPartnerDefaultValuesOk returns a tuple with the CrmPartnerDefaultValues field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrmPartnerDefaultValues

`func (o *StructsCosellAceHubspotConfigInfo) SetCrmPartnerDefaultValues(v map[string]interface{})`

SetCrmPartnerDefaultValues sets CrmPartnerDefaultValues field to given value.

### HasCrmPartnerDefaultValues

`func (o *StructsCosellAceHubspotConfigInfo) HasCrmPartnerDefaultValues() bool`

HasCrmPartnerDefaultValues returns a boolean if a field has been set.

### GetDealPipelineIdToStageMapping

`func (o *StructsCosellAceHubspotConfigInfo) GetDealPipelineIdToStageMapping() map[string]StructsBiStrMap`

GetDealPipelineIdToStageMapping returns the DealPipelineIdToStageMapping field if non-nil, zero value otherwise.

### GetDealPipelineIdToStageMappingOk

`func (o *StructsCosellAceHubspotConfigInfo) GetDealPipelineIdToStageMappingOk() (*map[string]StructsBiStrMap, bool)`

GetDealPipelineIdToStageMappingOk returns a tuple with the DealPipelineIdToStageMapping field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDealPipelineIdToStageMapping

`func (o *StructsCosellAceHubspotConfigInfo) SetDealPipelineIdToStageMapping(v map[string]StructsBiStrMap)`

SetDealPipelineIdToStageMapping sets DealPipelineIdToStageMapping field to given value.

### HasDealPipelineIdToStageMapping

`func (o *StructsCosellAceHubspotConfigInfo) HasDealPipelineIdToStageMapping() bool`

HasDealPipelineIdToStageMapping returns a boolean if a field has been set.

### GetExpectedMonthlyAwsRevenueFactor

`func (o *StructsCosellAceHubspotConfigInfo) GetExpectedMonthlyAwsRevenueFactor() float32`

GetExpectedMonthlyAwsRevenueFactor returns the ExpectedMonthlyAwsRevenueFactor field if non-nil, zero value otherwise.

### GetExpectedMonthlyAwsRevenueFactorOk

`func (o *StructsCosellAceHubspotConfigInfo) GetExpectedMonthlyAwsRevenueFactorOk() (*float32, bool)`

GetExpectedMonthlyAwsRevenueFactorOk returns a tuple with the ExpectedMonthlyAwsRevenueFactor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpectedMonthlyAwsRevenueFactor

`func (o *StructsCosellAceHubspotConfigInfo) SetExpectedMonthlyAwsRevenueFactor(v float32)`

SetExpectedMonthlyAwsRevenueFactor sets ExpectedMonthlyAwsRevenueFactor field to given value.

### HasExpectedMonthlyAwsRevenueFactor

`func (o *StructsCosellAceHubspotConfigInfo) HasExpectedMonthlyAwsRevenueFactor() bool`

HasExpectedMonthlyAwsRevenueFactor returns a boolean if a field has been set.

### GetFieldMappings

`func (o *StructsCosellAceHubspotConfigInfo) GetFieldMappings() []StructsCosellFieldMapping`

GetFieldMappings returns the FieldMappings field if non-nil, zero value otherwise.

### GetFieldMappingsOk

`func (o *StructsCosellAceHubspotConfigInfo) GetFieldMappingsOk() (*[]StructsCosellFieldMapping, bool)`

GetFieldMappingsOk returns a tuple with the FieldMappings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFieldMappings

`func (o *StructsCosellAceHubspotConfigInfo) SetFieldMappings(v []StructsCosellFieldMapping)`

SetFieldMappings sets FieldMappings field to given value.

### HasFieldMappings

`func (o *StructsCosellAceHubspotConfigInfo) HasFieldMappings() bool`

HasFieldMappings returns a boolean if a field has been set.

### GetObjectTypeToDefaultPipelineId

`func (o *StructsCosellAceHubspotConfigInfo) GetObjectTypeToDefaultPipelineId() map[string]string`

GetObjectTypeToDefaultPipelineId returns the ObjectTypeToDefaultPipelineId field if non-nil, zero value otherwise.

### GetObjectTypeToDefaultPipelineIdOk

`func (o *StructsCosellAceHubspotConfigInfo) GetObjectTypeToDefaultPipelineIdOk() (*map[string]string, bool)`

GetObjectTypeToDefaultPipelineIdOk returns a tuple with the ObjectTypeToDefaultPipelineId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObjectTypeToDefaultPipelineId

`func (o *StructsCosellAceHubspotConfigInfo) SetObjectTypeToDefaultPipelineId(v map[string]string)`

SetObjectTypeToDefaultPipelineId sets ObjectTypeToDefaultPipelineId field to given value.

### HasObjectTypeToDefaultPipelineId

`func (o *StructsCosellAceHubspotConfigInfo) HasObjectTypeToDefaultPipelineId() bool`

HasObjectTypeToDefaultPipelineId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


