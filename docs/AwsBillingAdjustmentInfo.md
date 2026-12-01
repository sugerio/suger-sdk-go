# AwsBillingAdjustmentInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AdjustmentAmountBeforeTax** | Pointer to **string** |  | [optional] 
**AgreementId** | Pointer to **string** |  | [optional] 
**AwsDenialReason** | Pointer to [**StructsAwsDenialReason**](StructsAwsDenialReason.md) |  | [optional] 
**ClientToken** | Pointer to **string** |  | [optional] 
**CurrencyCode** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**MaxAdjustmentAmount** | Pointer to **string** |  | [optional] 
**OriginalInvoiceId** | Pointer to **string** |  | [optional] 
**ReasonCode** | Pointer to [**BillingRefundReasonCode**](BillingRefundReasonCode.md) |  | [optional] 

## Methods

### NewAwsBillingAdjustmentInfo

`func NewAwsBillingAdjustmentInfo() *AwsBillingAdjustmentInfo`

NewAwsBillingAdjustmentInfo instantiates a new AwsBillingAdjustmentInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsBillingAdjustmentInfoWithDefaults

`func NewAwsBillingAdjustmentInfoWithDefaults() *AwsBillingAdjustmentInfo`

NewAwsBillingAdjustmentInfoWithDefaults instantiates a new AwsBillingAdjustmentInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAdjustmentAmountBeforeTax

`func (o *AwsBillingAdjustmentInfo) GetAdjustmentAmountBeforeTax() string`

GetAdjustmentAmountBeforeTax returns the AdjustmentAmountBeforeTax field if non-nil, zero value otherwise.

### GetAdjustmentAmountBeforeTaxOk

`func (o *AwsBillingAdjustmentInfo) GetAdjustmentAmountBeforeTaxOk() (*string, bool)`

GetAdjustmentAmountBeforeTaxOk returns a tuple with the AdjustmentAmountBeforeTax field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdjustmentAmountBeforeTax

`func (o *AwsBillingAdjustmentInfo) SetAdjustmentAmountBeforeTax(v string)`

SetAdjustmentAmountBeforeTax sets AdjustmentAmountBeforeTax field to given value.

### HasAdjustmentAmountBeforeTax

`func (o *AwsBillingAdjustmentInfo) HasAdjustmentAmountBeforeTax() bool`

HasAdjustmentAmountBeforeTax returns a boolean if a field has been set.

### GetAgreementId

`func (o *AwsBillingAdjustmentInfo) GetAgreementId() string`

GetAgreementId returns the AgreementId field if non-nil, zero value otherwise.

### GetAgreementIdOk

`func (o *AwsBillingAdjustmentInfo) GetAgreementIdOk() (*string, bool)`

GetAgreementIdOk returns a tuple with the AgreementId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgreementId

`func (o *AwsBillingAdjustmentInfo) SetAgreementId(v string)`

SetAgreementId sets AgreementId field to given value.

### HasAgreementId

`func (o *AwsBillingAdjustmentInfo) HasAgreementId() bool`

HasAgreementId returns a boolean if a field has been set.

### GetAwsDenialReason

`func (o *AwsBillingAdjustmentInfo) GetAwsDenialReason() StructsAwsDenialReason`

GetAwsDenialReason returns the AwsDenialReason field if non-nil, zero value otherwise.

### GetAwsDenialReasonOk

`func (o *AwsBillingAdjustmentInfo) GetAwsDenialReasonOk() (*StructsAwsDenialReason, bool)`

GetAwsDenialReasonOk returns a tuple with the AwsDenialReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsDenialReason

`func (o *AwsBillingAdjustmentInfo) SetAwsDenialReason(v StructsAwsDenialReason)`

SetAwsDenialReason sets AwsDenialReason field to given value.

### HasAwsDenialReason

`func (o *AwsBillingAdjustmentInfo) HasAwsDenialReason() bool`

HasAwsDenialReason returns a boolean if a field has been set.

### GetClientToken

`func (o *AwsBillingAdjustmentInfo) GetClientToken() string`

GetClientToken returns the ClientToken field if non-nil, zero value otherwise.

### GetClientTokenOk

`func (o *AwsBillingAdjustmentInfo) GetClientTokenOk() (*string, bool)`

GetClientTokenOk returns a tuple with the ClientToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientToken

`func (o *AwsBillingAdjustmentInfo) SetClientToken(v string)`

SetClientToken sets ClientToken field to given value.

### HasClientToken

`func (o *AwsBillingAdjustmentInfo) HasClientToken() bool`

HasClientToken returns a boolean if a field has been set.

### GetCurrencyCode

`func (o *AwsBillingAdjustmentInfo) GetCurrencyCode() string`

GetCurrencyCode returns the CurrencyCode field if non-nil, zero value otherwise.

### GetCurrencyCodeOk

`func (o *AwsBillingAdjustmentInfo) GetCurrencyCodeOk() (*string, bool)`

GetCurrencyCodeOk returns a tuple with the CurrencyCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrencyCode

`func (o *AwsBillingAdjustmentInfo) SetCurrencyCode(v string)`

SetCurrencyCode sets CurrencyCode field to given value.

### HasCurrencyCode

`func (o *AwsBillingAdjustmentInfo) HasCurrencyCode() bool`

HasCurrencyCode returns a boolean if a field has been set.

### GetDescription

`func (o *AwsBillingAdjustmentInfo) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *AwsBillingAdjustmentInfo) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *AwsBillingAdjustmentInfo) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *AwsBillingAdjustmentInfo) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetMaxAdjustmentAmount

`func (o *AwsBillingAdjustmentInfo) GetMaxAdjustmentAmount() string`

GetMaxAdjustmentAmount returns the MaxAdjustmentAmount field if non-nil, zero value otherwise.

### GetMaxAdjustmentAmountOk

`func (o *AwsBillingAdjustmentInfo) GetMaxAdjustmentAmountOk() (*string, bool)`

GetMaxAdjustmentAmountOk returns a tuple with the MaxAdjustmentAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxAdjustmentAmount

`func (o *AwsBillingAdjustmentInfo) SetMaxAdjustmentAmount(v string)`

SetMaxAdjustmentAmount sets MaxAdjustmentAmount field to given value.

### HasMaxAdjustmentAmount

`func (o *AwsBillingAdjustmentInfo) HasMaxAdjustmentAmount() bool`

HasMaxAdjustmentAmount returns a boolean if a field has been set.

### GetOriginalInvoiceId

`func (o *AwsBillingAdjustmentInfo) GetOriginalInvoiceId() string`

GetOriginalInvoiceId returns the OriginalInvoiceId field if non-nil, zero value otherwise.

### GetOriginalInvoiceIdOk

`func (o *AwsBillingAdjustmentInfo) GetOriginalInvoiceIdOk() (*string, bool)`

GetOriginalInvoiceIdOk returns a tuple with the OriginalInvoiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginalInvoiceId

`func (o *AwsBillingAdjustmentInfo) SetOriginalInvoiceId(v string)`

SetOriginalInvoiceId sets OriginalInvoiceId field to given value.

### HasOriginalInvoiceId

`func (o *AwsBillingAdjustmentInfo) HasOriginalInvoiceId() bool`

HasOriginalInvoiceId returns a boolean if a field has been set.

### GetReasonCode

`func (o *AwsBillingAdjustmentInfo) GetReasonCode() BillingRefundReasonCode`

GetReasonCode returns the ReasonCode field if non-nil, zero value otherwise.

### GetReasonCodeOk

`func (o *AwsBillingAdjustmentInfo) GetReasonCodeOk() (*BillingRefundReasonCode, bool)`

GetReasonCodeOk returns a tuple with the ReasonCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReasonCode

`func (o *AwsBillingAdjustmentInfo) SetReasonCode(v BillingRefundReasonCode)`

SetReasonCode sets ReasonCode field to given value.

### HasReasonCode

`func (o *AwsBillingAdjustmentInfo) HasReasonCode() bool`

HasReasonCode returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


