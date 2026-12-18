# OracleRevenueRecordDetail

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AmountAfterTaxLc** | Pointer to **float32** |  | [optional] 
**BuyerID** | Pointer to **string** |  | [optional] 
**ChannelRecordID** | Pointer to **string** |  | [optional] 
**CreatedAt** | Pointer to **time.Time** |  | [optional] 
**CurrencyCode** | Pointer to **string** |  | [optional] 
**CustomerDomain** | Pointer to **string** |  | [optional] 
**CustomerID** | Pointer to **string** |  | [optional] 
**CustomerName** | Pointer to **string** |  | [optional] 
**DisbursementAmountUsd** | Pointer to **float32** |  | [optional] 
**EnterprisePeriod** | Pointer to **string** |  | [optional] 
**EnterpriseQuarter** | Pointer to **string** |  | [optional] 
**EntitlementID** | Pointer to **string** |  | [optional] 
**FxRateLcToUsd** | Pointer to **float32** |  | [optional] 
**ListingID** | Pointer to **string** |  | [optional] 
**ListingName** | Pointer to **string** |  | [optional] 
**OrganizationID** | Pointer to **string** |  | [optional] 
**PartnerID** | Pointer to **string** |  | [optional] 
**PartnerPaymentLc** | Pointer to **float32** |  | [optional] 
**PrivateOfferID** | Pointer to **string** |  | [optional] 
**PrivateOfferName** | Pointer to **string** |  | [optional] 
**ProductID** | Pointer to **string** |  | [optional] 
**Sku** | Pointer to **string** |  | [optional] 
**TaxAmountLc** | Pointer to **float32** |  | [optional] 
**UpdatedAt** | Pointer to **time.Time** |  | [optional] 
**UsedAmountLc** | Pointer to **float32** |  | [optional] 

## Methods

### NewOracleRevenueRecordDetail

`func NewOracleRevenueRecordDetail() *OracleRevenueRecordDetail`

NewOracleRevenueRecordDetail instantiates a new OracleRevenueRecordDetail object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOracleRevenueRecordDetailWithDefaults

`func NewOracleRevenueRecordDetailWithDefaults() *OracleRevenueRecordDetail`

NewOracleRevenueRecordDetailWithDefaults instantiates a new OracleRevenueRecordDetail object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAmountAfterTaxLc

`func (o *OracleRevenueRecordDetail) GetAmountAfterTaxLc() float32`

GetAmountAfterTaxLc returns the AmountAfterTaxLc field if non-nil, zero value otherwise.

### GetAmountAfterTaxLcOk

`func (o *OracleRevenueRecordDetail) GetAmountAfterTaxLcOk() (*float32, bool)`

GetAmountAfterTaxLcOk returns a tuple with the AmountAfterTaxLc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmountAfterTaxLc

`func (o *OracleRevenueRecordDetail) SetAmountAfterTaxLc(v float32)`

SetAmountAfterTaxLc sets AmountAfterTaxLc field to given value.

### HasAmountAfterTaxLc

`func (o *OracleRevenueRecordDetail) HasAmountAfterTaxLc() bool`

HasAmountAfterTaxLc returns a boolean if a field has been set.

### GetBuyerID

`func (o *OracleRevenueRecordDetail) GetBuyerID() string`

GetBuyerID returns the BuyerID field if non-nil, zero value otherwise.

### GetBuyerIDOk

`func (o *OracleRevenueRecordDetail) GetBuyerIDOk() (*string, bool)`

GetBuyerIDOk returns a tuple with the BuyerID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuyerID

`func (o *OracleRevenueRecordDetail) SetBuyerID(v string)`

SetBuyerID sets BuyerID field to given value.

### HasBuyerID

`func (o *OracleRevenueRecordDetail) HasBuyerID() bool`

HasBuyerID returns a boolean if a field has been set.

### GetChannelRecordID

`func (o *OracleRevenueRecordDetail) GetChannelRecordID() string`

GetChannelRecordID returns the ChannelRecordID field if non-nil, zero value otherwise.

### GetChannelRecordIDOk

`func (o *OracleRevenueRecordDetail) GetChannelRecordIDOk() (*string, bool)`

GetChannelRecordIDOk returns a tuple with the ChannelRecordID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelRecordID

`func (o *OracleRevenueRecordDetail) SetChannelRecordID(v string)`

SetChannelRecordID sets ChannelRecordID field to given value.

### HasChannelRecordID

`func (o *OracleRevenueRecordDetail) HasChannelRecordID() bool`

HasChannelRecordID returns a boolean if a field has been set.

### GetCreatedAt

`func (o *OracleRevenueRecordDetail) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *OracleRevenueRecordDetail) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *OracleRevenueRecordDetail) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *OracleRevenueRecordDetail) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetCurrencyCode

`func (o *OracleRevenueRecordDetail) GetCurrencyCode() string`

GetCurrencyCode returns the CurrencyCode field if non-nil, zero value otherwise.

### GetCurrencyCodeOk

`func (o *OracleRevenueRecordDetail) GetCurrencyCodeOk() (*string, bool)`

GetCurrencyCodeOk returns a tuple with the CurrencyCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrencyCode

`func (o *OracleRevenueRecordDetail) SetCurrencyCode(v string)`

SetCurrencyCode sets CurrencyCode field to given value.

### HasCurrencyCode

`func (o *OracleRevenueRecordDetail) HasCurrencyCode() bool`

HasCurrencyCode returns a boolean if a field has been set.

### GetCustomerDomain

`func (o *OracleRevenueRecordDetail) GetCustomerDomain() string`

GetCustomerDomain returns the CustomerDomain field if non-nil, zero value otherwise.

### GetCustomerDomainOk

`func (o *OracleRevenueRecordDetail) GetCustomerDomainOk() (*string, bool)`

GetCustomerDomainOk returns a tuple with the CustomerDomain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerDomain

`func (o *OracleRevenueRecordDetail) SetCustomerDomain(v string)`

SetCustomerDomain sets CustomerDomain field to given value.

### HasCustomerDomain

`func (o *OracleRevenueRecordDetail) HasCustomerDomain() bool`

HasCustomerDomain returns a boolean if a field has been set.

### GetCustomerID

`func (o *OracleRevenueRecordDetail) GetCustomerID() string`

GetCustomerID returns the CustomerID field if non-nil, zero value otherwise.

### GetCustomerIDOk

`func (o *OracleRevenueRecordDetail) GetCustomerIDOk() (*string, bool)`

GetCustomerIDOk returns a tuple with the CustomerID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerID

`func (o *OracleRevenueRecordDetail) SetCustomerID(v string)`

SetCustomerID sets CustomerID field to given value.

### HasCustomerID

`func (o *OracleRevenueRecordDetail) HasCustomerID() bool`

HasCustomerID returns a boolean if a field has been set.

### GetCustomerName

`func (o *OracleRevenueRecordDetail) GetCustomerName() string`

GetCustomerName returns the CustomerName field if non-nil, zero value otherwise.

### GetCustomerNameOk

`func (o *OracleRevenueRecordDetail) GetCustomerNameOk() (*string, bool)`

GetCustomerNameOk returns a tuple with the CustomerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerName

`func (o *OracleRevenueRecordDetail) SetCustomerName(v string)`

SetCustomerName sets CustomerName field to given value.

### HasCustomerName

`func (o *OracleRevenueRecordDetail) HasCustomerName() bool`

HasCustomerName returns a boolean if a field has been set.

### GetDisbursementAmountUsd

`func (o *OracleRevenueRecordDetail) GetDisbursementAmountUsd() float32`

GetDisbursementAmountUsd returns the DisbursementAmountUsd field if non-nil, zero value otherwise.

### GetDisbursementAmountUsdOk

`func (o *OracleRevenueRecordDetail) GetDisbursementAmountUsdOk() (*float32, bool)`

GetDisbursementAmountUsdOk returns a tuple with the DisbursementAmountUsd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisbursementAmountUsd

`func (o *OracleRevenueRecordDetail) SetDisbursementAmountUsd(v float32)`

SetDisbursementAmountUsd sets DisbursementAmountUsd field to given value.

### HasDisbursementAmountUsd

`func (o *OracleRevenueRecordDetail) HasDisbursementAmountUsd() bool`

HasDisbursementAmountUsd returns a boolean if a field has been set.

### GetEnterprisePeriod

`func (o *OracleRevenueRecordDetail) GetEnterprisePeriod() string`

GetEnterprisePeriod returns the EnterprisePeriod field if non-nil, zero value otherwise.

### GetEnterprisePeriodOk

`func (o *OracleRevenueRecordDetail) GetEnterprisePeriodOk() (*string, bool)`

GetEnterprisePeriodOk returns a tuple with the EnterprisePeriod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnterprisePeriod

`func (o *OracleRevenueRecordDetail) SetEnterprisePeriod(v string)`

SetEnterprisePeriod sets EnterprisePeriod field to given value.

### HasEnterprisePeriod

`func (o *OracleRevenueRecordDetail) HasEnterprisePeriod() bool`

HasEnterprisePeriod returns a boolean if a field has been set.

### GetEnterpriseQuarter

`func (o *OracleRevenueRecordDetail) GetEnterpriseQuarter() string`

GetEnterpriseQuarter returns the EnterpriseQuarter field if non-nil, zero value otherwise.

### GetEnterpriseQuarterOk

`func (o *OracleRevenueRecordDetail) GetEnterpriseQuarterOk() (*string, bool)`

GetEnterpriseQuarterOk returns a tuple with the EnterpriseQuarter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnterpriseQuarter

`func (o *OracleRevenueRecordDetail) SetEnterpriseQuarter(v string)`

SetEnterpriseQuarter sets EnterpriseQuarter field to given value.

### HasEnterpriseQuarter

`func (o *OracleRevenueRecordDetail) HasEnterpriseQuarter() bool`

HasEnterpriseQuarter returns a boolean if a field has been set.

### GetEntitlementID

`func (o *OracleRevenueRecordDetail) GetEntitlementID() string`

GetEntitlementID returns the EntitlementID field if non-nil, zero value otherwise.

### GetEntitlementIDOk

`func (o *OracleRevenueRecordDetail) GetEntitlementIDOk() (*string, bool)`

GetEntitlementIDOk returns a tuple with the EntitlementID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntitlementID

`func (o *OracleRevenueRecordDetail) SetEntitlementID(v string)`

SetEntitlementID sets EntitlementID field to given value.

### HasEntitlementID

`func (o *OracleRevenueRecordDetail) HasEntitlementID() bool`

HasEntitlementID returns a boolean if a field has been set.

### GetFxRateLcToUsd

`func (o *OracleRevenueRecordDetail) GetFxRateLcToUsd() float32`

GetFxRateLcToUsd returns the FxRateLcToUsd field if non-nil, zero value otherwise.

### GetFxRateLcToUsdOk

`func (o *OracleRevenueRecordDetail) GetFxRateLcToUsdOk() (*float32, bool)`

GetFxRateLcToUsdOk returns a tuple with the FxRateLcToUsd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFxRateLcToUsd

`func (o *OracleRevenueRecordDetail) SetFxRateLcToUsd(v float32)`

SetFxRateLcToUsd sets FxRateLcToUsd field to given value.

### HasFxRateLcToUsd

`func (o *OracleRevenueRecordDetail) HasFxRateLcToUsd() bool`

HasFxRateLcToUsd returns a boolean if a field has been set.

### GetListingID

`func (o *OracleRevenueRecordDetail) GetListingID() string`

GetListingID returns the ListingID field if non-nil, zero value otherwise.

### GetListingIDOk

`func (o *OracleRevenueRecordDetail) GetListingIDOk() (*string, bool)`

GetListingIDOk returns a tuple with the ListingID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetListingID

`func (o *OracleRevenueRecordDetail) SetListingID(v string)`

SetListingID sets ListingID field to given value.

### HasListingID

`func (o *OracleRevenueRecordDetail) HasListingID() bool`

HasListingID returns a boolean if a field has been set.

### GetListingName

`func (o *OracleRevenueRecordDetail) GetListingName() string`

GetListingName returns the ListingName field if non-nil, zero value otherwise.

### GetListingNameOk

`func (o *OracleRevenueRecordDetail) GetListingNameOk() (*string, bool)`

GetListingNameOk returns a tuple with the ListingName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetListingName

`func (o *OracleRevenueRecordDetail) SetListingName(v string)`

SetListingName sets ListingName field to given value.

### HasListingName

`func (o *OracleRevenueRecordDetail) HasListingName() bool`

HasListingName returns a boolean if a field has been set.

### GetOrganizationID

`func (o *OracleRevenueRecordDetail) GetOrganizationID() string`

GetOrganizationID returns the OrganizationID field if non-nil, zero value otherwise.

### GetOrganizationIDOk

`func (o *OracleRevenueRecordDetail) GetOrganizationIDOk() (*string, bool)`

GetOrganizationIDOk returns a tuple with the OrganizationID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationID

`func (o *OracleRevenueRecordDetail) SetOrganizationID(v string)`

SetOrganizationID sets OrganizationID field to given value.

### HasOrganizationID

`func (o *OracleRevenueRecordDetail) HasOrganizationID() bool`

HasOrganizationID returns a boolean if a field has been set.

### GetPartnerID

`func (o *OracleRevenueRecordDetail) GetPartnerID() string`

GetPartnerID returns the PartnerID field if non-nil, zero value otherwise.

### GetPartnerIDOk

`func (o *OracleRevenueRecordDetail) GetPartnerIDOk() (*string, bool)`

GetPartnerIDOk returns a tuple with the PartnerID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerID

`func (o *OracleRevenueRecordDetail) SetPartnerID(v string)`

SetPartnerID sets PartnerID field to given value.

### HasPartnerID

`func (o *OracleRevenueRecordDetail) HasPartnerID() bool`

HasPartnerID returns a boolean if a field has been set.

### GetPartnerPaymentLc

`func (o *OracleRevenueRecordDetail) GetPartnerPaymentLc() float32`

GetPartnerPaymentLc returns the PartnerPaymentLc field if non-nil, zero value otherwise.

### GetPartnerPaymentLcOk

`func (o *OracleRevenueRecordDetail) GetPartnerPaymentLcOk() (*float32, bool)`

GetPartnerPaymentLcOk returns a tuple with the PartnerPaymentLc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerPaymentLc

`func (o *OracleRevenueRecordDetail) SetPartnerPaymentLc(v float32)`

SetPartnerPaymentLc sets PartnerPaymentLc field to given value.

### HasPartnerPaymentLc

`func (o *OracleRevenueRecordDetail) HasPartnerPaymentLc() bool`

HasPartnerPaymentLc returns a boolean if a field has been set.

### GetPrivateOfferID

`func (o *OracleRevenueRecordDetail) GetPrivateOfferID() string`

GetPrivateOfferID returns the PrivateOfferID field if non-nil, zero value otherwise.

### GetPrivateOfferIDOk

`func (o *OracleRevenueRecordDetail) GetPrivateOfferIDOk() (*string, bool)`

GetPrivateOfferIDOk returns a tuple with the PrivateOfferID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivateOfferID

`func (o *OracleRevenueRecordDetail) SetPrivateOfferID(v string)`

SetPrivateOfferID sets PrivateOfferID field to given value.

### HasPrivateOfferID

`func (o *OracleRevenueRecordDetail) HasPrivateOfferID() bool`

HasPrivateOfferID returns a boolean if a field has been set.

### GetPrivateOfferName

`func (o *OracleRevenueRecordDetail) GetPrivateOfferName() string`

GetPrivateOfferName returns the PrivateOfferName field if non-nil, zero value otherwise.

### GetPrivateOfferNameOk

`func (o *OracleRevenueRecordDetail) GetPrivateOfferNameOk() (*string, bool)`

GetPrivateOfferNameOk returns a tuple with the PrivateOfferName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivateOfferName

`func (o *OracleRevenueRecordDetail) SetPrivateOfferName(v string)`

SetPrivateOfferName sets PrivateOfferName field to given value.

### HasPrivateOfferName

`func (o *OracleRevenueRecordDetail) HasPrivateOfferName() bool`

HasPrivateOfferName returns a boolean if a field has been set.

### GetProductID

`func (o *OracleRevenueRecordDetail) GetProductID() string`

GetProductID returns the ProductID field if non-nil, zero value otherwise.

### GetProductIDOk

`func (o *OracleRevenueRecordDetail) GetProductIDOk() (*string, bool)`

GetProductIDOk returns a tuple with the ProductID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductID

`func (o *OracleRevenueRecordDetail) SetProductID(v string)`

SetProductID sets ProductID field to given value.

### HasProductID

`func (o *OracleRevenueRecordDetail) HasProductID() bool`

HasProductID returns a boolean if a field has been set.

### GetSku

`func (o *OracleRevenueRecordDetail) GetSku() string`

GetSku returns the Sku field if non-nil, zero value otherwise.

### GetSkuOk

`func (o *OracleRevenueRecordDetail) GetSkuOk() (*string, bool)`

GetSkuOk returns a tuple with the Sku field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSku

`func (o *OracleRevenueRecordDetail) SetSku(v string)`

SetSku sets Sku field to given value.

### HasSku

`func (o *OracleRevenueRecordDetail) HasSku() bool`

HasSku returns a boolean if a field has been set.

### GetTaxAmountLc

`func (o *OracleRevenueRecordDetail) GetTaxAmountLc() float32`

GetTaxAmountLc returns the TaxAmountLc field if non-nil, zero value otherwise.

### GetTaxAmountLcOk

`func (o *OracleRevenueRecordDetail) GetTaxAmountLcOk() (*float32, bool)`

GetTaxAmountLcOk returns a tuple with the TaxAmountLc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaxAmountLc

`func (o *OracleRevenueRecordDetail) SetTaxAmountLc(v float32)`

SetTaxAmountLc sets TaxAmountLc field to given value.

### HasTaxAmountLc

`func (o *OracleRevenueRecordDetail) HasTaxAmountLc() bool`

HasTaxAmountLc returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *OracleRevenueRecordDetail) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *OracleRevenueRecordDetail) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *OracleRevenueRecordDetail) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *OracleRevenueRecordDetail) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUsedAmountLc

`func (o *OracleRevenueRecordDetail) GetUsedAmountLc() float32`

GetUsedAmountLc returns the UsedAmountLc field if non-nil, zero value otherwise.

### GetUsedAmountLcOk

`func (o *OracleRevenueRecordDetail) GetUsedAmountLcOk() (*float32, bool)`

GetUsedAmountLcOk returns a tuple with the UsedAmountLc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsedAmountLc

`func (o *OracleRevenueRecordDetail) SetUsedAmountLc(v float32)`

SetUsedAmountLc sets UsedAmountLc field to given value.

### HasUsedAmountLc

`func (o *OracleRevenueRecordDetail) HasUsedAmountLc() bool`

HasUsedAmountLc returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


