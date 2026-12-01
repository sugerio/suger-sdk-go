# StructsCosellMicrosoftHubspotConfigInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CloudPartnerDefaultValues** | Pointer to **map[string]interface{}** |  | [optional] 
**CrmPartnerDefaultValues** | Pointer to **map[string]interface{}** | Default values | [optional] 
**FieldMappings** | Pointer to [**[]StructsCosellFieldMapping**](StructsCosellFieldMapping.md) |  | [optional] 
**OutboundStageMapping** | Pointer to **map[string]string** | Outbound Stage Mapping | [optional] 
**ShareContact** | Pointer to **bool** | Options for sharing contacts/owners outbound | [optional] 
**ShareOwner** | Pointer to **bool** |  | [optional] 

## Methods

### NewStructsCosellMicrosoftHubspotConfigInfo

`func NewStructsCosellMicrosoftHubspotConfigInfo() *StructsCosellMicrosoftHubspotConfigInfo`

NewStructsCosellMicrosoftHubspotConfigInfo instantiates a new StructsCosellMicrosoftHubspotConfigInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStructsCosellMicrosoftHubspotConfigInfoWithDefaults

`func NewStructsCosellMicrosoftHubspotConfigInfoWithDefaults() *StructsCosellMicrosoftHubspotConfigInfo`

NewStructsCosellMicrosoftHubspotConfigInfoWithDefaults instantiates a new StructsCosellMicrosoftHubspotConfigInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCloudPartnerDefaultValues

`func (o *StructsCosellMicrosoftHubspotConfigInfo) GetCloudPartnerDefaultValues() map[string]interface{}`

GetCloudPartnerDefaultValues returns the CloudPartnerDefaultValues field if non-nil, zero value otherwise.

### GetCloudPartnerDefaultValuesOk

`func (o *StructsCosellMicrosoftHubspotConfigInfo) GetCloudPartnerDefaultValuesOk() (*map[string]interface{}, bool)`

GetCloudPartnerDefaultValuesOk returns a tuple with the CloudPartnerDefaultValues field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudPartnerDefaultValues

`func (o *StructsCosellMicrosoftHubspotConfigInfo) SetCloudPartnerDefaultValues(v map[string]interface{})`

SetCloudPartnerDefaultValues sets CloudPartnerDefaultValues field to given value.

### HasCloudPartnerDefaultValues

`func (o *StructsCosellMicrosoftHubspotConfigInfo) HasCloudPartnerDefaultValues() bool`

HasCloudPartnerDefaultValues returns a boolean if a field has been set.

### GetCrmPartnerDefaultValues

`func (o *StructsCosellMicrosoftHubspotConfigInfo) GetCrmPartnerDefaultValues() map[string]interface{}`

GetCrmPartnerDefaultValues returns the CrmPartnerDefaultValues field if non-nil, zero value otherwise.

### GetCrmPartnerDefaultValuesOk

`func (o *StructsCosellMicrosoftHubspotConfigInfo) GetCrmPartnerDefaultValuesOk() (*map[string]interface{}, bool)`

GetCrmPartnerDefaultValuesOk returns a tuple with the CrmPartnerDefaultValues field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrmPartnerDefaultValues

`func (o *StructsCosellMicrosoftHubspotConfigInfo) SetCrmPartnerDefaultValues(v map[string]interface{})`

SetCrmPartnerDefaultValues sets CrmPartnerDefaultValues field to given value.

### HasCrmPartnerDefaultValues

`func (o *StructsCosellMicrosoftHubspotConfigInfo) HasCrmPartnerDefaultValues() bool`

HasCrmPartnerDefaultValues returns a boolean if a field has been set.

### GetFieldMappings

`func (o *StructsCosellMicrosoftHubspotConfigInfo) GetFieldMappings() []StructsCosellFieldMapping`

GetFieldMappings returns the FieldMappings field if non-nil, zero value otherwise.

### GetFieldMappingsOk

`func (o *StructsCosellMicrosoftHubspotConfigInfo) GetFieldMappingsOk() (*[]StructsCosellFieldMapping, bool)`

GetFieldMappingsOk returns a tuple with the FieldMappings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFieldMappings

`func (o *StructsCosellMicrosoftHubspotConfigInfo) SetFieldMappings(v []StructsCosellFieldMapping)`

SetFieldMappings sets FieldMappings field to given value.

### HasFieldMappings

`func (o *StructsCosellMicrosoftHubspotConfigInfo) HasFieldMappings() bool`

HasFieldMappings returns a boolean if a field has been set.

### GetOutboundStageMapping

`func (o *StructsCosellMicrosoftHubspotConfigInfo) GetOutboundStageMapping() map[string]string`

GetOutboundStageMapping returns the OutboundStageMapping field if non-nil, zero value otherwise.

### GetOutboundStageMappingOk

`func (o *StructsCosellMicrosoftHubspotConfigInfo) GetOutboundStageMappingOk() (*map[string]string, bool)`

GetOutboundStageMappingOk returns a tuple with the OutboundStageMapping field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutboundStageMapping

`func (o *StructsCosellMicrosoftHubspotConfigInfo) SetOutboundStageMapping(v map[string]string)`

SetOutboundStageMapping sets OutboundStageMapping field to given value.

### HasOutboundStageMapping

`func (o *StructsCosellMicrosoftHubspotConfigInfo) HasOutboundStageMapping() bool`

HasOutboundStageMapping returns a boolean if a field has been set.

### GetShareContact

`func (o *StructsCosellMicrosoftHubspotConfigInfo) GetShareContact() bool`

GetShareContact returns the ShareContact field if non-nil, zero value otherwise.

### GetShareContactOk

`func (o *StructsCosellMicrosoftHubspotConfigInfo) GetShareContactOk() (*bool, bool)`

GetShareContactOk returns a tuple with the ShareContact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShareContact

`func (o *StructsCosellMicrosoftHubspotConfigInfo) SetShareContact(v bool)`

SetShareContact sets ShareContact field to given value.

### HasShareContact

`func (o *StructsCosellMicrosoftHubspotConfigInfo) HasShareContact() bool`

HasShareContact returns a boolean if a field has been set.

### GetShareOwner

`func (o *StructsCosellMicrosoftHubspotConfigInfo) GetShareOwner() bool`

GetShareOwner returns the ShareOwner field if non-nil, zero value otherwise.

### GetShareOwnerOk

`func (o *StructsCosellMicrosoftHubspotConfigInfo) GetShareOwnerOk() (*bool, bool)`

GetShareOwnerOk returns a tuple with the ShareOwner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShareOwner

`func (o *StructsCosellMicrosoftHubspotConfigInfo) SetShareOwner(v bool)`

SetShareOwner sets ShareOwner field to given value.

### HasShareOwner

`func (o *StructsCosellMicrosoftHubspotConfigInfo) HasShareOwner() bool`

HasShareOwner returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


