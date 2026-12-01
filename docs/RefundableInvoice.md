# RefundableInvoice

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgreementId** | Pointer to **string** |  | [optional] 
**AmountBeforeTax** | Pointer to **string** | AmountBeforeTax is the invoice group&#39;s monetary amount before tax (AWS PricingCurrencyAmount.Amount). It equals MaxAdjustmentAmount on an untouched invoice and exceeds it once part of the invoice has already been adjusted, so the console can show the invoice amount without mislabelling the remaining adjustable balance as the invoice total. Zero when AWS omits the field. | [optional] 
**CurrencyCode** | Pointer to **string** |  | [optional] 
**InvoiceId** | Pointer to **string** |  | [optional] 
**InvoiceType** | Pointer to **string** |  | [optional] 
**InvoicingEntityLegalName** | Pointer to **string** | InvoicingEntityLegalName is the AWS invoicing entity that issued the invoice (e.g. \&quot;Amazon Web Services EMEA SARL\&quot;), for display and diagnosis. | [optional] 
**IssuedTime** | Pointer to **time.Time** |  | [optional] 
**KycRefundRestricted** | Pointer to **bool** | KycRefundRestricted is true when the invoicing entity requires a KYC-verified user with MFA to refund (AWS EMEA SARL). Suger&#39;s assumed integration role can never be such a user, so the client disables selection and the backend rejects submission; the refund must be done in the AWS Marketplace console. | [optional] 
**MaxAdjustmentAmount** | Pointer to **string** |  | [optional] 

## Methods

### NewRefundableInvoice

`func NewRefundableInvoice() *RefundableInvoice`

NewRefundableInvoice instantiates a new RefundableInvoice object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRefundableInvoiceWithDefaults

`func NewRefundableInvoiceWithDefaults() *RefundableInvoice`

NewRefundableInvoiceWithDefaults instantiates a new RefundableInvoice object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgreementId

`func (o *RefundableInvoice) GetAgreementId() string`

GetAgreementId returns the AgreementId field if non-nil, zero value otherwise.

### GetAgreementIdOk

`func (o *RefundableInvoice) GetAgreementIdOk() (*string, bool)`

GetAgreementIdOk returns a tuple with the AgreementId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgreementId

`func (o *RefundableInvoice) SetAgreementId(v string)`

SetAgreementId sets AgreementId field to given value.

### HasAgreementId

`func (o *RefundableInvoice) HasAgreementId() bool`

HasAgreementId returns a boolean if a field has been set.

### GetAmountBeforeTax

`func (o *RefundableInvoice) GetAmountBeforeTax() string`

GetAmountBeforeTax returns the AmountBeforeTax field if non-nil, zero value otherwise.

### GetAmountBeforeTaxOk

`func (o *RefundableInvoice) GetAmountBeforeTaxOk() (*string, bool)`

GetAmountBeforeTaxOk returns a tuple with the AmountBeforeTax field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmountBeforeTax

`func (o *RefundableInvoice) SetAmountBeforeTax(v string)`

SetAmountBeforeTax sets AmountBeforeTax field to given value.

### HasAmountBeforeTax

`func (o *RefundableInvoice) HasAmountBeforeTax() bool`

HasAmountBeforeTax returns a boolean if a field has been set.

### GetCurrencyCode

`func (o *RefundableInvoice) GetCurrencyCode() string`

GetCurrencyCode returns the CurrencyCode field if non-nil, zero value otherwise.

### GetCurrencyCodeOk

`func (o *RefundableInvoice) GetCurrencyCodeOk() (*string, bool)`

GetCurrencyCodeOk returns a tuple with the CurrencyCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrencyCode

`func (o *RefundableInvoice) SetCurrencyCode(v string)`

SetCurrencyCode sets CurrencyCode field to given value.

### HasCurrencyCode

`func (o *RefundableInvoice) HasCurrencyCode() bool`

HasCurrencyCode returns a boolean if a field has been set.

### GetInvoiceId

`func (o *RefundableInvoice) GetInvoiceId() string`

GetInvoiceId returns the InvoiceId field if non-nil, zero value otherwise.

### GetInvoiceIdOk

`func (o *RefundableInvoice) GetInvoiceIdOk() (*string, bool)`

GetInvoiceIdOk returns a tuple with the InvoiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvoiceId

`func (o *RefundableInvoice) SetInvoiceId(v string)`

SetInvoiceId sets InvoiceId field to given value.

### HasInvoiceId

`func (o *RefundableInvoice) HasInvoiceId() bool`

HasInvoiceId returns a boolean if a field has been set.

### GetInvoiceType

`func (o *RefundableInvoice) GetInvoiceType() string`

GetInvoiceType returns the InvoiceType field if non-nil, zero value otherwise.

### GetInvoiceTypeOk

`func (o *RefundableInvoice) GetInvoiceTypeOk() (*string, bool)`

GetInvoiceTypeOk returns a tuple with the InvoiceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvoiceType

`func (o *RefundableInvoice) SetInvoiceType(v string)`

SetInvoiceType sets InvoiceType field to given value.

### HasInvoiceType

`func (o *RefundableInvoice) HasInvoiceType() bool`

HasInvoiceType returns a boolean if a field has been set.

### GetInvoicingEntityLegalName

`func (o *RefundableInvoice) GetInvoicingEntityLegalName() string`

GetInvoicingEntityLegalName returns the InvoicingEntityLegalName field if non-nil, zero value otherwise.

### GetInvoicingEntityLegalNameOk

`func (o *RefundableInvoice) GetInvoicingEntityLegalNameOk() (*string, bool)`

GetInvoicingEntityLegalNameOk returns a tuple with the InvoicingEntityLegalName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvoicingEntityLegalName

`func (o *RefundableInvoice) SetInvoicingEntityLegalName(v string)`

SetInvoicingEntityLegalName sets InvoicingEntityLegalName field to given value.

### HasInvoicingEntityLegalName

`func (o *RefundableInvoice) HasInvoicingEntityLegalName() bool`

HasInvoicingEntityLegalName returns a boolean if a field has been set.

### GetIssuedTime

`func (o *RefundableInvoice) GetIssuedTime() time.Time`

GetIssuedTime returns the IssuedTime field if non-nil, zero value otherwise.

### GetIssuedTimeOk

`func (o *RefundableInvoice) GetIssuedTimeOk() (*time.Time, bool)`

GetIssuedTimeOk returns a tuple with the IssuedTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIssuedTime

`func (o *RefundableInvoice) SetIssuedTime(v time.Time)`

SetIssuedTime sets IssuedTime field to given value.

### HasIssuedTime

`func (o *RefundableInvoice) HasIssuedTime() bool`

HasIssuedTime returns a boolean if a field has been set.

### GetKycRefundRestricted

`func (o *RefundableInvoice) GetKycRefundRestricted() bool`

GetKycRefundRestricted returns the KycRefundRestricted field if non-nil, zero value otherwise.

### GetKycRefundRestrictedOk

`func (o *RefundableInvoice) GetKycRefundRestrictedOk() (*bool, bool)`

GetKycRefundRestrictedOk returns a tuple with the KycRefundRestricted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKycRefundRestricted

`func (o *RefundableInvoice) SetKycRefundRestricted(v bool)`

SetKycRefundRestricted sets KycRefundRestricted field to given value.

### HasKycRefundRestricted

`func (o *RefundableInvoice) HasKycRefundRestricted() bool`

HasKycRefundRestricted returns a boolean if a field has been set.

### GetMaxAdjustmentAmount

`func (o *RefundableInvoice) GetMaxAdjustmentAmount() string`

GetMaxAdjustmentAmount returns the MaxAdjustmentAmount field if non-nil, zero value otherwise.

### GetMaxAdjustmentAmountOk

`func (o *RefundableInvoice) GetMaxAdjustmentAmountOk() (*string, bool)`

GetMaxAdjustmentAmountOk returns a tuple with the MaxAdjustmentAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxAdjustmentAmount

`func (o *RefundableInvoice) SetMaxAdjustmentAmount(v string)`

SetMaxAdjustmentAmount sets MaxAdjustmentAmount field to given value.

### HasMaxAdjustmentAmount

`func (o *RefundableInvoice) HasMaxAdjustmentAmount() bool`

HasMaxAdjustmentAmount returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


