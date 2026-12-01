# CreateBillingRefundRequestItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AdjustmentAmount** | **float32** |  | 
**AgreementId** | Pointer to **string** | AgreementID is the marketplace agreement (billing term) the invoice belongs to. Optional: omit it for the entitlement&#39;s current billing term. | [optional] 
**CurrencyCode** | Pointer to **string** |  | [optional] 
**OriginalInvoiceId** | **string** |  | 

## Methods

### NewCreateBillingRefundRequestItem

`func NewCreateBillingRefundRequestItem(adjustmentAmount float32, originalInvoiceId string, ) *CreateBillingRefundRequestItem`

NewCreateBillingRefundRequestItem instantiates a new CreateBillingRefundRequestItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateBillingRefundRequestItemWithDefaults

`func NewCreateBillingRefundRequestItemWithDefaults() *CreateBillingRefundRequestItem`

NewCreateBillingRefundRequestItemWithDefaults instantiates a new CreateBillingRefundRequestItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAdjustmentAmount

`func (o *CreateBillingRefundRequestItem) GetAdjustmentAmount() float32`

GetAdjustmentAmount returns the AdjustmentAmount field if non-nil, zero value otherwise.

### GetAdjustmentAmountOk

`func (o *CreateBillingRefundRequestItem) GetAdjustmentAmountOk() (*float32, bool)`

GetAdjustmentAmountOk returns a tuple with the AdjustmentAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdjustmentAmount

`func (o *CreateBillingRefundRequestItem) SetAdjustmentAmount(v float32)`

SetAdjustmentAmount sets AdjustmentAmount field to given value.


### GetAgreementId

`func (o *CreateBillingRefundRequestItem) GetAgreementId() string`

GetAgreementId returns the AgreementId field if non-nil, zero value otherwise.

### GetAgreementIdOk

`func (o *CreateBillingRefundRequestItem) GetAgreementIdOk() (*string, bool)`

GetAgreementIdOk returns a tuple with the AgreementId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgreementId

`func (o *CreateBillingRefundRequestItem) SetAgreementId(v string)`

SetAgreementId sets AgreementId field to given value.

### HasAgreementId

`func (o *CreateBillingRefundRequestItem) HasAgreementId() bool`

HasAgreementId returns a boolean if a field has been set.

### GetCurrencyCode

`func (o *CreateBillingRefundRequestItem) GetCurrencyCode() string`

GetCurrencyCode returns the CurrencyCode field if non-nil, zero value otherwise.

### GetCurrencyCodeOk

`func (o *CreateBillingRefundRequestItem) GetCurrencyCodeOk() (*string, bool)`

GetCurrencyCodeOk returns a tuple with the CurrencyCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrencyCode

`func (o *CreateBillingRefundRequestItem) SetCurrencyCode(v string)`

SetCurrencyCode sets CurrencyCode field to given value.

### HasCurrencyCode

`func (o *CreateBillingRefundRequestItem) HasCurrencyCode() bool`

HasCurrencyCode returns a boolean if a field has been set.

### GetOriginalInvoiceId

`func (o *CreateBillingRefundRequestItem) GetOriginalInvoiceId() string`

GetOriginalInvoiceId returns the OriginalInvoiceId field if non-nil, zero value otherwise.

### GetOriginalInvoiceIdOk

`func (o *CreateBillingRefundRequestItem) GetOriginalInvoiceIdOk() (*string, bool)`

GetOriginalInvoiceIdOk returns a tuple with the OriginalInvoiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginalInvoiceId

`func (o *CreateBillingRefundRequestItem) SetOriginalInvoiceId(v string)`

SetOriginalInvoiceId sets OriginalInvoiceId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


