# OracleOfferResourceBundle

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Quantity** | Pointer to **int32** | Quantity is the quantity of resources in the bundle. | [optional] 
**ResourceIDs** | Pointer to **[]string** | ResourceIDs are the OCIDs of the resources (listing OCIDs for LISTING bundles). Oracle&#39;s wire name is resourceIds; Suger serializes it as resourceIDs. | [optional] 
**Type** | Pointer to **string** | Type is the bundle type, e.g. LISTING. | [optional] 
**UnitOfMeasurement** | Pointer to **string** | UnitOfMeasurement is the unit, e.g. CREDITS, INSTANCES, OCPU_PER_HOUR. | [optional] 

## Methods

### NewOracleOfferResourceBundle

`func NewOracleOfferResourceBundle() *OracleOfferResourceBundle`

NewOracleOfferResourceBundle instantiates a new OracleOfferResourceBundle object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOracleOfferResourceBundleWithDefaults

`func NewOracleOfferResourceBundleWithDefaults() *OracleOfferResourceBundle`

NewOracleOfferResourceBundleWithDefaults instantiates a new OracleOfferResourceBundle object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetQuantity

`func (o *OracleOfferResourceBundle) GetQuantity() int32`

GetQuantity returns the Quantity field if non-nil, zero value otherwise.

### GetQuantityOk

`func (o *OracleOfferResourceBundle) GetQuantityOk() (*int32, bool)`

GetQuantityOk returns a tuple with the Quantity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuantity

`func (o *OracleOfferResourceBundle) SetQuantity(v int32)`

SetQuantity sets Quantity field to given value.

### HasQuantity

`func (o *OracleOfferResourceBundle) HasQuantity() bool`

HasQuantity returns a boolean if a field has been set.

### GetResourceIDs

`func (o *OracleOfferResourceBundle) GetResourceIDs() []string`

GetResourceIDs returns the ResourceIDs field if non-nil, zero value otherwise.

### GetResourceIDsOk

`func (o *OracleOfferResourceBundle) GetResourceIDsOk() (*[]string, bool)`

GetResourceIDsOk returns a tuple with the ResourceIDs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceIDs

`func (o *OracleOfferResourceBundle) SetResourceIDs(v []string)`

SetResourceIDs sets ResourceIDs field to given value.

### HasResourceIDs

`func (o *OracleOfferResourceBundle) HasResourceIDs() bool`

HasResourceIDs returns a boolean if a field has been set.

### GetType

`func (o *OracleOfferResourceBundle) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OracleOfferResourceBundle) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OracleOfferResourceBundle) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *OracleOfferResourceBundle) HasType() bool`

HasType returns a boolean if a field has been set.

### GetUnitOfMeasurement

`func (o *OracleOfferResourceBundle) GetUnitOfMeasurement() string`

GetUnitOfMeasurement returns the UnitOfMeasurement field if non-nil, zero value otherwise.

### GetUnitOfMeasurementOk

`func (o *OracleOfferResourceBundle) GetUnitOfMeasurementOk() (*string, bool)`

GetUnitOfMeasurementOk returns a tuple with the UnitOfMeasurement field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnitOfMeasurement

`func (o *OracleOfferResourceBundle) SetUnitOfMeasurement(v string)`

SetUnitOfMeasurement sets UnitOfMeasurement field to given value.

### HasUnitOfMeasurement

`func (o *OracleOfferResourceBundle) HasUnitOfMeasurement() bool`

HasUnitOfMeasurement returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


