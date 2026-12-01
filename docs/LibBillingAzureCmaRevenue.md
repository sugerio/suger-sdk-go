# LibBillingAzureCmaRevenue

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AzureAssetID** | Pointer to **string** |  | [optional] 
**AzureBillingAccountID** | Pointer to **string** |  | [optional] 
**AzureCustomerID** | Pointer to **string** |  | [optional] 
**AzureOfferID** | Pointer to **string** |  | [optional] 
**AzurePlanID** | Pointer to **string** |  | [optional] 
**BillingModel** | Pointer to **string** |  | [optional] 
**BuyerID** | Pointer to **string** |  | [optional] 
**EarningID** | Pointer to **string** |  | [optional] 
**EarningUsd** | Pointer to **float32** |  | [optional] 
**EntitlementID** | Pointer to **string** |  | [optional] 
**EstimatedPayoutMonth** | Pointer to [**DatabaseSqlNullTime**](DatabaseSqlNullTime.md) |  | [optional] 
**InvoiceDate** | Pointer to [**DatabaseSqlNullTime**](DatabaseSqlNullTime.md) |  | [optional] 
**InvoiceDueDate** | Pointer to [**DatabaseSqlNullTime**](DatabaseSqlNullTime.md) |  | [optional] 
**InvoiceID** | Pointer to **string** |  | [optional] 
**OfferID** | Pointer to **string** |  | [optional] 
**OrganizationID** | Pointer to **string** |  | [optional] 
**PaymentID** | Pointer to **string** |  | [optional] 
**PaymentSentDate** | Pointer to [**DatabaseSqlNullTime**](DatabaseSqlNullTime.md) |  | [optional] 
**PaymentStatus** | Pointer to **string** |  | [optional] 
**PayoutStatus** | Pointer to **string** |  | [optional] 
**ProductID** | Pointer to **string** |  | [optional] 
**ProgramName** | Pointer to **string** |  | [optional] 
**PurchaseRecordID** | Pointer to **string** |  | [optional] 
**ResellerCity** | Pointer to **string** |  | [optional] 
**ResellerCompany** | Pointer to **string** |  | [optional] 
**ResellerCountry** | Pointer to **string** |  | [optional] 
**ResellerEmail** | Pointer to **string** |  | [optional] 
**ResellerID** | Pointer to **string** |  | [optional] 
**ResellerState** | Pointer to **string** |  | [optional] 
**RevenueUsd** | Pointer to **float32** |  | [optional] 
**TermEndDate** | Pointer to **string** |  | [optional] 
**TermStartDate** | Pointer to **string** |  | [optional] 
**TransactionDate** | Pointer to [**DatabaseSqlNullTime**](DatabaseSqlNullTime.md) |  | [optional] 

## Methods

### NewLibBillingAzureCmaRevenue

`func NewLibBillingAzureCmaRevenue() *LibBillingAzureCmaRevenue`

NewLibBillingAzureCmaRevenue instantiates a new LibBillingAzureCmaRevenue object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLibBillingAzureCmaRevenueWithDefaults

`func NewLibBillingAzureCmaRevenueWithDefaults() *LibBillingAzureCmaRevenue`

NewLibBillingAzureCmaRevenueWithDefaults instantiates a new LibBillingAzureCmaRevenue object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAzureAssetID

`func (o *LibBillingAzureCmaRevenue) GetAzureAssetID() string`

GetAzureAssetID returns the AzureAssetID field if non-nil, zero value otherwise.

### GetAzureAssetIDOk

`func (o *LibBillingAzureCmaRevenue) GetAzureAssetIDOk() (*string, bool)`

GetAzureAssetIDOk returns a tuple with the AzureAssetID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAzureAssetID

`func (o *LibBillingAzureCmaRevenue) SetAzureAssetID(v string)`

SetAzureAssetID sets AzureAssetID field to given value.

### HasAzureAssetID

`func (o *LibBillingAzureCmaRevenue) HasAzureAssetID() bool`

HasAzureAssetID returns a boolean if a field has been set.

### GetAzureBillingAccountID

`func (o *LibBillingAzureCmaRevenue) GetAzureBillingAccountID() string`

GetAzureBillingAccountID returns the AzureBillingAccountID field if non-nil, zero value otherwise.

### GetAzureBillingAccountIDOk

`func (o *LibBillingAzureCmaRevenue) GetAzureBillingAccountIDOk() (*string, bool)`

GetAzureBillingAccountIDOk returns a tuple with the AzureBillingAccountID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAzureBillingAccountID

`func (o *LibBillingAzureCmaRevenue) SetAzureBillingAccountID(v string)`

SetAzureBillingAccountID sets AzureBillingAccountID field to given value.

### HasAzureBillingAccountID

`func (o *LibBillingAzureCmaRevenue) HasAzureBillingAccountID() bool`

HasAzureBillingAccountID returns a boolean if a field has been set.

### GetAzureCustomerID

`func (o *LibBillingAzureCmaRevenue) GetAzureCustomerID() string`

GetAzureCustomerID returns the AzureCustomerID field if non-nil, zero value otherwise.

### GetAzureCustomerIDOk

`func (o *LibBillingAzureCmaRevenue) GetAzureCustomerIDOk() (*string, bool)`

GetAzureCustomerIDOk returns a tuple with the AzureCustomerID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAzureCustomerID

`func (o *LibBillingAzureCmaRevenue) SetAzureCustomerID(v string)`

SetAzureCustomerID sets AzureCustomerID field to given value.

### HasAzureCustomerID

`func (o *LibBillingAzureCmaRevenue) HasAzureCustomerID() bool`

HasAzureCustomerID returns a boolean if a field has been set.

### GetAzureOfferID

`func (o *LibBillingAzureCmaRevenue) GetAzureOfferID() string`

GetAzureOfferID returns the AzureOfferID field if non-nil, zero value otherwise.

### GetAzureOfferIDOk

`func (o *LibBillingAzureCmaRevenue) GetAzureOfferIDOk() (*string, bool)`

GetAzureOfferIDOk returns a tuple with the AzureOfferID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAzureOfferID

`func (o *LibBillingAzureCmaRevenue) SetAzureOfferID(v string)`

SetAzureOfferID sets AzureOfferID field to given value.

### HasAzureOfferID

`func (o *LibBillingAzureCmaRevenue) HasAzureOfferID() bool`

HasAzureOfferID returns a boolean if a field has been set.

### GetAzurePlanID

`func (o *LibBillingAzureCmaRevenue) GetAzurePlanID() string`

GetAzurePlanID returns the AzurePlanID field if non-nil, zero value otherwise.

### GetAzurePlanIDOk

`func (o *LibBillingAzureCmaRevenue) GetAzurePlanIDOk() (*string, bool)`

GetAzurePlanIDOk returns a tuple with the AzurePlanID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAzurePlanID

`func (o *LibBillingAzureCmaRevenue) SetAzurePlanID(v string)`

SetAzurePlanID sets AzurePlanID field to given value.

### HasAzurePlanID

`func (o *LibBillingAzureCmaRevenue) HasAzurePlanID() bool`

HasAzurePlanID returns a boolean if a field has been set.

### GetBillingModel

`func (o *LibBillingAzureCmaRevenue) GetBillingModel() string`

GetBillingModel returns the BillingModel field if non-nil, zero value otherwise.

### GetBillingModelOk

`func (o *LibBillingAzureCmaRevenue) GetBillingModelOk() (*string, bool)`

GetBillingModelOk returns a tuple with the BillingModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBillingModel

`func (o *LibBillingAzureCmaRevenue) SetBillingModel(v string)`

SetBillingModel sets BillingModel field to given value.

### HasBillingModel

`func (o *LibBillingAzureCmaRevenue) HasBillingModel() bool`

HasBillingModel returns a boolean if a field has been set.

### GetBuyerID

`func (o *LibBillingAzureCmaRevenue) GetBuyerID() string`

GetBuyerID returns the BuyerID field if non-nil, zero value otherwise.

### GetBuyerIDOk

`func (o *LibBillingAzureCmaRevenue) GetBuyerIDOk() (*string, bool)`

GetBuyerIDOk returns a tuple with the BuyerID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuyerID

`func (o *LibBillingAzureCmaRevenue) SetBuyerID(v string)`

SetBuyerID sets BuyerID field to given value.

### HasBuyerID

`func (o *LibBillingAzureCmaRevenue) HasBuyerID() bool`

HasBuyerID returns a boolean if a field has been set.

### GetEarningID

`func (o *LibBillingAzureCmaRevenue) GetEarningID() string`

GetEarningID returns the EarningID field if non-nil, zero value otherwise.

### GetEarningIDOk

`func (o *LibBillingAzureCmaRevenue) GetEarningIDOk() (*string, bool)`

GetEarningIDOk returns a tuple with the EarningID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEarningID

`func (o *LibBillingAzureCmaRevenue) SetEarningID(v string)`

SetEarningID sets EarningID field to given value.

### HasEarningID

`func (o *LibBillingAzureCmaRevenue) HasEarningID() bool`

HasEarningID returns a boolean if a field has been set.

### GetEarningUsd

`func (o *LibBillingAzureCmaRevenue) GetEarningUsd() float32`

GetEarningUsd returns the EarningUsd field if non-nil, zero value otherwise.

### GetEarningUsdOk

`func (o *LibBillingAzureCmaRevenue) GetEarningUsdOk() (*float32, bool)`

GetEarningUsdOk returns a tuple with the EarningUsd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEarningUsd

`func (o *LibBillingAzureCmaRevenue) SetEarningUsd(v float32)`

SetEarningUsd sets EarningUsd field to given value.

### HasEarningUsd

`func (o *LibBillingAzureCmaRevenue) HasEarningUsd() bool`

HasEarningUsd returns a boolean if a field has been set.

### GetEntitlementID

`func (o *LibBillingAzureCmaRevenue) GetEntitlementID() string`

GetEntitlementID returns the EntitlementID field if non-nil, zero value otherwise.

### GetEntitlementIDOk

`func (o *LibBillingAzureCmaRevenue) GetEntitlementIDOk() (*string, bool)`

GetEntitlementIDOk returns a tuple with the EntitlementID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntitlementID

`func (o *LibBillingAzureCmaRevenue) SetEntitlementID(v string)`

SetEntitlementID sets EntitlementID field to given value.

### HasEntitlementID

`func (o *LibBillingAzureCmaRevenue) HasEntitlementID() bool`

HasEntitlementID returns a boolean if a field has been set.

### GetEstimatedPayoutMonth

`func (o *LibBillingAzureCmaRevenue) GetEstimatedPayoutMonth() DatabaseSqlNullTime`

GetEstimatedPayoutMonth returns the EstimatedPayoutMonth field if non-nil, zero value otherwise.

### GetEstimatedPayoutMonthOk

`func (o *LibBillingAzureCmaRevenue) GetEstimatedPayoutMonthOk() (*DatabaseSqlNullTime, bool)`

GetEstimatedPayoutMonthOk returns a tuple with the EstimatedPayoutMonth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimatedPayoutMonth

`func (o *LibBillingAzureCmaRevenue) SetEstimatedPayoutMonth(v DatabaseSqlNullTime)`

SetEstimatedPayoutMonth sets EstimatedPayoutMonth field to given value.

### HasEstimatedPayoutMonth

`func (o *LibBillingAzureCmaRevenue) HasEstimatedPayoutMonth() bool`

HasEstimatedPayoutMonth returns a boolean if a field has been set.

### GetInvoiceDate

`func (o *LibBillingAzureCmaRevenue) GetInvoiceDate() DatabaseSqlNullTime`

GetInvoiceDate returns the InvoiceDate field if non-nil, zero value otherwise.

### GetInvoiceDateOk

`func (o *LibBillingAzureCmaRevenue) GetInvoiceDateOk() (*DatabaseSqlNullTime, bool)`

GetInvoiceDateOk returns a tuple with the InvoiceDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvoiceDate

`func (o *LibBillingAzureCmaRevenue) SetInvoiceDate(v DatabaseSqlNullTime)`

SetInvoiceDate sets InvoiceDate field to given value.

### HasInvoiceDate

`func (o *LibBillingAzureCmaRevenue) HasInvoiceDate() bool`

HasInvoiceDate returns a boolean if a field has been set.

### GetInvoiceDueDate

`func (o *LibBillingAzureCmaRevenue) GetInvoiceDueDate() DatabaseSqlNullTime`

GetInvoiceDueDate returns the InvoiceDueDate field if non-nil, zero value otherwise.

### GetInvoiceDueDateOk

`func (o *LibBillingAzureCmaRevenue) GetInvoiceDueDateOk() (*DatabaseSqlNullTime, bool)`

GetInvoiceDueDateOk returns a tuple with the InvoiceDueDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvoiceDueDate

`func (o *LibBillingAzureCmaRevenue) SetInvoiceDueDate(v DatabaseSqlNullTime)`

SetInvoiceDueDate sets InvoiceDueDate field to given value.

### HasInvoiceDueDate

`func (o *LibBillingAzureCmaRevenue) HasInvoiceDueDate() bool`

HasInvoiceDueDate returns a boolean if a field has been set.

### GetInvoiceID

`func (o *LibBillingAzureCmaRevenue) GetInvoiceID() string`

GetInvoiceID returns the InvoiceID field if non-nil, zero value otherwise.

### GetInvoiceIDOk

`func (o *LibBillingAzureCmaRevenue) GetInvoiceIDOk() (*string, bool)`

GetInvoiceIDOk returns a tuple with the InvoiceID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvoiceID

`func (o *LibBillingAzureCmaRevenue) SetInvoiceID(v string)`

SetInvoiceID sets InvoiceID field to given value.

### HasInvoiceID

`func (o *LibBillingAzureCmaRevenue) HasInvoiceID() bool`

HasInvoiceID returns a boolean if a field has been set.

### GetOfferID

`func (o *LibBillingAzureCmaRevenue) GetOfferID() string`

GetOfferID returns the OfferID field if non-nil, zero value otherwise.

### GetOfferIDOk

`func (o *LibBillingAzureCmaRevenue) GetOfferIDOk() (*string, bool)`

GetOfferIDOk returns a tuple with the OfferID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOfferID

`func (o *LibBillingAzureCmaRevenue) SetOfferID(v string)`

SetOfferID sets OfferID field to given value.

### HasOfferID

`func (o *LibBillingAzureCmaRevenue) HasOfferID() bool`

HasOfferID returns a boolean if a field has been set.

### GetOrganizationID

`func (o *LibBillingAzureCmaRevenue) GetOrganizationID() string`

GetOrganizationID returns the OrganizationID field if non-nil, zero value otherwise.

### GetOrganizationIDOk

`func (o *LibBillingAzureCmaRevenue) GetOrganizationIDOk() (*string, bool)`

GetOrganizationIDOk returns a tuple with the OrganizationID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationID

`func (o *LibBillingAzureCmaRevenue) SetOrganizationID(v string)`

SetOrganizationID sets OrganizationID field to given value.

### HasOrganizationID

`func (o *LibBillingAzureCmaRevenue) HasOrganizationID() bool`

HasOrganizationID returns a boolean if a field has been set.

### GetPaymentID

`func (o *LibBillingAzureCmaRevenue) GetPaymentID() string`

GetPaymentID returns the PaymentID field if non-nil, zero value otherwise.

### GetPaymentIDOk

`func (o *LibBillingAzureCmaRevenue) GetPaymentIDOk() (*string, bool)`

GetPaymentIDOk returns a tuple with the PaymentID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentID

`func (o *LibBillingAzureCmaRevenue) SetPaymentID(v string)`

SetPaymentID sets PaymentID field to given value.

### HasPaymentID

`func (o *LibBillingAzureCmaRevenue) HasPaymentID() bool`

HasPaymentID returns a boolean if a field has been set.

### GetPaymentSentDate

`func (o *LibBillingAzureCmaRevenue) GetPaymentSentDate() DatabaseSqlNullTime`

GetPaymentSentDate returns the PaymentSentDate field if non-nil, zero value otherwise.

### GetPaymentSentDateOk

`func (o *LibBillingAzureCmaRevenue) GetPaymentSentDateOk() (*DatabaseSqlNullTime, bool)`

GetPaymentSentDateOk returns a tuple with the PaymentSentDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentSentDate

`func (o *LibBillingAzureCmaRevenue) SetPaymentSentDate(v DatabaseSqlNullTime)`

SetPaymentSentDate sets PaymentSentDate field to given value.

### HasPaymentSentDate

`func (o *LibBillingAzureCmaRevenue) HasPaymentSentDate() bool`

HasPaymentSentDate returns a boolean if a field has been set.

### GetPaymentStatus

`func (o *LibBillingAzureCmaRevenue) GetPaymentStatus() string`

GetPaymentStatus returns the PaymentStatus field if non-nil, zero value otherwise.

### GetPaymentStatusOk

`func (o *LibBillingAzureCmaRevenue) GetPaymentStatusOk() (*string, bool)`

GetPaymentStatusOk returns a tuple with the PaymentStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentStatus

`func (o *LibBillingAzureCmaRevenue) SetPaymentStatus(v string)`

SetPaymentStatus sets PaymentStatus field to given value.

### HasPaymentStatus

`func (o *LibBillingAzureCmaRevenue) HasPaymentStatus() bool`

HasPaymentStatus returns a boolean if a field has been set.

### GetPayoutStatus

`func (o *LibBillingAzureCmaRevenue) GetPayoutStatus() string`

GetPayoutStatus returns the PayoutStatus field if non-nil, zero value otherwise.

### GetPayoutStatusOk

`func (o *LibBillingAzureCmaRevenue) GetPayoutStatusOk() (*string, bool)`

GetPayoutStatusOk returns a tuple with the PayoutStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPayoutStatus

`func (o *LibBillingAzureCmaRevenue) SetPayoutStatus(v string)`

SetPayoutStatus sets PayoutStatus field to given value.

### HasPayoutStatus

`func (o *LibBillingAzureCmaRevenue) HasPayoutStatus() bool`

HasPayoutStatus returns a boolean if a field has been set.

### GetProductID

`func (o *LibBillingAzureCmaRevenue) GetProductID() string`

GetProductID returns the ProductID field if non-nil, zero value otherwise.

### GetProductIDOk

`func (o *LibBillingAzureCmaRevenue) GetProductIDOk() (*string, bool)`

GetProductIDOk returns a tuple with the ProductID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductID

`func (o *LibBillingAzureCmaRevenue) SetProductID(v string)`

SetProductID sets ProductID field to given value.

### HasProductID

`func (o *LibBillingAzureCmaRevenue) HasProductID() bool`

HasProductID returns a boolean if a field has been set.

### GetProgramName

`func (o *LibBillingAzureCmaRevenue) GetProgramName() string`

GetProgramName returns the ProgramName field if non-nil, zero value otherwise.

### GetProgramNameOk

`func (o *LibBillingAzureCmaRevenue) GetProgramNameOk() (*string, bool)`

GetProgramNameOk returns a tuple with the ProgramName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProgramName

`func (o *LibBillingAzureCmaRevenue) SetProgramName(v string)`

SetProgramName sets ProgramName field to given value.

### HasProgramName

`func (o *LibBillingAzureCmaRevenue) HasProgramName() bool`

HasProgramName returns a boolean if a field has been set.

### GetPurchaseRecordID

`func (o *LibBillingAzureCmaRevenue) GetPurchaseRecordID() string`

GetPurchaseRecordID returns the PurchaseRecordID field if non-nil, zero value otherwise.

### GetPurchaseRecordIDOk

`func (o *LibBillingAzureCmaRevenue) GetPurchaseRecordIDOk() (*string, bool)`

GetPurchaseRecordIDOk returns a tuple with the PurchaseRecordID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPurchaseRecordID

`func (o *LibBillingAzureCmaRevenue) SetPurchaseRecordID(v string)`

SetPurchaseRecordID sets PurchaseRecordID field to given value.

### HasPurchaseRecordID

`func (o *LibBillingAzureCmaRevenue) HasPurchaseRecordID() bool`

HasPurchaseRecordID returns a boolean if a field has been set.

### GetResellerCity

`func (o *LibBillingAzureCmaRevenue) GetResellerCity() string`

GetResellerCity returns the ResellerCity field if non-nil, zero value otherwise.

### GetResellerCityOk

`func (o *LibBillingAzureCmaRevenue) GetResellerCityOk() (*string, bool)`

GetResellerCityOk returns a tuple with the ResellerCity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResellerCity

`func (o *LibBillingAzureCmaRevenue) SetResellerCity(v string)`

SetResellerCity sets ResellerCity field to given value.

### HasResellerCity

`func (o *LibBillingAzureCmaRevenue) HasResellerCity() bool`

HasResellerCity returns a boolean if a field has been set.

### GetResellerCompany

`func (o *LibBillingAzureCmaRevenue) GetResellerCompany() string`

GetResellerCompany returns the ResellerCompany field if non-nil, zero value otherwise.

### GetResellerCompanyOk

`func (o *LibBillingAzureCmaRevenue) GetResellerCompanyOk() (*string, bool)`

GetResellerCompanyOk returns a tuple with the ResellerCompany field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResellerCompany

`func (o *LibBillingAzureCmaRevenue) SetResellerCompany(v string)`

SetResellerCompany sets ResellerCompany field to given value.

### HasResellerCompany

`func (o *LibBillingAzureCmaRevenue) HasResellerCompany() bool`

HasResellerCompany returns a boolean if a field has been set.

### GetResellerCountry

`func (o *LibBillingAzureCmaRevenue) GetResellerCountry() string`

GetResellerCountry returns the ResellerCountry field if non-nil, zero value otherwise.

### GetResellerCountryOk

`func (o *LibBillingAzureCmaRevenue) GetResellerCountryOk() (*string, bool)`

GetResellerCountryOk returns a tuple with the ResellerCountry field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResellerCountry

`func (o *LibBillingAzureCmaRevenue) SetResellerCountry(v string)`

SetResellerCountry sets ResellerCountry field to given value.

### HasResellerCountry

`func (o *LibBillingAzureCmaRevenue) HasResellerCountry() bool`

HasResellerCountry returns a boolean if a field has been set.

### GetResellerEmail

`func (o *LibBillingAzureCmaRevenue) GetResellerEmail() string`

GetResellerEmail returns the ResellerEmail field if non-nil, zero value otherwise.

### GetResellerEmailOk

`func (o *LibBillingAzureCmaRevenue) GetResellerEmailOk() (*string, bool)`

GetResellerEmailOk returns a tuple with the ResellerEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResellerEmail

`func (o *LibBillingAzureCmaRevenue) SetResellerEmail(v string)`

SetResellerEmail sets ResellerEmail field to given value.

### HasResellerEmail

`func (o *LibBillingAzureCmaRevenue) HasResellerEmail() bool`

HasResellerEmail returns a boolean if a field has been set.

### GetResellerID

`func (o *LibBillingAzureCmaRevenue) GetResellerID() string`

GetResellerID returns the ResellerID field if non-nil, zero value otherwise.

### GetResellerIDOk

`func (o *LibBillingAzureCmaRevenue) GetResellerIDOk() (*string, bool)`

GetResellerIDOk returns a tuple with the ResellerID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResellerID

`func (o *LibBillingAzureCmaRevenue) SetResellerID(v string)`

SetResellerID sets ResellerID field to given value.

### HasResellerID

`func (o *LibBillingAzureCmaRevenue) HasResellerID() bool`

HasResellerID returns a boolean if a field has been set.

### GetResellerState

`func (o *LibBillingAzureCmaRevenue) GetResellerState() string`

GetResellerState returns the ResellerState field if non-nil, zero value otherwise.

### GetResellerStateOk

`func (o *LibBillingAzureCmaRevenue) GetResellerStateOk() (*string, bool)`

GetResellerStateOk returns a tuple with the ResellerState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResellerState

`func (o *LibBillingAzureCmaRevenue) SetResellerState(v string)`

SetResellerState sets ResellerState field to given value.

### HasResellerState

`func (o *LibBillingAzureCmaRevenue) HasResellerState() bool`

HasResellerState returns a boolean if a field has been set.

### GetRevenueUsd

`func (o *LibBillingAzureCmaRevenue) GetRevenueUsd() float32`

GetRevenueUsd returns the RevenueUsd field if non-nil, zero value otherwise.

### GetRevenueUsdOk

`func (o *LibBillingAzureCmaRevenue) GetRevenueUsdOk() (*float32, bool)`

GetRevenueUsdOk returns a tuple with the RevenueUsd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevenueUsd

`func (o *LibBillingAzureCmaRevenue) SetRevenueUsd(v float32)`

SetRevenueUsd sets RevenueUsd field to given value.

### HasRevenueUsd

`func (o *LibBillingAzureCmaRevenue) HasRevenueUsd() bool`

HasRevenueUsd returns a boolean if a field has been set.

### GetTermEndDate

`func (o *LibBillingAzureCmaRevenue) GetTermEndDate() string`

GetTermEndDate returns the TermEndDate field if non-nil, zero value otherwise.

### GetTermEndDateOk

`func (o *LibBillingAzureCmaRevenue) GetTermEndDateOk() (*string, bool)`

GetTermEndDateOk returns a tuple with the TermEndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTermEndDate

`func (o *LibBillingAzureCmaRevenue) SetTermEndDate(v string)`

SetTermEndDate sets TermEndDate field to given value.

### HasTermEndDate

`func (o *LibBillingAzureCmaRevenue) HasTermEndDate() bool`

HasTermEndDate returns a boolean if a field has been set.

### GetTermStartDate

`func (o *LibBillingAzureCmaRevenue) GetTermStartDate() string`

GetTermStartDate returns the TermStartDate field if non-nil, zero value otherwise.

### GetTermStartDateOk

`func (o *LibBillingAzureCmaRevenue) GetTermStartDateOk() (*string, bool)`

GetTermStartDateOk returns a tuple with the TermStartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTermStartDate

`func (o *LibBillingAzureCmaRevenue) SetTermStartDate(v string)`

SetTermStartDate sets TermStartDate field to given value.

### HasTermStartDate

`func (o *LibBillingAzureCmaRevenue) HasTermStartDate() bool`

HasTermStartDate returns a boolean if a field has been set.

### GetTransactionDate

`func (o *LibBillingAzureCmaRevenue) GetTransactionDate() DatabaseSqlNullTime`

GetTransactionDate returns the TransactionDate field if non-nil, zero value otherwise.

### GetTransactionDateOk

`func (o *LibBillingAzureCmaRevenue) GetTransactionDateOk() (*DatabaseSqlNullTime, bool)`

GetTransactionDateOk returns a tuple with the TransactionDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionDate

`func (o *LibBillingAzureCmaRevenue) SetTransactionDate(v DatabaseSqlNullTime)`

SetTransactionDate sets TransactionDate field to given value.

### HasTransactionDate

`func (o *LibBillingAzureCmaRevenue) HasTransactionDate() bool`

HasTransactionDate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


