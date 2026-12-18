# OracleCceCommercialLine

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Audit** | Pointer to [**OracleCceAudit**](OracleCceAudit.md) |  | [optional] 
**CommercialLineId** | Pointer to **string** |  | [optional] 
**EstimatedAmount** | Pointer to [**OracleCceAmount**](OracleCceAmount.md) |  | [optional] 
**ProductAttributes** | Pointer to [**[]OracleCceProductAttribute**](OracleCceProductAttribute.md) | ProductAttributes are coded attributes of the line, such as MODEL_PREFERENCE (Model Preference: Codex, GPT). Oracle may add other codes; they are kept and shown as sent. | [optional] 
**ProductId** | Pointer to **string** |  | [optional] 
**ProductName** | Pointer to **string** |  | [optional] 

## Methods

### NewOracleCceCommercialLine

`func NewOracleCceCommercialLine() *OracleCceCommercialLine`

NewOracleCceCommercialLine instantiates a new OracleCceCommercialLine object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOracleCceCommercialLineWithDefaults

`func NewOracleCceCommercialLineWithDefaults() *OracleCceCommercialLine`

NewOracleCceCommercialLineWithDefaults instantiates a new OracleCceCommercialLine object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAudit

`func (o *OracleCceCommercialLine) GetAudit() OracleCceAudit`

GetAudit returns the Audit field if non-nil, zero value otherwise.

### GetAuditOk

`func (o *OracleCceCommercialLine) GetAuditOk() (*OracleCceAudit, bool)`

GetAuditOk returns a tuple with the Audit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudit

`func (o *OracleCceCommercialLine) SetAudit(v OracleCceAudit)`

SetAudit sets Audit field to given value.

### HasAudit

`func (o *OracleCceCommercialLine) HasAudit() bool`

HasAudit returns a boolean if a field has been set.

### GetCommercialLineId

`func (o *OracleCceCommercialLine) GetCommercialLineId() string`

GetCommercialLineId returns the CommercialLineId field if non-nil, zero value otherwise.

### GetCommercialLineIdOk

`func (o *OracleCceCommercialLine) GetCommercialLineIdOk() (*string, bool)`

GetCommercialLineIdOk returns a tuple with the CommercialLineId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommercialLineId

`func (o *OracleCceCommercialLine) SetCommercialLineId(v string)`

SetCommercialLineId sets CommercialLineId field to given value.

### HasCommercialLineId

`func (o *OracleCceCommercialLine) HasCommercialLineId() bool`

HasCommercialLineId returns a boolean if a field has been set.

### GetEstimatedAmount

`func (o *OracleCceCommercialLine) GetEstimatedAmount() OracleCceAmount`

GetEstimatedAmount returns the EstimatedAmount field if non-nil, zero value otherwise.

### GetEstimatedAmountOk

`func (o *OracleCceCommercialLine) GetEstimatedAmountOk() (*OracleCceAmount, bool)`

GetEstimatedAmountOk returns a tuple with the EstimatedAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimatedAmount

`func (o *OracleCceCommercialLine) SetEstimatedAmount(v OracleCceAmount)`

SetEstimatedAmount sets EstimatedAmount field to given value.

### HasEstimatedAmount

`func (o *OracleCceCommercialLine) HasEstimatedAmount() bool`

HasEstimatedAmount returns a boolean if a field has been set.

### GetProductAttributes

`func (o *OracleCceCommercialLine) GetProductAttributes() []OracleCceProductAttribute`

GetProductAttributes returns the ProductAttributes field if non-nil, zero value otherwise.

### GetProductAttributesOk

`func (o *OracleCceCommercialLine) GetProductAttributesOk() (*[]OracleCceProductAttribute, bool)`

GetProductAttributesOk returns a tuple with the ProductAttributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductAttributes

`func (o *OracleCceCommercialLine) SetProductAttributes(v []OracleCceProductAttribute)`

SetProductAttributes sets ProductAttributes field to given value.

### HasProductAttributes

`func (o *OracleCceCommercialLine) HasProductAttributes() bool`

HasProductAttributes returns a boolean if a field has been set.

### GetProductId

`func (o *OracleCceCommercialLine) GetProductId() string`

GetProductId returns the ProductId field if non-nil, zero value otherwise.

### GetProductIdOk

`func (o *OracleCceCommercialLine) GetProductIdOk() (*string, bool)`

GetProductIdOk returns a tuple with the ProductId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductId

`func (o *OracleCceCommercialLine) SetProductId(v string)`

SetProductId sets ProductId field to given value.

### HasProductId

`func (o *OracleCceCommercialLine) HasProductId() bool`

HasProductId returns a boolean if a field has been set.

### GetProductName

`func (o *OracleCceCommercialLine) GetProductName() string`

GetProductName returns the ProductName field if non-nil, zero value otherwise.

### GetProductNameOk

`func (o *OracleCceCommercialLine) GetProductNameOk() (*string, bool)`

GetProductNameOk returns a tuple with the ProductName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductName

`func (o *OracleCceCommercialLine) SetProductName(v string)`

SetProductName sets ProductName field to given value.

### HasProductName

`func (o *OracleCceCommercialLine) HasProductName() bool`

HasProductName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


