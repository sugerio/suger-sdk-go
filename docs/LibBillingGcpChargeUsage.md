# LibBillingGcpChargeUsage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Abandoned** | Pointer to **float32** |  | [optional] 
**AccountID** | Pointer to **string** |  | [optional] 
**BuyerID** | Pointer to **string** |  | [optional] 
**Charges** | Pointer to **float32** |  | [optional] 
**Currency** | Pointer to **string** |  | [optional] 
**DueVendor** | Pointer to **float32** |  | [optional] 
**EntitlementID** | Pointer to **string** |  | [optional] 
**FeeEvidenceComplete** | Pointer to **bool** |  | [optional] 
**GoogleEntity** | Pointer to **string** |  | [optional] 
**InsightAccountID** | Pointer to **string** |  | [optional] 
**OfferID** | Pointer to **string** |  | [optional] 
**Ordinal** | Pointer to **int32** |  | [optional] 
**OrganizationID** | Pointer to **string** |  | [optional] 
**PaymentSchedule** | Pointer to **string** |  | [optional] 
**PaymentType** | Pointer to **string** |  | [optional] 
**PostpayCredits** | Pointer to **NullableFloat32** |  | [optional] 
**PrepayCredits** | Pointer to **float32** |  | [optional] 
**ProbationEnd** | Pointer to **string** |  | [optional] 
**ProbationStart** | Pointer to **string** |  | [optional] 
**ProductID** | Pointer to **string** |  | [optional] 
**RefundBalanceDeductedThisMonth** | Pointer to **float32** |  | [optional] 
**RefundBalanceOutstanding** | Pointer to **float32** |  | [optional] 
**RefundEnd** | Pointer to **string** |  | [optional] 
**RefundReason** | Pointer to **string** |  | [optional] 
**RefundStart** | Pointer to **string** |  | [optional] 
**Released** | Pointer to **float32** |  | [optional] 
**ReportDate** | Pointer to **string** |  | [optional] 
**ResellerDiscount** | Pointer to **NullableFloat32** |  | [optional] 
**Resource** | Pointer to **string** |  | [optional] 
**Sku** | Pointer to **string** |  | [optional] 
**TrialUse** | Pointer to **float32** |  | [optional] 
**Unit** | Pointer to **string** |  | [optional] 
**Usage** | Pointer to **float32** |  | [optional] 
**UsedBy** | Pointer to **string** |  | [optional] 
**Withheld** | Pointer to **float32** |  | [optional] 

## Methods

### NewLibBillingGcpChargeUsage

`func NewLibBillingGcpChargeUsage() *LibBillingGcpChargeUsage`

NewLibBillingGcpChargeUsage instantiates a new LibBillingGcpChargeUsage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLibBillingGcpChargeUsageWithDefaults

`func NewLibBillingGcpChargeUsageWithDefaults() *LibBillingGcpChargeUsage`

NewLibBillingGcpChargeUsageWithDefaults instantiates a new LibBillingGcpChargeUsage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAbandoned

`func (o *LibBillingGcpChargeUsage) GetAbandoned() float32`

GetAbandoned returns the Abandoned field if non-nil, zero value otherwise.

### GetAbandonedOk

`func (o *LibBillingGcpChargeUsage) GetAbandonedOk() (*float32, bool)`

GetAbandonedOk returns a tuple with the Abandoned field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAbandoned

`func (o *LibBillingGcpChargeUsage) SetAbandoned(v float32)`

SetAbandoned sets Abandoned field to given value.

### HasAbandoned

`func (o *LibBillingGcpChargeUsage) HasAbandoned() bool`

HasAbandoned returns a boolean if a field has been set.

### GetAccountID

`func (o *LibBillingGcpChargeUsage) GetAccountID() string`

GetAccountID returns the AccountID field if non-nil, zero value otherwise.

### GetAccountIDOk

`func (o *LibBillingGcpChargeUsage) GetAccountIDOk() (*string, bool)`

GetAccountIDOk returns a tuple with the AccountID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountID

`func (o *LibBillingGcpChargeUsage) SetAccountID(v string)`

SetAccountID sets AccountID field to given value.

### HasAccountID

`func (o *LibBillingGcpChargeUsage) HasAccountID() bool`

HasAccountID returns a boolean if a field has been set.

### GetBuyerID

`func (o *LibBillingGcpChargeUsage) GetBuyerID() string`

GetBuyerID returns the BuyerID field if non-nil, zero value otherwise.

### GetBuyerIDOk

`func (o *LibBillingGcpChargeUsage) GetBuyerIDOk() (*string, bool)`

GetBuyerIDOk returns a tuple with the BuyerID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuyerID

`func (o *LibBillingGcpChargeUsage) SetBuyerID(v string)`

SetBuyerID sets BuyerID field to given value.

### HasBuyerID

`func (o *LibBillingGcpChargeUsage) HasBuyerID() bool`

HasBuyerID returns a boolean if a field has been set.

### GetCharges

`func (o *LibBillingGcpChargeUsage) GetCharges() float32`

GetCharges returns the Charges field if non-nil, zero value otherwise.

### GetChargesOk

`func (o *LibBillingGcpChargeUsage) GetChargesOk() (*float32, bool)`

GetChargesOk returns a tuple with the Charges field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCharges

`func (o *LibBillingGcpChargeUsage) SetCharges(v float32)`

SetCharges sets Charges field to given value.

### HasCharges

`func (o *LibBillingGcpChargeUsage) HasCharges() bool`

HasCharges returns a boolean if a field has been set.

### GetCurrency

`func (o *LibBillingGcpChargeUsage) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *LibBillingGcpChargeUsage) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *LibBillingGcpChargeUsage) SetCurrency(v string)`

SetCurrency sets Currency field to given value.

### HasCurrency

`func (o *LibBillingGcpChargeUsage) HasCurrency() bool`

HasCurrency returns a boolean if a field has been set.

### GetDueVendor

`func (o *LibBillingGcpChargeUsage) GetDueVendor() float32`

GetDueVendor returns the DueVendor field if non-nil, zero value otherwise.

### GetDueVendorOk

`func (o *LibBillingGcpChargeUsage) GetDueVendorOk() (*float32, bool)`

GetDueVendorOk returns a tuple with the DueVendor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDueVendor

`func (o *LibBillingGcpChargeUsage) SetDueVendor(v float32)`

SetDueVendor sets DueVendor field to given value.

### HasDueVendor

`func (o *LibBillingGcpChargeUsage) HasDueVendor() bool`

HasDueVendor returns a boolean if a field has been set.

### GetEntitlementID

`func (o *LibBillingGcpChargeUsage) GetEntitlementID() string`

GetEntitlementID returns the EntitlementID field if non-nil, zero value otherwise.

### GetEntitlementIDOk

`func (o *LibBillingGcpChargeUsage) GetEntitlementIDOk() (*string, bool)`

GetEntitlementIDOk returns a tuple with the EntitlementID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntitlementID

`func (o *LibBillingGcpChargeUsage) SetEntitlementID(v string)`

SetEntitlementID sets EntitlementID field to given value.

### HasEntitlementID

`func (o *LibBillingGcpChargeUsage) HasEntitlementID() bool`

HasEntitlementID returns a boolean if a field has been set.

### GetFeeEvidenceComplete

`func (o *LibBillingGcpChargeUsage) GetFeeEvidenceComplete() bool`

GetFeeEvidenceComplete returns the FeeEvidenceComplete field if non-nil, zero value otherwise.

### GetFeeEvidenceCompleteOk

`func (o *LibBillingGcpChargeUsage) GetFeeEvidenceCompleteOk() (*bool, bool)`

GetFeeEvidenceCompleteOk returns a tuple with the FeeEvidenceComplete field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFeeEvidenceComplete

`func (o *LibBillingGcpChargeUsage) SetFeeEvidenceComplete(v bool)`

SetFeeEvidenceComplete sets FeeEvidenceComplete field to given value.

### HasFeeEvidenceComplete

`func (o *LibBillingGcpChargeUsage) HasFeeEvidenceComplete() bool`

HasFeeEvidenceComplete returns a boolean if a field has been set.

### GetGoogleEntity

`func (o *LibBillingGcpChargeUsage) GetGoogleEntity() string`

GetGoogleEntity returns the GoogleEntity field if non-nil, zero value otherwise.

### GetGoogleEntityOk

`func (o *LibBillingGcpChargeUsage) GetGoogleEntityOk() (*string, bool)`

GetGoogleEntityOk returns a tuple with the GoogleEntity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGoogleEntity

`func (o *LibBillingGcpChargeUsage) SetGoogleEntity(v string)`

SetGoogleEntity sets GoogleEntity field to given value.

### HasGoogleEntity

`func (o *LibBillingGcpChargeUsage) HasGoogleEntity() bool`

HasGoogleEntity returns a boolean if a field has been set.

### GetInsightAccountID

`func (o *LibBillingGcpChargeUsage) GetInsightAccountID() string`

GetInsightAccountID returns the InsightAccountID field if non-nil, zero value otherwise.

### GetInsightAccountIDOk

`func (o *LibBillingGcpChargeUsage) GetInsightAccountIDOk() (*string, bool)`

GetInsightAccountIDOk returns a tuple with the InsightAccountID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInsightAccountID

`func (o *LibBillingGcpChargeUsage) SetInsightAccountID(v string)`

SetInsightAccountID sets InsightAccountID field to given value.

### HasInsightAccountID

`func (o *LibBillingGcpChargeUsage) HasInsightAccountID() bool`

HasInsightAccountID returns a boolean if a field has been set.

### GetOfferID

`func (o *LibBillingGcpChargeUsage) GetOfferID() string`

GetOfferID returns the OfferID field if non-nil, zero value otherwise.

### GetOfferIDOk

`func (o *LibBillingGcpChargeUsage) GetOfferIDOk() (*string, bool)`

GetOfferIDOk returns a tuple with the OfferID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOfferID

`func (o *LibBillingGcpChargeUsage) SetOfferID(v string)`

SetOfferID sets OfferID field to given value.

### HasOfferID

`func (o *LibBillingGcpChargeUsage) HasOfferID() bool`

HasOfferID returns a boolean if a field has been set.

### GetOrdinal

`func (o *LibBillingGcpChargeUsage) GetOrdinal() int32`

GetOrdinal returns the Ordinal field if non-nil, zero value otherwise.

### GetOrdinalOk

`func (o *LibBillingGcpChargeUsage) GetOrdinalOk() (*int32, bool)`

GetOrdinalOk returns a tuple with the Ordinal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrdinal

`func (o *LibBillingGcpChargeUsage) SetOrdinal(v int32)`

SetOrdinal sets Ordinal field to given value.

### HasOrdinal

`func (o *LibBillingGcpChargeUsage) HasOrdinal() bool`

HasOrdinal returns a boolean if a field has been set.

### GetOrganizationID

`func (o *LibBillingGcpChargeUsage) GetOrganizationID() string`

GetOrganizationID returns the OrganizationID field if non-nil, zero value otherwise.

### GetOrganizationIDOk

`func (o *LibBillingGcpChargeUsage) GetOrganizationIDOk() (*string, bool)`

GetOrganizationIDOk returns a tuple with the OrganizationID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationID

`func (o *LibBillingGcpChargeUsage) SetOrganizationID(v string)`

SetOrganizationID sets OrganizationID field to given value.

### HasOrganizationID

`func (o *LibBillingGcpChargeUsage) HasOrganizationID() bool`

HasOrganizationID returns a boolean if a field has been set.

### GetPaymentSchedule

`func (o *LibBillingGcpChargeUsage) GetPaymentSchedule() string`

GetPaymentSchedule returns the PaymentSchedule field if non-nil, zero value otherwise.

### GetPaymentScheduleOk

`func (o *LibBillingGcpChargeUsage) GetPaymentScheduleOk() (*string, bool)`

GetPaymentScheduleOk returns a tuple with the PaymentSchedule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentSchedule

`func (o *LibBillingGcpChargeUsage) SetPaymentSchedule(v string)`

SetPaymentSchedule sets PaymentSchedule field to given value.

### HasPaymentSchedule

`func (o *LibBillingGcpChargeUsage) HasPaymentSchedule() bool`

HasPaymentSchedule returns a boolean if a field has been set.

### GetPaymentType

`func (o *LibBillingGcpChargeUsage) GetPaymentType() string`

GetPaymentType returns the PaymentType field if non-nil, zero value otherwise.

### GetPaymentTypeOk

`func (o *LibBillingGcpChargeUsage) GetPaymentTypeOk() (*string, bool)`

GetPaymentTypeOk returns a tuple with the PaymentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentType

`func (o *LibBillingGcpChargeUsage) SetPaymentType(v string)`

SetPaymentType sets PaymentType field to given value.

### HasPaymentType

`func (o *LibBillingGcpChargeUsage) HasPaymentType() bool`

HasPaymentType returns a boolean if a field has been set.

### GetPostpayCredits

`func (o *LibBillingGcpChargeUsage) GetPostpayCredits() float32`

GetPostpayCredits returns the PostpayCredits field if non-nil, zero value otherwise.

### GetPostpayCreditsOk

`func (o *LibBillingGcpChargeUsage) GetPostpayCreditsOk() (*float32, bool)`

GetPostpayCreditsOk returns a tuple with the PostpayCredits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPostpayCredits

`func (o *LibBillingGcpChargeUsage) SetPostpayCredits(v float32)`

SetPostpayCredits sets PostpayCredits field to given value.

### HasPostpayCredits

`func (o *LibBillingGcpChargeUsage) HasPostpayCredits() bool`

HasPostpayCredits returns a boolean if a field has been set.

### SetPostpayCreditsNil

`func (o *LibBillingGcpChargeUsage) SetPostpayCreditsNil(b bool)`

 SetPostpayCreditsNil sets the value for PostpayCredits to be an explicit nil

### UnsetPostpayCredits
`func (o *LibBillingGcpChargeUsage) UnsetPostpayCredits()`

UnsetPostpayCredits ensures that no value is present for PostpayCredits, not even an explicit nil
### GetPrepayCredits

`func (o *LibBillingGcpChargeUsage) GetPrepayCredits() float32`

GetPrepayCredits returns the PrepayCredits field if non-nil, zero value otherwise.

### GetPrepayCreditsOk

`func (o *LibBillingGcpChargeUsage) GetPrepayCreditsOk() (*float32, bool)`

GetPrepayCreditsOk returns a tuple with the PrepayCredits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrepayCredits

`func (o *LibBillingGcpChargeUsage) SetPrepayCredits(v float32)`

SetPrepayCredits sets PrepayCredits field to given value.

### HasPrepayCredits

`func (o *LibBillingGcpChargeUsage) HasPrepayCredits() bool`

HasPrepayCredits returns a boolean if a field has been set.

### GetProbationEnd

`func (o *LibBillingGcpChargeUsage) GetProbationEnd() string`

GetProbationEnd returns the ProbationEnd field if non-nil, zero value otherwise.

### GetProbationEndOk

`func (o *LibBillingGcpChargeUsage) GetProbationEndOk() (*string, bool)`

GetProbationEndOk returns a tuple with the ProbationEnd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProbationEnd

`func (o *LibBillingGcpChargeUsage) SetProbationEnd(v string)`

SetProbationEnd sets ProbationEnd field to given value.

### HasProbationEnd

`func (o *LibBillingGcpChargeUsage) HasProbationEnd() bool`

HasProbationEnd returns a boolean if a field has been set.

### GetProbationStart

`func (o *LibBillingGcpChargeUsage) GetProbationStart() string`

GetProbationStart returns the ProbationStart field if non-nil, zero value otherwise.

### GetProbationStartOk

`func (o *LibBillingGcpChargeUsage) GetProbationStartOk() (*string, bool)`

GetProbationStartOk returns a tuple with the ProbationStart field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProbationStart

`func (o *LibBillingGcpChargeUsage) SetProbationStart(v string)`

SetProbationStart sets ProbationStart field to given value.

### HasProbationStart

`func (o *LibBillingGcpChargeUsage) HasProbationStart() bool`

HasProbationStart returns a boolean if a field has been set.

### GetProductID

`func (o *LibBillingGcpChargeUsage) GetProductID() string`

GetProductID returns the ProductID field if non-nil, zero value otherwise.

### GetProductIDOk

`func (o *LibBillingGcpChargeUsage) GetProductIDOk() (*string, bool)`

GetProductIDOk returns a tuple with the ProductID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductID

`func (o *LibBillingGcpChargeUsage) SetProductID(v string)`

SetProductID sets ProductID field to given value.

### HasProductID

`func (o *LibBillingGcpChargeUsage) HasProductID() bool`

HasProductID returns a boolean if a field has been set.

### GetRefundBalanceDeductedThisMonth

`func (o *LibBillingGcpChargeUsage) GetRefundBalanceDeductedThisMonth() float32`

GetRefundBalanceDeductedThisMonth returns the RefundBalanceDeductedThisMonth field if non-nil, zero value otherwise.

### GetRefundBalanceDeductedThisMonthOk

`func (o *LibBillingGcpChargeUsage) GetRefundBalanceDeductedThisMonthOk() (*float32, bool)`

GetRefundBalanceDeductedThisMonthOk returns a tuple with the RefundBalanceDeductedThisMonth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefundBalanceDeductedThisMonth

`func (o *LibBillingGcpChargeUsage) SetRefundBalanceDeductedThisMonth(v float32)`

SetRefundBalanceDeductedThisMonth sets RefundBalanceDeductedThisMonth field to given value.

### HasRefundBalanceDeductedThisMonth

`func (o *LibBillingGcpChargeUsage) HasRefundBalanceDeductedThisMonth() bool`

HasRefundBalanceDeductedThisMonth returns a boolean if a field has been set.

### GetRefundBalanceOutstanding

`func (o *LibBillingGcpChargeUsage) GetRefundBalanceOutstanding() float32`

GetRefundBalanceOutstanding returns the RefundBalanceOutstanding field if non-nil, zero value otherwise.

### GetRefundBalanceOutstandingOk

`func (o *LibBillingGcpChargeUsage) GetRefundBalanceOutstandingOk() (*float32, bool)`

GetRefundBalanceOutstandingOk returns a tuple with the RefundBalanceOutstanding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefundBalanceOutstanding

`func (o *LibBillingGcpChargeUsage) SetRefundBalanceOutstanding(v float32)`

SetRefundBalanceOutstanding sets RefundBalanceOutstanding field to given value.

### HasRefundBalanceOutstanding

`func (o *LibBillingGcpChargeUsage) HasRefundBalanceOutstanding() bool`

HasRefundBalanceOutstanding returns a boolean if a field has been set.

### GetRefundEnd

`func (o *LibBillingGcpChargeUsage) GetRefundEnd() string`

GetRefundEnd returns the RefundEnd field if non-nil, zero value otherwise.

### GetRefundEndOk

`func (o *LibBillingGcpChargeUsage) GetRefundEndOk() (*string, bool)`

GetRefundEndOk returns a tuple with the RefundEnd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefundEnd

`func (o *LibBillingGcpChargeUsage) SetRefundEnd(v string)`

SetRefundEnd sets RefundEnd field to given value.

### HasRefundEnd

`func (o *LibBillingGcpChargeUsage) HasRefundEnd() bool`

HasRefundEnd returns a boolean if a field has been set.

### GetRefundReason

`func (o *LibBillingGcpChargeUsage) GetRefundReason() string`

GetRefundReason returns the RefundReason field if non-nil, zero value otherwise.

### GetRefundReasonOk

`func (o *LibBillingGcpChargeUsage) GetRefundReasonOk() (*string, bool)`

GetRefundReasonOk returns a tuple with the RefundReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefundReason

`func (o *LibBillingGcpChargeUsage) SetRefundReason(v string)`

SetRefundReason sets RefundReason field to given value.

### HasRefundReason

`func (o *LibBillingGcpChargeUsage) HasRefundReason() bool`

HasRefundReason returns a boolean if a field has been set.

### GetRefundStart

`func (o *LibBillingGcpChargeUsage) GetRefundStart() string`

GetRefundStart returns the RefundStart field if non-nil, zero value otherwise.

### GetRefundStartOk

`func (o *LibBillingGcpChargeUsage) GetRefundStartOk() (*string, bool)`

GetRefundStartOk returns a tuple with the RefundStart field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefundStart

`func (o *LibBillingGcpChargeUsage) SetRefundStart(v string)`

SetRefundStart sets RefundStart field to given value.

### HasRefundStart

`func (o *LibBillingGcpChargeUsage) HasRefundStart() bool`

HasRefundStart returns a boolean if a field has been set.

### GetReleased

`func (o *LibBillingGcpChargeUsage) GetReleased() float32`

GetReleased returns the Released field if non-nil, zero value otherwise.

### GetReleasedOk

`func (o *LibBillingGcpChargeUsage) GetReleasedOk() (*float32, bool)`

GetReleasedOk returns a tuple with the Released field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReleased

`func (o *LibBillingGcpChargeUsage) SetReleased(v float32)`

SetReleased sets Released field to given value.

### HasReleased

`func (o *LibBillingGcpChargeUsage) HasReleased() bool`

HasReleased returns a boolean if a field has been set.

### GetReportDate

`func (o *LibBillingGcpChargeUsage) GetReportDate() string`

GetReportDate returns the ReportDate field if non-nil, zero value otherwise.

### GetReportDateOk

`func (o *LibBillingGcpChargeUsage) GetReportDateOk() (*string, bool)`

GetReportDateOk returns a tuple with the ReportDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReportDate

`func (o *LibBillingGcpChargeUsage) SetReportDate(v string)`

SetReportDate sets ReportDate field to given value.

### HasReportDate

`func (o *LibBillingGcpChargeUsage) HasReportDate() bool`

HasReportDate returns a boolean if a field has been set.

### GetResellerDiscount

`func (o *LibBillingGcpChargeUsage) GetResellerDiscount() float32`

GetResellerDiscount returns the ResellerDiscount field if non-nil, zero value otherwise.

### GetResellerDiscountOk

`func (o *LibBillingGcpChargeUsage) GetResellerDiscountOk() (*float32, bool)`

GetResellerDiscountOk returns a tuple with the ResellerDiscount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResellerDiscount

`func (o *LibBillingGcpChargeUsage) SetResellerDiscount(v float32)`

SetResellerDiscount sets ResellerDiscount field to given value.

### HasResellerDiscount

`func (o *LibBillingGcpChargeUsage) HasResellerDiscount() bool`

HasResellerDiscount returns a boolean if a field has been set.

### SetResellerDiscountNil

`func (o *LibBillingGcpChargeUsage) SetResellerDiscountNil(b bool)`

 SetResellerDiscountNil sets the value for ResellerDiscount to be an explicit nil

### UnsetResellerDiscount
`func (o *LibBillingGcpChargeUsage) UnsetResellerDiscount()`

UnsetResellerDiscount ensures that no value is present for ResellerDiscount, not even an explicit nil
### GetResource

`func (o *LibBillingGcpChargeUsage) GetResource() string`

GetResource returns the Resource field if non-nil, zero value otherwise.

### GetResourceOk

`func (o *LibBillingGcpChargeUsage) GetResourceOk() (*string, bool)`

GetResourceOk returns a tuple with the Resource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResource

`func (o *LibBillingGcpChargeUsage) SetResource(v string)`

SetResource sets Resource field to given value.

### HasResource

`func (o *LibBillingGcpChargeUsage) HasResource() bool`

HasResource returns a boolean if a field has been set.

### GetSku

`func (o *LibBillingGcpChargeUsage) GetSku() string`

GetSku returns the Sku field if non-nil, zero value otherwise.

### GetSkuOk

`func (o *LibBillingGcpChargeUsage) GetSkuOk() (*string, bool)`

GetSkuOk returns a tuple with the Sku field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSku

`func (o *LibBillingGcpChargeUsage) SetSku(v string)`

SetSku sets Sku field to given value.

### HasSku

`func (o *LibBillingGcpChargeUsage) HasSku() bool`

HasSku returns a boolean if a field has been set.

### GetTrialUse

`func (o *LibBillingGcpChargeUsage) GetTrialUse() float32`

GetTrialUse returns the TrialUse field if non-nil, zero value otherwise.

### GetTrialUseOk

`func (o *LibBillingGcpChargeUsage) GetTrialUseOk() (*float32, bool)`

GetTrialUseOk returns a tuple with the TrialUse field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrialUse

`func (o *LibBillingGcpChargeUsage) SetTrialUse(v float32)`

SetTrialUse sets TrialUse field to given value.

### HasTrialUse

`func (o *LibBillingGcpChargeUsage) HasTrialUse() bool`

HasTrialUse returns a boolean if a field has been set.

### GetUnit

`func (o *LibBillingGcpChargeUsage) GetUnit() string`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *LibBillingGcpChargeUsage) GetUnitOk() (*string, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *LibBillingGcpChargeUsage) SetUnit(v string)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *LibBillingGcpChargeUsage) HasUnit() bool`

HasUnit returns a boolean if a field has been set.

### GetUsage

`func (o *LibBillingGcpChargeUsage) GetUsage() float32`

GetUsage returns the Usage field if non-nil, zero value otherwise.

### GetUsageOk

`func (o *LibBillingGcpChargeUsage) GetUsageOk() (*float32, bool)`

GetUsageOk returns a tuple with the Usage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsage

`func (o *LibBillingGcpChargeUsage) SetUsage(v float32)`

SetUsage sets Usage field to given value.

### HasUsage

`func (o *LibBillingGcpChargeUsage) HasUsage() bool`

HasUsage returns a boolean if a field has been set.

### GetUsedBy

`func (o *LibBillingGcpChargeUsage) GetUsedBy() string`

GetUsedBy returns the UsedBy field if non-nil, zero value otherwise.

### GetUsedByOk

`func (o *LibBillingGcpChargeUsage) GetUsedByOk() (*string, bool)`

GetUsedByOk returns a tuple with the UsedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsedBy

`func (o *LibBillingGcpChargeUsage) SetUsedBy(v string)`

SetUsedBy sets UsedBy field to given value.

### HasUsedBy

`func (o *LibBillingGcpChargeUsage) HasUsedBy() bool`

HasUsedBy returns a boolean if a field has been set.

### GetWithheld

`func (o *LibBillingGcpChargeUsage) GetWithheld() float32`

GetWithheld returns the Withheld field if non-nil, zero value otherwise.

### GetWithheldOk

`func (o *LibBillingGcpChargeUsage) GetWithheldOk() (*float32, bool)`

GetWithheldOk returns a tuple with the Withheld field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWithheld

`func (o *LibBillingGcpChargeUsage) SetWithheld(v float32)`

SetWithheld sets Withheld field to given value.

### HasWithheld

`func (o *LibBillingGcpChargeUsage) HasWithheld() bool`

HasWithheld returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


