# SnowflakeInvoiceDetail

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BuyerID** | Pointer to **string** |  | [optional] 
**ConsumerAccountLocator** | Pointer to **string** |  | [optional] 
**ConsumerAccountName** | Pointer to **string** |  | [optional] 
**ConsumerBillingEmailAddress** | Pointer to **string** |  | [optional] 
**ConsumerCompanyName** | Pointer to **string** |  | [optional] 
**ConsumerOrganizationName** | Pointer to **string** |  | [optional] 
**Currency** | Pointer to **string** |  | [optional] 
**Disbursements** | Pointer to [**[]SnowflakeDisbursementDetail**](SnowflakeDisbursementDetail.md) |  | [optional] 
**EntitlementID** | Pointer to **string** |  | [optional] 
**ExpectedPayoutAmount** | Pointer to **float32** |  | [optional] 
**Fees** | Pointer to **float32** |  | [optional] 
**InvoiceDate** | Pointer to **string** |  | [optional] 
**InvoiceStatus** | Pointer to **string** |  | [optional] 
**ListingDisplayName** | Pointer to **string** |  | [optional] 
**ListingGlobalName** | Pointer to **string** |  | [optional] 
**OrganizationID** | Pointer to **string** |  | [optional] 
**PoNumber** | Pointer to **string** |  | [optional] 
**ProductID** | Pointer to **string** |  | [optional] 
**SalesTaxAmount** | Pointer to **float32** |  | [optional] 
**StripeDisplayNumber** | Pointer to **string** |  | [optional] 
**TotalBilledAmount** | Pointer to **float32** |  | [optional] 
**UsageMonth** | Pointer to **string** |  | [optional] 

## Methods

### NewSnowflakeInvoiceDetail

`func NewSnowflakeInvoiceDetail() *SnowflakeInvoiceDetail`

NewSnowflakeInvoiceDetail instantiates a new SnowflakeInvoiceDetail object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSnowflakeInvoiceDetailWithDefaults

`func NewSnowflakeInvoiceDetailWithDefaults() *SnowflakeInvoiceDetail`

NewSnowflakeInvoiceDetailWithDefaults instantiates a new SnowflakeInvoiceDetail object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBuyerID

`func (o *SnowflakeInvoiceDetail) GetBuyerID() string`

GetBuyerID returns the BuyerID field if non-nil, zero value otherwise.

### GetBuyerIDOk

`func (o *SnowflakeInvoiceDetail) GetBuyerIDOk() (*string, bool)`

GetBuyerIDOk returns a tuple with the BuyerID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuyerID

`func (o *SnowflakeInvoiceDetail) SetBuyerID(v string)`

SetBuyerID sets BuyerID field to given value.

### HasBuyerID

`func (o *SnowflakeInvoiceDetail) HasBuyerID() bool`

HasBuyerID returns a boolean if a field has been set.

### GetConsumerAccountLocator

`func (o *SnowflakeInvoiceDetail) GetConsumerAccountLocator() string`

GetConsumerAccountLocator returns the ConsumerAccountLocator field if non-nil, zero value otherwise.

### GetConsumerAccountLocatorOk

`func (o *SnowflakeInvoiceDetail) GetConsumerAccountLocatorOk() (*string, bool)`

GetConsumerAccountLocatorOk returns a tuple with the ConsumerAccountLocator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsumerAccountLocator

`func (o *SnowflakeInvoiceDetail) SetConsumerAccountLocator(v string)`

SetConsumerAccountLocator sets ConsumerAccountLocator field to given value.

### HasConsumerAccountLocator

`func (o *SnowflakeInvoiceDetail) HasConsumerAccountLocator() bool`

HasConsumerAccountLocator returns a boolean if a field has been set.

### GetConsumerAccountName

`func (o *SnowflakeInvoiceDetail) GetConsumerAccountName() string`

GetConsumerAccountName returns the ConsumerAccountName field if non-nil, zero value otherwise.

### GetConsumerAccountNameOk

`func (o *SnowflakeInvoiceDetail) GetConsumerAccountNameOk() (*string, bool)`

GetConsumerAccountNameOk returns a tuple with the ConsumerAccountName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsumerAccountName

`func (o *SnowflakeInvoiceDetail) SetConsumerAccountName(v string)`

SetConsumerAccountName sets ConsumerAccountName field to given value.

### HasConsumerAccountName

`func (o *SnowflakeInvoiceDetail) HasConsumerAccountName() bool`

HasConsumerAccountName returns a boolean if a field has been set.

### GetConsumerBillingEmailAddress

`func (o *SnowflakeInvoiceDetail) GetConsumerBillingEmailAddress() string`

GetConsumerBillingEmailAddress returns the ConsumerBillingEmailAddress field if non-nil, zero value otherwise.

### GetConsumerBillingEmailAddressOk

`func (o *SnowflakeInvoiceDetail) GetConsumerBillingEmailAddressOk() (*string, bool)`

GetConsumerBillingEmailAddressOk returns a tuple with the ConsumerBillingEmailAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsumerBillingEmailAddress

`func (o *SnowflakeInvoiceDetail) SetConsumerBillingEmailAddress(v string)`

SetConsumerBillingEmailAddress sets ConsumerBillingEmailAddress field to given value.

### HasConsumerBillingEmailAddress

`func (o *SnowflakeInvoiceDetail) HasConsumerBillingEmailAddress() bool`

HasConsumerBillingEmailAddress returns a boolean if a field has been set.

### GetConsumerCompanyName

`func (o *SnowflakeInvoiceDetail) GetConsumerCompanyName() string`

GetConsumerCompanyName returns the ConsumerCompanyName field if non-nil, zero value otherwise.

### GetConsumerCompanyNameOk

`func (o *SnowflakeInvoiceDetail) GetConsumerCompanyNameOk() (*string, bool)`

GetConsumerCompanyNameOk returns a tuple with the ConsumerCompanyName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsumerCompanyName

`func (o *SnowflakeInvoiceDetail) SetConsumerCompanyName(v string)`

SetConsumerCompanyName sets ConsumerCompanyName field to given value.

### HasConsumerCompanyName

`func (o *SnowflakeInvoiceDetail) HasConsumerCompanyName() bool`

HasConsumerCompanyName returns a boolean if a field has been set.

### GetConsumerOrganizationName

`func (o *SnowflakeInvoiceDetail) GetConsumerOrganizationName() string`

GetConsumerOrganizationName returns the ConsumerOrganizationName field if non-nil, zero value otherwise.

### GetConsumerOrganizationNameOk

`func (o *SnowflakeInvoiceDetail) GetConsumerOrganizationNameOk() (*string, bool)`

GetConsumerOrganizationNameOk returns a tuple with the ConsumerOrganizationName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsumerOrganizationName

`func (o *SnowflakeInvoiceDetail) SetConsumerOrganizationName(v string)`

SetConsumerOrganizationName sets ConsumerOrganizationName field to given value.

### HasConsumerOrganizationName

`func (o *SnowflakeInvoiceDetail) HasConsumerOrganizationName() bool`

HasConsumerOrganizationName returns a boolean if a field has been set.

### GetCurrency

`func (o *SnowflakeInvoiceDetail) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *SnowflakeInvoiceDetail) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *SnowflakeInvoiceDetail) SetCurrency(v string)`

SetCurrency sets Currency field to given value.

### HasCurrency

`func (o *SnowflakeInvoiceDetail) HasCurrency() bool`

HasCurrency returns a boolean if a field has been set.

### GetDisbursements

`func (o *SnowflakeInvoiceDetail) GetDisbursements() []SnowflakeDisbursementDetail`

GetDisbursements returns the Disbursements field if non-nil, zero value otherwise.

### GetDisbursementsOk

`func (o *SnowflakeInvoiceDetail) GetDisbursementsOk() (*[]SnowflakeDisbursementDetail, bool)`

GetDisbursementsOk returns a tuple with the Disbursements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisbursements

`func (o *SnowflakeInvoiceDetail) SetDisbursements(v []SnowflakeDisbursementDetail)`

SetDisbursements sets Disbursements field to given value.

### HasDisbursements

`func (o *SnowflakeInvoiceDetail) HasDisbursements() bool`

HasDisbursements returns a boolean if a field has been set.

### GetEntitlementID

`func (o *SnowflakeInvoiceDetail) GetEntitlementID() string`

GetEntitlementID returns the EntitlementID field if non-nil, zero value otherwise.

### GetEntitlementIDOk

`func (o *SnowflakeInvoiceDetail) GetEntitlementIDOk() (*string, bool)`

GetEntitlementIDOk returns a tuple with the EntitlementID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntitlementID

`func (o *SnowflakeInvoiceDetail) SetEntitlementID(v string)`

SetEntitlementID sets EntitlementID field to given value.

### HasEntitlementID

`func (o *SnowflakeInvoiceDetail) HasEntitlementID() bool`

HasEntitlementID returns a boolean if a field has been set.

### GetExpectedPayoutAmount

`func (o *SnowflakeInvoiceDetail) GetExpectedPayoutAmount() float32`

GetExpectedPayoutAmount returns the ExpectedPayoutAmount field if non-nil, zero value otherwise.

### GetExpectedPayoutAmountOk

`func (o *SnowflakeInvoiceDetail) GetExpectedPayoutAmountOk() (*float32, bool)`

GetExpectedPayoutAmountOk returns a tuple with the ExpectedPayoutAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpectedPayoutAmount

`func (o *SnowflakeInvoiceDetail) SetExpectedPayoutAmount(v float32)`

SetExpectedPayoutAmount sets ExpectedPayoutAmount field to given value.

### HasExpectedPayoutAmount

`func (o *SnowflakeInvoiceDetail) HasExpectedPayoutAmount() bool`

HasExpectedPayoutAmount returns a boolean if a field has been set.

### GetFees

`func (o *SnowflakeInvoiceDetail) GetFees() float32`

GetFees returns the Fees field if non-nil, zero value otherwise.

### GetFeesOk

`func (o *SnowflakeInvoiceDetail) GetFeesOk() (*float32, bool)`

GetFeesOk returns a tuple with the Fees field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFees

`func (o *SnowflakeInvoiceDetail) SetFees(v float32)`

SetFees sets Fees field to given value.

### HasFees

`func (o *SnowflakeInvoiceDetail) HasFees() bool`

HasFees returns a boolean if a field has been set.

### GetInvoiceDate

`func (o *SnowflakeInvoiceDetail) GetInvoiceDate() string`

GetInvoiceDate returns the InvoiceDate field if non-nil, zero value otherwise.

### GetInvoiceDateOk

`func (o *SnowflakeInvoiceDetail) GetInvoiceDateOk() (*string, bool)`

GetInvoiceDateOk returns a tuple with the InvoiceDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvoiceDate

`func (o *SnowflakeInvoiceDetail) SetInvoiceDate(v string)`

SetInvoiceDate sets InvoiceDate field to given value.

### HasInvoiceDate

`func (o *SnowflakeInvoiceDetail) HasInvoiceDate() bool`

HasInvoiceDate returns a boolean if a field has been set.

### GetInvoiceStatus

`func (o *SnowflakeInvoiceDetail) GetInvoiceStatus() string`

GetInvoiceStatus returns the InvoiceStatus field if non-nil, zero value otherwise.

### GetInvoiceStatusOk

`func (o *SnowflakeInvoiceDetail) GetInvoiceStatusOk() (*string, bool)`

GetInvoiceStatusOk returns a tuple with the InvoiceStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvoiceStatus

`func (o *SnowflakeInvoiceDetail) SetInvoiceStatus(v string)`

SetInvoiceStatus sets InvoiceStatus field to given value.

### HasInvoiceStatus

`func (o *SnowflakeInvoiceDetail) HasInvoiceStatus() bool`

HasInvoiceStatus returns a boolean if a field has been set.

### GetListingDisplayName

`func (o *SnowflakeInvoiceDetail) GetListingDisplayName() string`

GetListingDisplayName returns the ListingDisplayName field if non-nil, zero value otherwise.

### GetListingDisplayNameOk

`func (o *SnowflakeInvoiceDetail) GetListingDisplayNameOk() (*string, bool)`

GetListingDisplayNameOk returns a tuple with the ListingDisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetListingDisplayName

`func (o *SnowflakeInvoiceDetail) SetListingDisplayName(v string)`

SetListingDisplayName sets ListingDisplayName field to given value.

### HasListingDisplayName

`func (o *SnowflakeInvoiceDetail) HasListingDisplayName() bool`

HasListingDisplayName returns a boolean if a field has been set.

### GetListingGlobalName

`func (o *SnowflakeInvoiceDetail) GetListingGlobalName() string`

GetListingGlobalName returns the ListingGlobalName field if non-nil, zero value otherwise.

### GetListingGlobalNameOk

`func (o *SnowflakeInvoiceDetail) GetListingGlobalNameOk() (*string, bool)`

GetListingGlobalNameOk returns a tuple with the ListingGlobalName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetListingGlobalName

`func (o *SnowflakeInvoiceDetail) SetListingGlobalName(v string)`

SetListingGlobalName sets ListingGlobalName field to given value.

### HasListingGlobalName

`func (o *SnowflakeInvoiceDetail) HasListingGlobalName() bool`

HasListingGlobalName returns a boolean if a field has been set.

### GetOrganizationID

`func (o *SnowflakeInvoiceDetail) GetOrganizationID() string`

GetOrganizationID returns the OrganizationID field if non-nil, zero value otherwise.

### GetOrganizationIDOk

`func (o *SnowflakeInvoiceDetail) GetOrganizationIDOk() (*string, bool)`

GetOrganizationIDOk returns a tuple with the OrganizationID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationID

`func (o *SnowflakeInvoiceDetail) SetOrganizationID(v string)`

SetOrganizationID sets OrganizationID field to given value.

### HasOrganizationID

`func (o *SnowflakeInvoiceDetail) HasOrganizationID() bool`

HasOrganizationID returns a boolean if a field has been set.

### GetPoNumber

`func (o *SnowflakeInvoiceDetail) GetPoNumber() string`

GetPoNumber returns the PoNumber field if non-nil, zero value otherwise.

### GetPoNumberOk

`func (o *SnowflakeInvoiceDetail) GetPoNumberOk() (*string, bool)`

GetPoNumberOk returns a tuple with the PoNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoNumber

`func (o *SnowflakeInvoiceDetail) SetPoNumber(v string)`

SetPoNumber sets PoNumber field to given value.

### HasPoNumber

`func (o *SnowflakeInvoiceDetail) HasPoNumber() bool`

HasPoNumber returns a boolean if a field has been set.

### GetProductID

`func (o *SnowflakeInvoiceDetail) GetProductID() string`

GetProductID returns the ProductID field if non-nil, zero value otherwise.

### GetProductIDOk

`func (o *SnowflakeInvoiceDetail) GetProductIDOk() (*string, bool)`

GetProductIDOk returns a tuple with the ProductID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductID

`func (o *SnowflakeInvoiceDetail) SetProductID(v string)`

SetProductID sets ProductID field to given value.

### HasProductID

`func (o *SnowflakeInvoiceDetail) HasProductID() bool`

HasProductID returns a boolean if a field has been set.

### GetSalesTaxAmount

`func (o *SnowflakeInvoiceDetail) GetSalesTaxAmount() float32`

GetSalesTaxAmount returns the SalesTaxAmount field if non-nil, zero value otherwise.

### GetSalesTaxAmountOk

`func (o *SnowflakeInvoiceDetail) GetSalesTaxAmountOk() (*float32, bool)`

GetSalesTaxAmountOk returns a tuple with the SalesTaxAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesTaxAmount

`func (o *SnowflakeInvoiceDetail) SetSalesTaxAmount(v float32)`

SetSalesTaxAmount sets SalesTaxAmount field to given value.

### HasSalesTaxAmount

`func (o *SnowflakeInvoiceDetail) HasSalesTaxAmount() bool`

HasSalesTaxAmount returns a boolean if a field has been set.

### GetStripeDisplayNumber

`func (o *SnowflakeInvoiceDetail) GetStripeDisplayNumber() string`

GetStripeDisplayNumber returns the StripeDisplayNumber field if non-nil, zero value otherwise.

### GetStripeDisplayNumberOk

`func (o *SnowflakeInvoiceDetail) GetStripeDisplayNumberOk() (*string, bool)`

GetStripeDisplayNumberOk returns a tuple with the StripeDisplayNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStripeDisplayNumber

`func (o *SnowflakeInvoiceDetail) SetStripeDisplayNumber(v string)`

SetStripeDisplayNumber sets StripeDisplayNumber field to given value.

### HasStripeDisplayNumber

`func (o *SnowflakeInvoiceDetail) HasStripeDisplayNumber() bool`

HasStripeDisplayNumber returns a boolean if a field has been set.

### GetTotalBilledAmount

`func (o *SnowflakeInvoiceDetail) GetTotalBilledAmount() float32`

GetTotalBilledAmount returns the TotalBilledAmount field if non-nil, zero value otherwise.

### GetTotalBilledAmountOk

`func (o *SnowflakeInvoiceDetail) GetTotalBilledAmountOk() (*float32, bool)`

GetTotalBilledAmountOk returns a tuple with the TotalBilledAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalBilledAmount

`func (o *SnowflakeInvoiceDetail) SetTotalBilledAmount(v float32)`

SetTotalBilledAmount sets TotalBilledAmount field to given value.

### HasTotalBilledAmount

`func (o *SnowflakeInvoiceDetail) HasTotalBilledAmount() bool`

HasTotalBilledAmount returns a boolean if a field has been set.

### GetUsageMonth

`func (o *SnowflakeInvoiceDetail) GetUsageMonth() string`

GetUsageMonth returns the UsageMonth field if non-nil, zero value otherwise.

### GetUsageMonthOk

`func (o *SnowflakeInvoiceDetail) GetUsageMonthOk() (*string, bool)`

GetUsageMonthOk returns a tuple with the UsageMonth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageMonth

`func (o *SnowflakeInvoiceDetail) SetUsageMonth(v string)`

SetUsageMonth sets UsageMonth field to given value.

### HasUsageMonth

`func (o *SnowflakeInvoiceDetail) HasUsageMonth() bool`

HasUsageMonth returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


