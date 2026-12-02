# DimensionTagConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | Name is the display name of the config (e.g. \&quot;AWS Bedrock mapping\&quot;). | [optional] 
**Partner** | Pointer to [**Partner**](Partner.md) | Partner is the cloud this config head belongs to (AWS/AZURE/GCP). | [optional] 

## Methods

### NewDimensionTagConfig

`func NewDimensionTagConfig() *DimensionTagConfig`

NewDimensionTagConfig instantiates a new DimensionTagConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDimensionTagConfigWithDefaults

`func NewDimensionTagConfigWithDefaults() *DimensionTagConfig`

NewDimensionTagConfigWithDefaults instantiates a new DimensionTagConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *DimensionTagConfig) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *DimensionTagConfig) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *DimensionTagConfig) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *DimensionTagConfig) HasName() bool`

HasName returns a boolean if a field has been set.

### GetPartner

`func (o *DimensionTagConfig) GetPartner() Partner`

GetPartner returns the Partner field if non-nil, zero value otherwise.

### GetPartnerOk

`func (o *DimensionTagConfig) GetPartnerOk() (*Partner, bool)`

GetPartnerOk returns a tuple with the Partner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartner

`func (o *DimensionTagConfig) SetPartner(v Partner)`

SetPartner sets Partner field to given value.

### HasPartner

`func (o *DimensionTagConfig) HasPartner() bool`

HasPartner returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


