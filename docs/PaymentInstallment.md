# PaymentInstallment

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Amount** | Pointer to **float32** | The amount the buyer has paid for this installment. If there is a discount off the original price, the amount is the discounted price. | [optional] 
**ChargeOn** | Pointer to **time.Time** | When the buyer will be charged for this installment. If it is null, the buyer will be charged on the effective date of the entitlement. | [optional] 
**ChargeOnStr** | Pointer to **string** | The charge on date in string format. It is used for front-end display only. | [optional] 
**Credit** | Pointer to **float32** | Used in GCP Marketplace private offer as one-time credit. Default as zero if there is no credit. | [optional] 
**DiscountGroupApplications** | Pointer to [**[]OfferDiscountGroupApplication**](OfferDiscountGroupApplication.md) | DiscountGroupApplications is the per-installment tag-based discount configuration (front-end-computed, backend store-only). It mirrors OfferInfo.DiscountGroupApplications but is scoped to this installment so GCP PREPAY offers can carry different metric discounts per installment under the dimension-tag (\&quot;ON\&quot;) mode. It is an audit / re-render / re-resolve input — NOT the price source of truth (the submitted price is SkuDiscounts + DiscountPercentage).  Unlike the offer-level OfferInfo.DiscountGroupApplications (retained across marketplace sync), this per-installment field is BEST-EFFORT: preserved on Suger-side info writes (draft save / edit), but the GCP marketplace-sync path rebuilds PaymentInstallments from GCP-derived fields and may drop it. After such a sync the panel re-hydrates flat from SkuDiscounts, so the price is always correct and only the group-structure fidelity degrades. Do not assume durability through GCP sync. | [optional] 
**DiscountPercentage** | Pointer to **float32** | The discount percentage off the original price. For GCP Marketplace, it can be discount off the commitment amount or discount off the usage price. The value is between 0 to 100. For example, 20 means 20% off. Absent if it was never set; a saved 0 is returned as 0. | [optional] 
**InvoiceOnAcceptance** | Pointer to **bool** | For AWS agreement-based offers, invoice on acceptance instead of on a fixed date. The charge date is resolved to UTC today when the draft is submitted. | [optional] 
**OriginalAmount** | Pointer to **float32** | The original amount before discount if there is a discount off the original price. nil if there is no discount. | [optional] 
**PreviousCreditBalancePolicy** | Pointer to [**GcpPreviousCreditBalancePolicy**](GcpPreviousCreditBalancePolicy.md) | PreviousCreditBalancePolicy decides whether the unused commitment balance and free credit carried from the PRIOR installment survive into this one. GCP exposes it as a property of the commitment, so it only applies to a committed-use (CUD) usage plan on Custom payment recurrence; it is meaningless on the first installment, which has no prior balance.  The empty zero value is equivalent to GcpPreviousCreditBalancePolicy_UNSPECIFIED — every offer predating this field carries it, and both mean the balance rolls over. | [optional] 
**SkuDiscounts** | Pointer to [**[]GcpOfferSkuDiscount**](GcpOfferSkuDiscount.md) | SkuDiscounts contains per-metric discount percentages for GCP marketplace offers (PREPAY). Each entry specifies a discount for a specific usage metric identified by its metricId (from the plan&#39;s priceInfo.usageFees). When specified, these per-SKU discounts are applied instead of the general DiscountPercentage for the corresponding metrics. The general DiscountPercentage still applies to metrics not listed in SkuDiscounts. | [optional] 

## Methods

### NewPaymentInstallment

`func NewPaymentInstallment() *PaymentInstallment`

NewPaymentInstallment instantiates a new PaymentInstallment object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPaymentInstallmentWithDefaults

`func NewPaymentInstallmentWithDefaults() *PaymentInstallment`

NewPaymentInstallmentWithDefaults instantiates a new PaymentInstallment object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAmount

`func (o *PaymentInstallment) GetAmount() float32`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *PaymentInstallment) GetAmountOk() (*float32, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *PaymentInstallment) SetAmount(v float32)`

SetAmount sets Amount field to given value.

### HasAmount

`func (o *PaymentInstallment) HasAmount() bool`

HasAmount returns a boolean if a field has been set.

### GetChargeOn

`func (o *PaymentInstallment) GetChargeOn() time.Time`

GetChargeOn returns the ChargeOn field if non-nil, zero value otherwise.

### GetChargeOnOk

`func (o *PaymentInstallment) GetChargeOnOk() (*time.Time, bool)`

GetChargeOnOk returns a tuple with the ChargeOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargeOn

`func (o *PaymentInstallment) SetChargeOn(v time.Time)`

SetChargeOn sets ChargeOn field to given value.

### HasChargeOn

`func (o *PaymentInstallment) HasChargeOn() bool`

HasChargeOn returns a boolean if a field has been set.

### GetChargeOnStr

`func (o *PaymentInstallment) GetChargeOnStr() string`

GetChargeOnStr returns the ChargeOnStr field if non-nil, zero value otherwise.

### GetChargeOnStrOk

`func (o *PaymentInstallment) GetChargeOnStrOk() (*string, bool)`

GetChargeOnStrOk returns a tuple with the ChargeOnStr field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargeOnStr

`func (o *PaymentInstallment) SetChargeOnStr(v string)`

SetChargeOnStr sets ChargeOnStr field to given value.

### HasChargeOnStr

`func (o *PaymentInstallment) HasChargeOnStr() bool`

HasChargeOnStr returns a boolean if a field has been set.

### GetCredit

`func (o *PaymentInstallment) GetCredit() float32`

GetCredit returns the Credit field if non-nil, zero value otherwise.

### GetCreditOk

`func (o *PaymentInstallment) GetCreditOk() (*float32, bool)`

GetCreditOk returns a tuple with the Credit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredit

`func (o *PaymentInstallment) SetCredit(v float32)`

SetCredit sets Credit field to given value.

### HasCredit

`func (o *PaymentInstallment) HasCredit() bool`

HasCredit returns a boolean if a field has been set.

### GetDiscountGroupApplications

`func (o *PaymentInstallment) GetDiscountGroupApplications() []OfferDiscountGroupApplication`

GetDiscountGroupApplications returns the DiscountGroupApplications field if non-nil, zero value otherwise.

### GetDiscountGroupApplicationsOk

`func (o *PaymentInstallment) GetDiscountGroupApplicationsOk() (*[]OfferDiscountGroupApplication, bool)`

GetDiscountGroupApplicationsOk returns a tuple with the DiscountGroupApplications field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiscountGroupApplications

`func (o *PaymentInstallment) SetDiscountGroupApplications(v []OfferDiscountGroupApplication)`

SetDiscountGroupApplications sets DiscountGroupApplications field to given value.

### HasDiscountGroupApplications

`func (o *PaymentInstallment) HasDiscountGroupApplications() bool`

HasDiscountGroupApplications returns a boolean if a field has been set.

### GetDiscountPercentage

`func (o *PaymentInstallment) GetDiscountPercentage() float32`

GetDiscountPercentage returns the DiscountPercentage field if non-nil, zero value otherwise.

### GetDiscountPercentageOk

`func (o *PaymentInstallment) GetDiscountPercentageOk() (*float32, bool)`

GetDiscountPercentageOk returns a tuple with the DiscountPercentage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiscountPercentage

`func (o *PaymentInstallment) SetDiscountPercentage(v float32)`

SetDiscountPercentage sets DiscountPercentage field to given value.

### HasDiscountPercentage

`func (o *PaymentInstallment) HasDiscountPercentage() bool`

HasDiscountPercentage returns a boolean if a field has been set.

### GetInvoiceOnAcceptance

`func (o *PaymentInstallment) GetInvoiceOnAcceptance() bool`

GetInvoiceOnAcceptance returns the InvoiceOnAcceptance field if non-nil, zero value otherwise.

### GetInvoiceOnAcceptanceOk

`func (o *PaymentInstallment) GetInvoiceOnAcceptanceOk() (*bool, bool)`

GetInvoiceOnAcceptanceOk returns a tuple with the InvoiceOnAcceptance field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvoiceOnAcceptance

`func (o *PaymentInstallment) SetInvoiceOnAcceptance(v bool)`

SetInvoiceOnAcceptance sets InvoiceOnAcceptance field to given value.

### HasInvoiceOnAcceptance

`func (o *PaymentInstallment) HasInvoiceOnAcceptance() bool`

HasInvoiceOnAcceptance returns a boolean if a field has been set.

### GetOriginalAmount

`func (o *PaymentInstallment) GetOriginalAmount() float32`

GetOriginalAmount returns the OriginalAmount field if non-nil, zero value otherwise.

### GetOriginalAmountOk

`func (o *PaymentInstallment) GetOriginalAmountOk() (*float32, bool)`

GetOriginalAmountOk returns a tuple with the OriginalAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginalAmount

`func (o *PaymentInstallment) SetOriginalAmount(v float32)`

SetOriginalAmount sets OriginalAmount field to given value.

### HasOriginalAmount

`func (o *PaymentInstallment) HasOriginalAmount() bool`

HasOriginalAmount returns a boolean if a field has been set.

### GetPreviousCreditBalancePolicy

`func (o *PaymentInstallment) GetPreviousCreditBalancePolicy() GcpPreviousCreditBalancePolicy`

GetPreviousCreditBalancePolicy returns the PreviousCreditBalancePolicy field if non-nil, zero value otherwise.

### GetPreviousCreditBalancePolicyOk

`func (o *PaymentInstallment) GetPreviousCreditBalancePolicyOk() (*GcpPreviousCreditBalancePolicy, bool)`

GetPreviousCreditBalancePolicyOk returns a tuple with the PreviousCreditBalancePolicy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreviousCreditBalancePolicy

`func (o *PaymentInstallment) SetPreviousCreditBalancePolicy(v GcpPreviousCreditBalancePolicy)`

SetPreviousCreditBalancePolicy sets PreviousCreditBalancePolicy field to given value.

### HasPreviousCreditBalancePolicy

`func (o *PaymentInstallment) HasPreviousCreditBalancePolicy() bool`

HasPreviousCreditBalancePolicy returns a boolean if a field has been set.

### GetSkuDiscounts

`func (o *PaymentInstallment) GetSkuDiscounts() []GcpOfferSkuDiscount`

GetSkuDiscounts returns the SkuDiscounts field if non-nil, zero value otherwise.

### GetSkuDiscountsOk

`func (o *PaymentInstallment) GetSkuDiscountsOk() (*[]GcpOfferSkuDiscount, bool)`

GetSkuDiscountsOk returns a tuple with the SkuDiscounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkuDiscounts

`func (o *PaymentInstallment) SetSkuDiscounts(v []GcpOfferSkuDiscount)`

SetSkuDiscounts sets SkuDiscounts field to given value.

### HasSkuDiscounts

`func (o *PaymentInstallment) HasSkuDiscounts() bool`

HasSkuDiscounts returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


