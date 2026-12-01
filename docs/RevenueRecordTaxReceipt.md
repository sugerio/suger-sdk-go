# RevenueRecordTaxReceipt

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Partner** | Pointer to **string** | Partner is the tax provider that filed the reconciliation group (e.g. \&quot;AVALARA\&quot;, \&quot;STRIPE\&quot;). | [optional] 
**RecordCode** | Pointer to **string** | RecordCode is the SALE transaction code (suger-tax-&lt;saleInvoiceId&gt;) the provider filed the group under. | [optional] 
**RefundRecordCodes** | Pointer to **map[string]string** | RefundRecordCodes maps each refund invoice id to its ReturnInvoice code (suger-tax-&lt;refundInvoiceId&gt;). A later-period refund files its own ReturnInvoice, so the receipt records the whole reconciled group, not just the sale (PE-11062 T139/D28). Empty/absent when the group is a lone sale. | [optional] 

## Methods

### NewRevenueRecordTaxReceipt

`func NewRevenueRecordTaxReceipt() *RevenueRecordTaxReceipt`

NewRevenueRecordTaxReceipt instantiates a new RevenueRecordTaxReceipt object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRevenueRecordTaxReceiptWithDefaults

`func NewRevenueRecordTaxReceiptWithDefaults() *RevenueRecordTaxReceipt`

NewRevenueRecordTaxReceiptWithDefaults instantiates a new RevenueRecordTaxReceipt object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPartner

`func (o *RevenueRecordTaxReceipt) GetPartner() string`

GetPartner returns the Partner field if non-nil, zero value otherwise.

### GetPartnerOk

`func (o *RevenueRecordTaxReceipt) GetPartnerOk() (*string, bool)`

GetPartnerOk returns a tuple with the Partner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartner

`func (o *RevenueRecordTaxReceipt) SetPartner(v string)`

SetPartner sets Partner field to given value.

### HasPartner

`func (o *RevenueRecordTaxReceipt) HasPartner() bool`

HasPartner returns a boolean if a field has been set.

### GetRecordCode

`func (o *RevenueRecordTaxReceipt) GetRecordCode() string`

GetRecordCode returns the RecordCode field if non-nil, zero value otherwise.

### GetRecordCodeOk

`func (o *RevenueRecordTaxReceipt) GetRecordCodeOk() (*string, bool)`

GetRecordCodeOk returns a tuple with the RecordCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecordCode

`func (o *RevenueRecordTaxReceipt) SetRecordCode(v string)`

SetRecordCode sets RecordCode field to given value.

### HasRecordCode

`func (o *RevenueRecordTaxReceipt) HasRecordCode() bool`

HasRecordCode returns a boolean if a field has been set.

### GetRefundRecordCodes

`func (o *RevenueRecordTaxReceipt) GetRefundRecordCodes() map[string]string`

GetRefundRecordCodes returns the RefundRecordCodes field if non-nil, zero value otherwise.

### GetRefundRecordCodesOk

`func (o *RevenueRecordTaxReceipt) GetRefundRecordCodesOk() (*map[string]string, bool)`

GetRefundRecordCodesOk returns a tuple with the RefundRecordCodes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefundRecordCodes

`func (o *RevenueRecordTaxReceipt) SetRefundRecordCodes(v map[string]string)`

SetRefundRecordCodes sets RefundRecordCodes field to given value.

### HasRefundRecordCodes

`func (o *RevenueRecordTaxReceipt) HasRefundRecordCodes() bool`

HasRefundRecordCodes returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


