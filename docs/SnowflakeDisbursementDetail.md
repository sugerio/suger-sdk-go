# SnowflakeDisbursementDetail

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ChargeType** | Pointer to **string** |  | [optional] 
**ConsumerAccountLocator** | Pointer to **string** |  | [optional] 
**ConsumerAccountName** | Pointer to **string** |  | [optional] 
**ConsumerOrganizationName** | Pointer to **string** |  | [optional] 
**Currency** | Pointer to **string** |  | [optional] 
**EventDate** | Pointer to **time.Time** |  | [optional] 
**EventType** | Pointer to **string** |  | [optional] 
**Fees** | Pointer to **float32** |  | [optional] 
**Gross** | Pointer to **float32** |  | [optional] 
**InvoiceDate** | Pointer to **string** |  | [optional] 
**ListingDisplayName** | Pointer to **string** |  | [optional] 
**ListingGlobalName** | Pointer to **string** |  | [optional] 
**ListingName** | Pointer to **string** |  | [optional] 
**NetAmount** | Pointer to **float32** |  | [optional] 
**StripeDisplayNumber** | Pointer to **string** |  | [optional] 
**Taxes** | Pointer to **float32** |  | [optional] 

## Methods

### NewSnowflakeDisbursementDetail

`func NewSnowflakeDisbursementDetail() *SnowflakeDisbursementDetail`

NewSnowflakeDisbursementDetail instantiates a new SnowflakeDisbursementDetail object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSnowflakeDisbursementDetailWithDefaults

`func NewSnowflakeDisbursementDetailWithDefaults() *SnowflakeDisbursementDetail`

NewSnowflakeDisbursementDetailWithDefaults instantiates a new SnowflakeDisbursementDetail object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChargeType

`func (o *SnowflakeDisbursementDetail) GetChargeType() string`

GetChargeType returns the ChargeType field if non-nil, zero value otherwise.

### GetChargeTypeOk

`func (o *SnowflakeDisbursementDetail) GetChargeTypeOk() (*string, bool)`

GetChargeTypeOk returns a tuple with the ChargeType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargeType

`func (o *SnowflakeDisbursementDetail) SetChargeType(v string)`

SetChargeType sets ChargeType field to given value.

### HasChargeType

`func (o *SnowflakeDisbursementDetail) HasChargeType() bool`

HasChargeType returns a boolean if a field has been set.

### GetConsumerAccountLocator

`func (o *SnowflakeDisbursementDetail) GetConsumerAccountLocator() string`

GetConsumerAccountLocator returns the ConsumerAccountLocator field if non-nil, zero value otherwise.

### GetConsumerAccountLocatorOk

`func (o *SnowflakeDisbursementDetail) GetConsumerAccountLocatorOk() (*string, bool)`

GetConsumerAccountLocatorOk returns a tuple with the ConsumerAccountLocator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsumerAccountLocator

`func (o *SnowflakeDisbursementDetail) SetConsumerAccountLocator(v string)`

SetConsumerAccountLocator sets ConsumerAccountLocator field to given value.

### HasConsumerAccountLocator

`func (o *SnowflakeDisbursementDetail) HasConsumerAccountLocator() bool`

HasConsumerAccountLocator returns a boolean if a field has been set.

### GetConsumerAccountName

`func (o *SnowflakeDisbursementDetail) GetConsumerAccountName() string`

GetConsumerAccountName returns the ConsumerAccountName field if non-nil, zero value otherwise.

### GetConsumerAccountNameOk

`func (o *SnowflakeDisbursementDetail) GetConsumerAccountNameOk() (*string, bool)`

GetConsumerAccountNameOk returns a tuple with the ConsumerAccountName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsumerAccountName

`func (o *SnowflakeDisbursementDetail) SetConsumerAccountName(v string)`

SetConsumerAccountName sets ConsumerAccountName field to given value.

### HasConsumerAccountName

`func (o *SnowflakeDisbursementDetail) HasConsumerAccountName() bool`

HasConsumerAccountName returns a boolean if a field has been set.

### GetConsumerOrganizationName

`func (o *SnowflakeDisbursementDetail) GetConsumerOrganizationName() string`

GetConsumerOrganizationName returns the ConsumerOrganizationName field if non-nil, zero value otherwise.

### GetConsumerOrganizationNameOk

`func (o *SnowflakeDisbursementDetail) GetConsumerOrganizationNameOk() (*string, bool)`

GetConsumerOrganizationNameOk returns a tuple with the ConsumerOrganizationName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsumerOrganizationName

`func (o *SnowflakeDisbursementDetail) SetConsumerOrganizationName(v string)`

SetConsumerOrganizationName sets ConsumerOrganizationName field to given value.

### HasConsumerOrganizationName

`func (o *SnowflakeDisbursementDetail) HasConsumerOrganizationName() bool`

HasConsumerOrganizationName returns a boolean if a field has been set.

### GetCurrency

`func (o *SnowflakeDisbursementDetail) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *SnowflakeDisbursementDetail) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *SnowflakeDisbursementDetail) SetCurrency(v string)`

SetCurrency sets Currency field to given value.

### HasCurrency

`func (o *SnowflakeDisbursementDetail) HasCurrency() bool`

HasCurrency returns a boolean if a field has been set.

### GetEventDate

`func (o *SnowflakeDisbursementDetail) GetEventDate() time.Time`

GetEventDate returns the EventDate field if non-nil, zero value otherwise.

### GetEventDateOk

`func (o *SnowflakeDisbursementDetail) GetEventDateOk() (*time.Time, bool)`

GetEventDateOk returns a tuple with the EventDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventDate

`func (o *SnowflakeDisbursementDetail) SetEventDate(v time.Time)`

SetEventDate sets EventDate field to given value.

### HasEventDate

`func (o *SnowflakeDisbursementDetail) HasEventDate() bool`

HasEventDate returns a boolean if a field has been set.

### GetEventType

`func (o *SnowflakeDisbursementDetail) GetEventType() string`

GetEventType returns the EventType field if non-nil, zero value otherwise.

### GetEventTypeOk

`func (o *SnowflakeDisbursementDetail) GetEventTypeOk() (*string, bool)`

GetEventTypeOk returns a tuple with the EventType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventType

`func (o *SnowflakeDisbursementDetail) SetEventType(v string)`

SetEventType sets EventType field to given value.

### HasEventType

`func (o *SnowflakeDisbursementDetail) HasEventType() bool`

HasEventType returns a boolean if a field has been set.

### GetFees

`func (o *SnowflakeDisbursementDetail) GetFees() float32`

GetFees returns the Fees field if non-nil, zero value otherwise.

### GetFeesOk

`func (o *SnowflakeDisbursementDetail) GetFeesOk() (*float32, bool)`

GetFeesOk returns a tuple with the Fees field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFees

`func (o *SnowflakeDisbursementDetail) SetFees(v float32)`

SetFees sets Fees field to given value.

### HasFees

`func (o *SnowflakeDisbursementDetail) HasFees() bool`

HasFees returns a boolean if a field has been set.

### GetGross

`func (o *SnowflakeDisbursementDetail) GetGross() float32`

GetGross returns the Gross field if non-nil, zero value otherwise.

### GetGrossOk

`func (o *SnowflakeDisbursementDetail) GetGrossOk() (*float32, bool)`

GetGrossOk returns a tuple with the Gross field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGross

`func (o *SnowflakeDisbursementDetail) SetGross(v float32)`

SetGross sets Gross field to given value.

### HasGross

`func (o *SnowflakeDisbursementDetail) HasGross() bool`

HasGross returns a boolean if a field has been set.

### GetInvoiceDate

`func (o *SnowflakeDisbursementDetail) GetInvoiceDate() string`

GetInvoiceDate returns the InvoiceDate field if non-nil, zero value otherwise.

### GetInvoiceDateOk

`func (o *SnowflakeDisbursementDetail) GetInvoiceDateOk() (*string, bool)`

GetInvoiceDateOk returns a tuple with the InvoiceDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvoiceDate

`func (o *SnowflakeDisbursementDetail) SetInvoiceDate(v string)`

SetInvoiceDate sets InvoiceDate field to given value.

### HasInvoiceDate

`func (o *SnowflakeDisbursementDetail) HasInvoiceDate() bool`

HasInvoiceDate returns a boolean if a field has been set.

### GetListingDisplayName

`func (o *SnowflakeDisbursementDetail) GetListingDisplayName() string`

GetListingDisplayName returns the ListingDisplayName field if non-nil, zero value otherwise.

### GetListingDisplayNameOk

`func (o *SnowflakeDisbursementDetail) GetListingDisplayNameOk() (*string, bool)`

GetListingDisplayNameOk returns a tuple with the ListingDisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetListingDisplayName

`func (o *SnowflakeDisbursementDetail) SetListingDisplayName(v string)`

SetListingDisplayName sets ListingDisplayName field to given value.

### HasListingDisplayName

`func (o *SnowflakeDisbursementDetail) HasListingDisplayName() bool`

HasListingDisplayName returns a boolean if a field has been set.

### GetListingGlobalName

`func (o *SnowflakeDisbursementDetail) GetListingGlobalName() string`

GetListingGlobalName returns the ListingGlobalName field if non-nil, zero value otherwise.

### GetListingGlobalNameOk

`func (o *SnowflakeDisbursementDetail) GetListingGlobalNameOk() (*string, bool)`

GetListingGlobalNameOk returns a tuple with the ListingGlobalName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetListingGlobalName

`func (o *SnowflakeDisbursementDetail) SetListingGlobalName(v string)`

SetListingGlobalName sets ListingGlobalName field to given value.

### HasListingGlobalName

`func (o *SnowflakeDisbursementDetail) HasListingGlobalName() bool`

HasListingGlobalName returns a boolean if a field has been set.

### GetListingName

`func (o *SnowflakeDisbursementDetail) GetListingName() string`

GetListingName returns the ListingName field if non-nil, zero value otherwise.

### GetListingNameOk

`func (o *SnowflakeDisbursementDetail) GetListingNameOk() (*string, bool)`

GetListingNameOk returns a tuple with the ListingName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetListingName

`func (o *SnowflakeDisbursementDetail) SetListingName(v string)`

SetListingName sets ListingName field to given value.

### HasListingName

`func (o *SnowflakeDisbursementDetail) HasListingName() bool`

HasListingName returns a boolean if a field has been set.

### GetNetAmount

`func (o *SnowflakeDisbursementDetail) GetNetAmount() float32`

GetNetAmount returns the NetAmount field if non-nil, zero value otherwise.

### GetNetAmountOk

`func (o *SnowflakeDisbursementDetail) GetNetAmountOk() (*float32, bool)`

GetNetAmountOk returns a tuple with the NetAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetAmount

`func (o *SnowflakeDisbursementDetail) SetNetAmount(v float32)`

SetNetAmount sets NetAmount field to given value.

### HasNetAmount

`func (o *SnowflakeDisbursementDetail) HasNetAmount() bool`

HasNetAmount returns a boolean if a field has been set.

### GetStripeDisplayNumber

`func (o *SnowflakeDisbursementDetail) GetStripeDisplayNumber() string`

GetStripeDisplayNumber returns the StripeDisplayNumber field if non-nil, zero value otherwise.

### GetStripeDisplayNumberOk

`func (o *SnowflakeDisbursementDetail) GetStripeDisplayNumberOk() (*string, bool)`

GetStripeDisplayNumberOk returns a tuple with the StripeDisplayNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStripeDisplayNumber

`func (o *SnowflakeDisbursementDetail) SetStripeDisplayNumber(v string)`

SetStripeDisplayNumber sets StripeDisplayNumber field to given value.

### HasStripeDisplayNumber

`func (o *SnowflakeDisbursementDetail) HasStripeDisplayNumber() bool`

HasStripeDisplayNumber returns a boolean if a field has been set.

### GetTaxes

`func (o *SnowflakeDisbursementDetail) GetTaxes() float32`

GetTaxes returns the Taxes field if non-nil, zero value otherwise.

### GetTaxesOk

`func (o *SnowflakeDisbursementDetail) GetTaxesOk() (*float32, bool)`

GetTaxesOk returns a tuple with the Taxes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaxes

`func (o *SnowflakeDisbursementDetail) SetTaxes(v float32)`

SetTaxes sets Taxes field to given value.

### HasTaxes

`func (o *SnowflakeDisbursementDetail) HasTaxes() bool`

HasTaxes returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


