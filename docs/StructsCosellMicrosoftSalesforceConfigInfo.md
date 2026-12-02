# StructsCosellMicrosoftSalesforceConfigInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountAddressType** | Pointer to **string** | Use shipping or billing | [optional] 
**CloudPartnerDefaultValues** | Pointer to **map[string]interface{}** |  | [optional] 
**CrmPartnerDefaultValues** | Pointer to **map[string]interface{}** | Default values | [optional] 
**EnableSalesStageSync** | Pointer to **bool** | Enable Sales Stage Sync | [optional] 
**FieldMappings** | Pointer to [**[]StructsCosellFieldMapping**](StructsCosellFieldMapping.md) |  | [optional] 
**OutboundStageMapping** | Pointer to **map[string]string** | Outbound Stage Mapping | [optional] 
**ShareContact** | Pointer to **bool** | Options for sharing contacts/owners outbound | [optional] 
**ShareOwner** | Pointer to **bool** |  | [optional] 

## Methods

### NewStructsCosellMicrosoftSalesforceConfigInfo

`func NewStructsCosellMicrosoftSalesforceConfigInfo() *StructsCosellMicrosoftSalesforceConfigInfo`

NewStructsCosellMicrosoftSalesforceConfigInfo instantiates a new StructsCosellMicrosoftSalesforceConfigInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStructsCosellMicrosoftSalesforceConfigInfoWithDefaults

`func NewStructsCosellMicrosoftSalesforceConfigInfoWithDefaults() *StructsCosellMicrosoftSalesforceConfigInfo`

NewStructsCosellMicrosoftSalesforceConfigInfoWithDefaults instantiates a new StructsCosellMicrosoftSalesforceConfigInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountAddressType

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) GetAccountAddressType() string`

GetAccountAddressType returns the AccountAddressType field if non-nil, zero value otherwise.

### GetAccountAddressTypeOk

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) GetAccountAddressTypeOk() (*string, bool)`

GetAccountAddressTypeOk returns a tuple with the AccountAddressType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountAddressType

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) SetAccountAddressType(v string)`

SetAccountAddressType sets AccountAddressType field to given value.

### HasAccountAddressType

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) HasAccountAddressType() bool`

HasAccountAddressType returns a boolean if a field has been set.

### GetCloudPartnerDefaultValues

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) GetCloudPartnerDefaultValues() map[string]interface{}`

GetCloudPartnerDefaultValues returns the CloudPartnerDefaultValues field if non-nil, zero value otherwise.

### GetCloudPartnerDefaultValuesOk

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) GetCloudPartnerDefaultValuesOk() (*map[string]interface{}, bool)`

GetCloudPartnerDefaultValuesOk returns a tuple with the CloudPartnerDefaultValues field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudPartnerDefaultValues

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) SetCloudPartnerDefaultValues(v map[string]interface{})`

SetCloudPartnerDefaultValues sets CloudPartnerDefaultValues field to given value.

### HasCloudPartnerDefaultValues

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) HasCloudPartnerDefaultValues() bool`

HasCloudPartnerDefaultValues returns a boolean if a field has been set.

### GetCrmPartnerDefaultValues

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) GetCrmPartnerDefaultValues() map[string]interface{}`

GetCrmPartnerDefaultValues returns the CrmPartnerDefaultValues field if non-nil, zero value otherwise.

### GetCrmPartnerDefaultValuesOk

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) GetCrmPartnerDefaultValuesOk() (*map[string]interface{}, bool)`

GetCrmPartnerDefaultValuesOk returns a tuple with the CrmPartnerDefaultValues field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrmPartnerDefaultValues

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) SetCrmPartnerDefaultValues(v map[string]interface{})`

SetCrmPartnerDefaultValues sets CrmPartnerDefaultValues field to given value.

### HasCrmPartnerDefaultValues

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) HasCrmPartnerDefaultValues() bool`

HasCrmPartnerDefaultValues returns a boolean if a field has been set.

### GetEnableSalesStageSync

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) GetEnableSalesStageSync() bool`

GetEnableSalesStageSync returns the EnableSalesStageSync field if non-nil, zero value otherwise.

### GetEnableSalesStageSyncOk

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) GetEnableSalesStageSyncOk() (*bool, bool)`

GetEnableSalesStageSyncOk returns a tuple with the EnableSalesStageSync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableSalesStageSync

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) SetEnableSalesStageSync(v bool)`

SetEnableSalesStageSync sets EnableSalesStageSync field to given value.

### HasEnableSalesStageSync

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) HasEnableSalesStageSync() bool`

HasEnableSalesStageSync returns a boolean if a field has been set.

### GetFieldMappings

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) GetFieldMappings() []StructsCosellFieldMapping`

GetFieldMappings returns the FieldMappings field if non-nil, zero value otherwise.

### GetFieldMappingsOk

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) GetFieldMappingsOk() (*[]StructsCosellFieldMapping, bool)`

GetFieldMappingsOk returns a tuple with the FieldMappings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFieldMappings

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) SetFieldMappings(v []StructsCosellFieldMapping)`

SetFieldMappings sets FieldMappings field to given value.

### HasFieldMappings

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) HasFieldMappings() bool`

HasFieldMappings returns a boolean if a field has been set.

### GetOutboundStageMapping

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) GetOutboundStageMapping() map[string]string`

GetOutboundStageMapping returns the OutboundStageMapping field if non-nil, zero value otherwise.

### GetOutboundStageMappingOk

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) GetOutboundStageMappingOk() (*map[string]string, bool)`

GetOutboundStageMappingOk returns a tuple with the OutboundStageMapping field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutboundStageMapping

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) SetOutboundStageMapping(v map[string]string)`

SetOutboundStageMapping sets OutboundStageMapping field to given value.

### HasOutboundStageMapping

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) HasOutboundStageMapping() bool`

HasOutboundStageMapping returns a boolean if a field has been set.

### GetShareContact

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) GetShareContact() bool`

GetShareContact returns the ShareContact field if non-nil, zero value otherwise.

### GetShareContactOk

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) GetShareContactOk() (*bool, bool)`

GetShareContactOk returns a tuple with the ShareContact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShareContact

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) SetShareContact(v bool)`

SetShareContact sets ShareContact field to given value.

### HasShareContact

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) HasShareContact() bool`

HasShareContact returns a boolean if a field has been set.

### GetShareOwner

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) GetShareOwner() bool`

GetShareOwner returns the ShareOwner field if non-nil, zero value otherwise.

### GetShareOwnerOk

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) GetShareOwnerOk() (*bool, bool)`

GetShareOwnerOk returns a tuple with the ShareOwner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShareOwner

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) SetShareOwner(v bool)`

SetShareOwner sets ShareOwner field to given value.

### HasShareOwner

`func (o *StructsCosellMicrosoftSalesforceConfigInfo) HasShareOwner() bool`

HasShareOwner returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


