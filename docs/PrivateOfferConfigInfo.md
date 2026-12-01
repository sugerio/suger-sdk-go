# PrivateOfferConfigInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AutoAddContactTags** | Pointer to **[]string** | Product tags whose contacts a new direct private offer starts with: the contacts at the buyer&#39;s email domain carrying the tag, filed by hand or routed. | [optional] 
**DimensionTagConfigs** | Pointer to [**[]DimensionTagConfig**](DimensionTagConfig.md) | Per-cloud tagging config heads (one per AWS/AZURE/GCP), mirroring the Salesforce/HubSpot config-head pattern. The tag rows live in the dimension_tag_set table, not here. | [optional] 
**EnableContactRouting** | Pointer to **bool** | Fans a product&#39;s tag values onto its offers&#39; contacts as they are tagged or attached. Turning it off stops new fan-out; it never removes a value a contact already carries. | [optional] 
**EnableDimensionTagging** | Pointer to **bool** | Enable Dimension Tagging &amp; Discount Groups for this org. Default false: when off, offer creation behaves exactly as today (flat per-dimension pricing) and the tagging UI is hidden. | [optional] 
**EnableListProductFilter** | Pointer to **bool** | Enable the filter on the product listing API. Default is false. | [optional] 
**HubspotFieldMappingConfig** | Pointer to [**OfferFieldMappingConfigInfo**](OfferFieldMappingConfigInfo.md) | The config info for offer field mapping from a hubspot object | [optional] 
**ListProductFilterCode** | Pointer to **string** | The product filter code (Javascript) for the product listing API if enabled. It is executed in a secure JS sandbox environment to filter the products. | [optional] 
**ProductDefaultOfferValues** | Pointer to [**map[string]ProductDefaultOfferValues**](ProductDefaultOfferValues.md) | Per-product default offer values applied when creating a fresh GCP private offer. Keyed by product ID. Only GCP private offers are supported initially. Clone-offer values always win over these defaults; defaults only apply to truly-fresh offers. | [optional] 
**ProductTagConfigs** | Pointer to [**[]ProductTagConfig**](ProductTagConfig.md) | Per-cloud product-tagging config heads, mirroring DimensionTagConfigs. A cloud only shows on the settings page once its head exists; the tag values themselves live on the products. | [optional] 
**SalesforceFieldMappingConfig** | Pointer to [**OfferFieldMappingConfigInfo**](OfferFieldMappingConfigInfo.md) | The config info for offer field mapping from a Salesforce object | [optional] 

## Methods

### NewPrivateOfferConfigInfo

`func NewPrivateOfferConfigInfo() *PrivateOfferConfigInfo`

NewPrivateOfferConfigInfo instantiates a new PrivateOfferConfigInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPrivateOfferConfigInfoWithDefaults

`func NewPrivateOfferConfigInfoWithDefaults() *PrivateOfferConfigInfo`

NewPrivateOfferConfigInfoWithDefaults instantiates a new PrivateOfferConfigInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAutoAddContactTags

`func (o *PrivateOfferConfigInfo) GetAutoAddContactTags() []string`

GetAutoAddContactTags returns the AutoAddContactTags field if non-nil, zero value otherwise.

### GetAutoAddContactTagsOk

`func (o *PrivateOfferConfigInfo) GetAutoAddContactTagsOk() (*[]string, bool)`

GetAutoAddContactTagsOk returns a tuple with the AutoAddContactTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoAddContactTags

`func (o *PrivateOfferConfigInfo) SetAutoAddContactTags(v []string)`

SetAutoAddContactTags sets AutoAddContactTags field to given value.

### HasAutoAddContactTags

`func (o *PrivateOfferConfigInfo) HasAutoAddContactTags() bool`

HasAutoAddContactTags returns a boolean if a field has been set.

### GetDimensionTagConfigs

`func (o *PrivateOfferConfigInfo) GetDimensionTagConfigs() []DimensionTagConfig`

GetDimensionTagConfigs returns the DimensionTagConfigs field if non-nil, zero value otherwise.

### GetDimensionTagConfigsOk

`func (o *PrivateOfferConfigInfo) GetDimensionTagConfigsOk() (*[]DimensionTagConfig, bool)`

GetDimensionTagConfigsOk returns a tuple with the DimensionTagConfigs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDimensionTagConfigs

`func (o *PrivateOfferConfigInfo) SetDimensionTagConfigs(v []DimensionTagConfig)`

SetDimensionTagConfigs sets DimensionTagConfigs field to given value.

### HasDimensionTagConfigs

`func (o *PrivateOfferConfigInfo) HasDimensionTagConfigs() bool`

HasDimensionTagConfigs returns a boolean if a field has been set.

### GetEnableContactRouting

`func (o *PrivateOfferConfigInfo) GetEnableContactRouting() bool`

GetEnableContactRouting returns the EnableContactRouting field if non-nil, zero value otherwise.

### GetEnableContactRoutingOk

`func (o *PrivateOfferConfigInfo) GetEnableContactRoutingOk() (*bool, bool)`

GetEnableContactRoutingOk returns a tuple with the EnableContactRouting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableContactRouting

`func (o *PrivateOfferConfigInfo) SetEnableContactRouting(v bool)`

SetEnableContactRouting sets EnableContactRouting field to given value.

### HasEnableContactRouting

`func (o *PrivateOfferConfigInfo) HasEnableContactRouting() bool`

HasEnableContactRouting returns a boolean if a field has been set.

### GetEnableDimensionTagging

`func (o *PrivateOfferConfigInfo) GetEnableDimensionTagging() bool`

GetEnableDimensionTagging returns the EnableDimensionTagging field if non-nil, zero value otherwise.

### GetEnableDimensionTaggingOk

`func (o *PrivateOfferConfigInfo) GetEnableDimensionTaggingOk() (*bool, bool)`

GetEnableDimensionTaggingOk returns a tuple with the EnableDimensionTagging field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableDimensionTagging

`func (o *PrivateOfferConfigInfo) SetEnableDimensionTagging(v bool)`

SetEnableDimensionTagging sets EnableDimensionTagging field to given value.

### HasEnableDimensionTagging

`func (o *PrivateOfferConfigInfo) HasEnableDimensionTagging() bool`

HasEnableDimensionTagging returns a boolean if a field has been set.

### GetEnableListProductFilter

`func (o *PrivateOfferConfigInfo) GetEnableListProductFilter() bool`

GetEnableListProductFilter returns the EnableListProductFilter field if non-nil, zero value otherwise.

### GetEnableListProductFilterOk

`func (o *PrivateOfferConfigInfo) GetEnableListProductFilterOk() (*bool, bool)`

GetEnableListProductFilterOk returns a tuple with the EnableListProductFilter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableListProductFilter

`func (o *PrivateOfferConfigInfo) SetEnableListProductFilter(v bool)`

SetEnableListProductFilter sets EnableListProductFilter field to given value.

### HasEnableListProductFilter

`func (o *PrivateOfferConfigInfo) HasEnableListProductFilter() bool`

HasEnableListProductFilter returns a boolean if a field has been set.

### GetHubspotFieldMappingConfig

`func (o *PrivateOfferConfigInfo) GetHubspotFieldMappingConfig() OfferFieldMappingConfigInfo`

GetHubspotFieldMappingConfig returns the HubspotFieldMappingConfig field if non-nil, zero value otherwise.

### GetHubspotFieldMappingConfigOk

`func (o *PrivateOfferConfigInfo) GetHubspotFieldMappingConfigOk() (*OfferFieldMappingConfigInfo, bool)`

GetHubspotFieldMappingConfigOk returns a tuple with the HubspotFieldMappingConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHubspotFieldMappingConfig

`func (o *PrivateOfferConfigInfo) SetHubspotFieldMappingConfig(v OfferFieldMappingConfigInfo)`

SetHubspotFieldMappingConfig sets HubspotFieldMappingConfig field to given value.

### HasHubspotFieldMappingConfig

`func (o *PrivateOfferConfigInfo) HasHubspotFieldMappingConfig() bool`

HasHubspotFieldMappingConfig returns a boolean if a field has been set.

### GetListProductFilterCode

`func (o *PrivateOfferConfigInfo) GetListProductFilterCode() string`

GetListProductFilterCode returns the ListProductFilterCode field if non-nil, zero value otherwise.

### GetListProductFilterCodeOk

`func (o *PrivateOfferConfigInfo) GetListProductFilterCodeOk() (*string, bool)`

GetListProductFilterCodeOk returns a tuple with the ListProductFilterCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetListProductFilterCode

`func (o *PrivateOfferConfigInfo) SetListProductFilterCode(v string)`

SetListProductFilterCode sets ListProductFilterCode field to given value.

### HasListProductFilterCode

`func (o *PrivateOfferConfigInfo) HasListProductFilterCode() bool`

HasListProductFilterCode returns a boolean if a field has been set.

### GetProductDefaultOfferValues

`func (o *PrivateOfferConfigInfo) GetProductDefaultOfferValues() map[string]ProductDefaultOfferValues`

GetProductDefaultOfferValues returns the ProductDefaultOfferValues field if non-nil, zero value otherwise.

### GetProductDefaultOfferValuesOk

`func (o *PrivateOfferConfigInfo) GetProductDefaultOfferValuesOk() (*map[string]ProductDefaultOfferValues, bool)`

GetProductDefaultOfferValuesOk returns a tuple with the ProductDefaultOfferValues field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductDefaultOfferValues

`func (o *PrivateOfferConfigInfo) SetProductDefaultOfferValues(v map[string]ProductDefaultOfferValues)`

SetProductDefaultOfferValues sets ProductDefaultOfferValues field to given value.

### HasProductDefaultOfferValues

`func (o *PrivateOfferConfigInfo) HasProductDefaultOfferValues() bool`

HasProductDefaultOfferValues returns a boolean if a field has been set.

### GetProductTagConfigs

`func (o *PrivateOfferConfigInfo) GetProductTagConfigs() []ProductTagConfig`

GetProductTagConfigs returns the ProductTagConfigs field if non-nil, zero value otherwise.

### GetProductTagConfigsOk

`func (o *PrivateOfferConfigInfo) GetProductTagConfigsOk() (*[]ProductTagConfig, bool)`

GetProductTagConfigsOk returns a tuple with the ProductTagConfigs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductTagConfigs

`func (o *PrivateOfferConfigInfo) SetProductTagConfigs(v []ProductTagConfig)`

SetProductTagConfigs sets ProductTagConfigs field to given value.

### HasProductTagConfigs

`func (o *PrivateOfferConfigInfo) HasProductTagConfigs() bool`

HasProductTagConfigs returns a boolean if a field has been set.

### GetSalesforceFieldMappingConfig

`func (o *PrivateOfferConfigInfo) GetSalesforceFieldMappingConfig() OfferFieldMappingConfigInfo`

GetSalesforceFieldMappingConfig returns the SalesforceFieldMappingConfig field if non-nil, zero value otherwise.

### GetSalesforceFieldMappingConfigOk

`func (o *PrivateOfferConfigInfo) GetSalesforceFieldMappingConfigOk() (*OfferFieldMappingConfigInfo, bool)`

GetSalesforceFieldMappingConfigOk returns a tuple with the SalesforceFieldMappingConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesforceFieldMappingConfig

`func (o *PrivateOfferConfigInfo) SetSalesforceFieldMappingConfig(v OfferFieldMappingConfigInfo)`

SetSalesforceFieldMappingConfig sets SalesforceFieldMappingConfig field to given value.

### HasSalesforceFieldMappingConfig

`func (o *PrivateOfferConfigInfo) HasSalesforceFieldMappingConfig() bool`

HasSalesforceFieldMappingConfig returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


