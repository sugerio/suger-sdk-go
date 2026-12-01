# LibBillingAwsBillingEvent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Action** | Pointer to **string** |  | [optional] 
**ActionDate** | Pointer to [**DatabaseSqlNullTime**](DatabaseSqlNullTime.md) |  | [optional] 
**AgreementID** | Pointer to **string** |  | [optional] 
**Amount** | Pointer to **float32** |  | [optional] 
**BalanceImpacting** | Pointer to **int32** |  | [optional] 
**BankTraceID** | Pointer to **string** |  | [optional] 
**BillingAddressID** | Pointer to **string** |  | [optional] 
**BrokerID** | Pointer to **string** |  | [optional] 
**BuyerID** | Pointer to **string** |  | [optional] 
**BuyerTransactionReferenceID** | Pointer to **string** |  | [optional] 
**Currency** | Pointer to **string** |  | [optional] 
**DataFeedProductID** | Pointer to **string** |  | [optional] 
**DisbursementBillingEventID** | Pointer to **string** |  | [optional] 
**DisbursementReferenceNumber** | Pointer to **string** |  | [optional] 
**EndUserAccountID** | Pointer to **string** |  | [optional] 
**EntitlementID** | Pointer to **string** |  | [optional] 
**FromAccountID** | Pointer to **string** |  | [optional] 
**Id** | Pointer to **string** |  | [optional] 
**InsertDate** | Pointer to [**DatabaseSqlNullTime**](DatabaseSqlNullTime.md) |  | [optional] 
**InvoiceDate** | Pointer to [**DatabaseSqlNullTime**](DatabaseSqlNullTime.md) |  | [optional] 
**InvoiceID** | Pointer to **string** |  | [optional] 
**OfferID** | Pointer to **string** |  | [optional] 
**OrganizationID** | Pointer to **string** |  | [optional] 
**ParentBillingEventID** | Pointer to **string** |  | [optional] 
**PaymentDueDate** | Pointer to [**DatabaseSqlNullTime**](DatabaseSqlNullTime.md) |  | [optional] 
**ProductID** | Pointer to **string** |  | [optional] 
**RefundedBuyerTransactionReferenceID** | Pointer to **string** |  | [optional] 
**ToAccountID** | Pointer to **string** |  | [optional] 
**TransactionReferenceID** | Pointer to **string** |  | [optional] 
**TransactionType** | Pointer to **string** |  | [optional] 
**UsagePeriodEndDate** | Pointer to [**DatabaseSqlNullTime**](DatabaseSqlNullTime.md) |  | [optional] 
**UsagePeriodStartDate** | Pointer to [**DatabaseSqlNullTime**](DatabaseSqlNullTime.md) |  | [optional] 

## Methods

### NewLibBillingAwsBillingEvent

`func NewLibBillingAwsBillingEvent() *LibBillingAwsBillingEvent`

NewLibBillingAwsBillingEvent instantiates a new LibBillingAwsBillingEvent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLibBillingAwsBillingEventWithDefaults

`func NewLibBillingAwsBillingEventWithDefaults() *LibBillingAwsBillingEvent`

NewLibBillingAwsBillingEventWithDefaults instantiates a new LibBillingAwsBillingEvent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAction

`func (o *LibBillingAwsBillingEvent) GetAction() string`

GetAction returns the Action field if non-nil, zero value otherwise.

### GetActionOk

`func (o *LibBillingAwsBillingEvent) GetActionOk() (*string, bool)`

GetActionOk returns a tuple with the Action field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAction

`func (o *LibBillingAwsBillingEvent) SetAction(v string)`

SetAction sets Action field to given value.

### HasAction

`func (o *LibBillingAwsBillingEvent) HasAction() bool`

HasAction returns a boolean if a field has been set.

### GetActionDate

`func (o *LibBillingAwsBillingEvent) GetActionDate() DatabaseSqlNullTime`

GetActionDate returns the ActionDate field if non-nil, zero value otherwise.

### GetActionDateOk

`func (o *LibBillingAwsBillingEvent) GetActionDateOk() (*DatabaseSqlNullTime, bool)`

GetActionDateOk returns a tuple with the ActionDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActionDate

`func (o *LibBillingAwsBillingEvent) SetActionDate(v DatabaseSqlNullTime)`

SetActionDate sets ActionDate field to given value.

### HasActionDate

`func (o *LibBillingAwsBillingEvent) HasActionDate() bool`

HasActionDate returns a boolean if a field has been set.

### GetAgreementID

`func (o *LibBillingAwsBillingEvent) GetAgreementID() string`

GetAgreementID returns the AgreementID field if non-nil, zero value otherwise.

### GetAgreementIDOk

`func (o *LibBillingAwsBillingEvent) GetAgreementIDOk() (*string, bool)`

GetAgreementIDOk returns a tuple with the AgreementID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgreementID

`func (o *LibBillingAwsBillingEvent) SetAgreementID(v string)`

SetAgreementID sets AgreementID field to given value.

### HasAgreementID

`func (o *LibBillingAwsBillingEvent) HasAgreementID() bool`

HasAgreementID returns a boolean if a field has been set.

### GetAmount

`func (o *LibBillingAwsBillingEvent) GetAmount() float32`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *LibBillingAwsBillingEvent) GetAmountOk() (*float32, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *LibBillingAwsBillingEvent) SetAmount(v float32)`

SetAmount sets Amount field to given value.

### HasAmount

`func (o *LibBillingAwsBillingEvent) HasAmount() bool`

HasAmount returns a boolean if a field has been set.

### GetBalanceImpacting

`func (o *LibBillingAwsBillingEvent) GetBalanceImpacting() int32`

GetBalanceImpacting returns the BalanceImpacting field if non-nil, zero value otherwise.

### GetBalanceImpactingOk

`func (o *LibBillingAwsBillingEvent) GetBalanceImpactingOk() (*int32, bool)`

GetBalanceImpactingOk returns a tuple with the BalanceImpacting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBalanceImpacting

`func (o *LibBillingAwsBillingEvent) SetBalanceImpacting(v int32)`

SetBalanceImpacting sets BalanceImpacting field to given value.

### HasBalanceImpacting

`func (o *LibBillingAwsBillingEvent) HasBalanceImpacting() bool`

HasBalanceImpacting returns a boolean if a field has been set.

### GetBankTraceID

`func (o *LibBillingAwsBillingEvent) GetBankTraceID() string`

GetBankTraceID returns the BankTraceID field if non-nil, zero value otherwise.

### GetBankTraceIDOk

`func (o *LibBillingAwsBillingEvent) GetBankTraceIDOk() (*string, bool)`

GetBankTraceIDOk returns a tuple with the BankTraceID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBankTraceID

`func (o *LibBillingAwsBillingEvent) SetBankTraceID(v string)`

SetBankTraceID sets BankTraceID field to given value.

### HasBankTraceID

`func (o *LibBillingAwsBillingEvent) HasBankTraceID() bool`

HasBankTraceID returns a boolean if a field has been set.

### GetBillingAddressID

`func (o *LibBillingAwsBillingEvent) GetBillingAddressID() string`

GetBillingAddressID returns the BillingAddressID field if non-nil, zero value otherwise.

### GetBillingAddressIDOk

`func (o *LibBillingAwsBillingEvent) GetBillingAddressIDOk() (*string, bool)`

GetBillingAddressIDOk returns a tuple with the BillingAddressID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBillingAddressID

`func (o *LibBillingAwsBillingEvent) SetBillingAddressID(v string)`

SetBillingAddressID sets BillingAddressID field to given value.

### HasBillingAddressID

`func (o *LibBillingAwsBillingEvent) HasBillingAddressID() bool`

HasBillingAddressID returns a boolean if a field has been set.

### GetBrokerID

`func (o *LibBillingAwsBillingEvent) GetBrokerID() string`

GetBrokerID returns the BrokerID field if non-nil, zero value otherwise.

### GetBrokerIDOk

`func (o *LibBillingAwsBillingEvent) GetBrokerIDOk() (*string, bool)`

GetBrokerIDOk returns a tuple with the BrokerID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBrokerID

`func (o *LibBillingAwsBillingEvent) SetBrokerID(v string)`

SetBrokerID sets BrokerID field to given value.

### HasBrokerID

`func (o *LibBillingAwsBillingEvent) HasBrokerID() bool`

HasBrokerID returns a boolean if a field has been set.

### GetBuyerID

`func (o *LibBillingAwsBillingEvent) GetBuyerID() string`

GetBuyerID returns the BuyerID field if non-nil, zero value otherwise.

### GetBuyerIDOk

`func (o *LibBillingAwsBillingEvent) GetBuyerIDOk() (*string, bool)`

GetBuyerIDOk returns a tuple with the BuyerID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuyerID

`func (o *LibBillingAwsBillingEvent) SetBuyerID(v string)`

SetBuyerID sets BuyerID field to given value.

### HasBuyerID

`func (o *LibBillingAwsBillingEvent) HasBuyerID() bool`

HasBuyerID returns a boolean if a field has been set.

### GetBuyerTransactionReferenceID

`func (o *LibBillingAwsBillingEvent) GetBuyerTransactionReferenceID() string`

GetBuyerTransactionReferenceID returns the BuyerTransactionReferenceID field if non-nil, zero value otherwise.

### GetBuyerTransactionReferenceIDOk

`func (o *LibBillingAwsBillingEvent) GetBuyerTransactionReferenceIDOk() (*string, bool)`

GetBuyerTransactionReferenceIDOk returns a tuple with the BuyerTransactionReferenceID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuyerTransactionReferenceID

`func (o *LibBillingAwsBillingEvent) SetBuyerTransactionReferenceID(v string)`

SetBuyerTransactionReferenceID sets BuyerTransactionReferenceID field to given value.

### HasBuyerTransactionReferenceID

`func (o *LibBillingAwsBillingEvent) HasBuyerTransactionReferenceID() bool`

HasBuyerTransactionReferenceID returns a boolean if a field has been set.

### GetCurrency

`func (o *LibBillingAwsBillingEvent) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *LibBillingAwsBillingEvent) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *LibBillingAwsBillingEvent) SetCurrency(v string)`

SetCurrency sets Currency field to given value.

### HasCurrency

`func (o *LibBillingAwsBillingEvent) HasCurrency() bool`

HasCurrency returns a boolean if a field has been set.

### GetDataFeedProductID

`func (o *LibBillingAwsBillingEvent) GetDataFeedProductID() string`

GetDataFeedProductID returns the DataFeedProductID field if non-nil, zero value otherwise.

### GetDataFeedProductIDOk

`func (o *LibBillingAwsBillingEvent) GetDataFeedProductIDOk() (*string, bool)`

GetDataFeedProductIDOk returns a tuple with the DataFeedProductID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataFeedProductID

`func (o *LibBillingAwsBillingEvent) SetDataFeedProductID(v string)`

SetDataFeedProductID sets DataFeedProductID field to given value.

### HasDataFeedProductID

`func (o *LibBillingAwsBillingEvent) HasDataFeedProductID() bool`

HasDataFeedProductID returns a boolean if a field has been set.

### GetDisbursementBillingEventID

`func (o *LibBillingAwsBillingEvent) GetDisbursementBillingEventID() string`

GetDisbursementBillingEventID returns the DisbursementBillingEventID field if non-nil, zero value otherwise.

### GetDisbursementBillingEventIDOk

`func (o *LibBillingAwsBillingEvent) GetDisbursementBillingEventIDOk() (*string, bool)`

GetDisbursementBillingEventIDOk returns a tuple with the DisbursementBillingEventID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisbursementBillingEventID

`func (o *LibBillingAwsBillingEvent) SetDisbursementBillingEventID(v string)`

SetDisbursementBillingEventID sets DisbursementBillingEventID field to given value.

### HasDisbursementBillingEventID

`func (o *LibBillingAwsBillingEvent) HasDisbursementBillingEventID() bool`

HasDisbursementBillingEventID returns a boolean if a field has been set.

### GetDisbursementReferenceNumber

`func (o *LibBillingAwsBillingEvent) GetDisbursementReferenceNumber() string`

GetDisbursementReferenceNumber returns the DisbursementReferenceNumber field if non-nil, zero value otherwise.

### GetDisbursementReferenceNumberOk

`func (o *LibBillingAwsBillingEvent) GetDisbursementReferenceNumberOk() (*string, bool)`

GetDisbursementReferenceNumberOk returns a tuple with the DisbursementReferenceNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisbursementReferenceNumber

`func (o *LibBillingAwsBillingEvent) SetDisbursementReferenceNumber(v string)`

SetDisbursementReferenceNumber sets DisbursementReferenceNumber field to given value.

### HasDisbursementReferenceNumber

`func (o *LibBillingAwsBillingEvent) HasDisbursementReferenceNumber() bool`

HasDisbursementReferenceNumber returns a boolean if a field has been set.

### GetEndUserAccountID

`func (o *LibBillingAwsBillingEvent) GetEndUserAccountID() string`

GetEndUserAccountID returns the EndUserAccountID field if non-nil, zero value otherwise.

### GetEndUserAccountIDOk

`func (o *LibBillingAwsBillingEvent) GetEndUserAccountIDOk() (*string, bool)`

GetEndUserAccountIDOk returns a tuple with the EndUserAccountID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndUserAccountID

`func (o *LibBillingAwsBillingEvent) SetEndUserAccountID(v string)`

SetEndUserAccountID sets EndUserAccountID field to given value.

### HasEndUserAccountID

`func (o *LibBillingAwsBillingEvent) HasEndUserAccountID() bool`

HasEndUserAccountID returns a boolean if a field has been set.

### GetEntitlementID

`func (o *LibBillingAwsBillingEvent) GetEntitlementID() string`

GetEntitlementID returns the EntitlementID field if non-nil, zero value otherwise.

### GetEntitlementIDOk

`func (o *LibBillingAwsBillingEvent) GetEntitlementIDOk() (*string, bool)`

GetEntitlementIDOk returns a tuple with the EntitlementID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntitlementID

`func (o *LibBillingAwsBillingEvent) SetEntitlementID(v string)`

SetEntitlementID sets EntitlementID field to given value.

### HasEntitlementID

`func (o *LibBillingAwsBillingEvent) HasEntitlementID() bool`

HasEntitlementID returns a boolean if a field has been set.

### GetFromAccountID

`func (o *LibBillingAwsBillingEvent) GetFromAccountID() string`

GetFromAccountID returns the FromAccountID field if non-nil, zero value otherwise.

### GetFromAccountIDOk

`func (o *LibBillingAwsBillingEvent) GetFromAccountIDOk() (*string, bool)`

GetFromAccountIDOk returns a tuple with the FromAccountID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromAccountID

`func (o *LibBillingAwsBillingEvent) SetFromAccountID(v string)`

SetFromAccountID sets FromAccountID field to given value.

### HasFromAccountID

`func (o *LibBillingAwsBillingEvent) HasFromAccountID() bool`

HasFromAccountID returns a boolean if a field has been set.

### GetId

`func (o *LibBillingAwsBillingEvent) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *LibBillingAwsBillingEvent) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *LibBillingAwsBillingEvent) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *LibBillingAwsBillingEvent) HasId() bool`

HasId returns a boolean if a field has been set.

### GetInsertDate

`func (o *LibBillingAwsBillingEvent) GetInsertDate() DatabaseSqlNullTime`

GetInsertDate returns the InsertDate field if non-nil, zero value otherwise.

### GetInsertDateOk

`func (o *LibBillingAwsBillingEvent) GetInsertDateOk() (*DatabaseSqlNullTime, bool)`

GetInsertDateOk returns a tuple with the InsertDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInsertDate

`func (o *LibBillingAwsBillingEvent) SetInsertDate(v DatabaseSqlNullTime)`

SetInsertDate sets InsertDate field to given value.

### HasInsertDate

`func (o *LibBillingAwsBillingEvent) HasInsertDate() bool`

HasInsertDate returns a boolean if a field has been set.

### GetInvoiceDate

`func (o *LibBillingAwsBillingEvent) GetInvoiceDate() DatabaseSqlNullTime`

GetInvoiceDate returns the InvoiceDate field if non-nil, zero value otherwise.

### GetInvoiceDateOk

`func (o *LibBillingAwsBillingEvent) GetInvoiceDateOk() (*DatabaseSqlNullTime, bool)`

GetInvoiceDateOk returns a tuple with the InvoiceDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvoiceDate

`func (o *LibBillingAwsBillingEvent) SetInvoiceDate(v DatabaseSqlNullTime)`

SetInvoiceDate sets InvoiceDate field to given value.

### HasInvoiceDate

`func (o *LibBillingAwsBillingEvent) HasInvoiceDate() bool`

HasInvoiceDate returns a boolean if a field has been set.

### GetInvoiceID

`func (o *LibBillingAwsBillingEvent) GetInvoiceID() string`

GetInvoiceID returns the InvoiceID field if non-nil, zero value otherwise.

### GetInvoiceIDOk

`func (o *LibBillingAwsBillingEvent) GetInvoiceIDOk() (*string, bool)`

GetInvoiceIDOk returns a tuple with the InvoiceID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvoiceID

`func (o *LibBillingAwsBillingEvent) SetInvoiceID(v string)`

SetInvoiceID sets InvoiceID field to given value.

### HasInvoiceID

`func (o *LibBillingAwsBillingEvent) HasInvoiceID() bool`

HasInvoiceID returns a boolean if a field has been set.

### GetOfferID

`func (o *LibBillingAwsBillingEvent) GetOfferID() string`

GetOfferID returns the OfferID field if non-nil, zero value otherwise.

### GetOfferIDOk

`func (o *LibBillingAwsBillingEvent) GetOfferIDOk() (*string, bool)`

GetOfferIDOk returns a tuple with the OfferID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOfferID

`func (o *LibBillingAwsBillingEvent) SetOfferID(v string)`

SetOfferID sets OfferID field to given value.

### HasOfferID

`func (o *LibBillingAwsBillingEvent) HasOfferID() bool`

HasOfferID returns a boolean if a field has been set.

### GetOrganizationID

`func (o *LibBillingAwsBillingEvent) GetOrganizationID() string`

GetOrganizationID returns the OrganizationID field if non-nil, zero value otherwise.

### GetOrganizationIDOk

`func (o *LibBillingAwsBillingEvent) GetOrganizationIDOk() (*string, bool)`

GetOrganizationIDOk returns a tuple with the OrganizationID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationID

`func (o *LibBillingAwsBillingEvent) SetOrganizationID(v string)`

SetOrganizationID sets OrganizationID field to given value.

### HasOrganizationID

`func (o *LibBillingAwsBillingEvent) HasOrganizationID() bool`

HasOrganizationID returns a boolean if a field has been set.

### GetParentBillingEventID

`func (o *LibBillingAwsBillingEvent) GetParentBillingEventID() string`

GetParentBillingEventID returns the ParentBillingEventID field if non-nil, zero value otherwise.

### GetParentBillingEventIDOk

`func (o *LibBillingAwsBillingEvent) GetParentBillingEventIDOk() (*string, bool)`

GetParentBillingEventIDOk returns a tuple with the ParentBillingEventID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentBillingEventID

`func (o *LibBillingAwsBillingEvent) SetParentBillingEventID(v string)`

SetParentBillingEventID sets ParentBillingEventID field to given value.

### HasParentBillingEventID

`func (o *LibBillingAwsBillingEvent) HasParentBillingEventID() bool`

HasParentBillingEventID returns a boolean if a field has been set.

### GetPaymentDueDate

`func (o *LibBillingAwsBillingEvent) GetPaymentDueDate() DatabaseSqlNullTime`

GetPaymentDueDate returns the PaymentDueDate field if non-nil, zero value otherwise.

### GetPaymentDueDateOk

`func (o *LibBillingAwsBillingEvent) GetPaymentDueDateOk() (*DatabaseSqlNullTime, bool)`

GetPaymentDueDateOk returns a tuple with the PaymentDueDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentDueDate

`func (o *LibBillingAwsBillingEvent) SetPaymentDueDate(v DatabaseSqlNullTime)`

SetPaymentDueDate sets PaymentDueDate field to given value.

### HasPaymentDueDate

`func (o *LibBillingAwsBillingEvent) HasPaymentDueDate() bool`

HasPaymentDueDate returns a boolean if a field has been set.

### GetProductID

`func (o *LibBillingAwsBillingEvent) GetProductID() string`

GetProductID returns the ProductID field if non-nil, zero value otherwise.

### GetProductIDOk

`func (o *LibBillingAwsBillingEvent) GetProductIDOk() (*string, bool)`

GetProductIDOk returns a tuple with the ProductID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductID

`func (o *LibBillingAwsBillingEvent) SetProductID(v string)`

SetProductID sets ProductID field to given value.

### HasProductID

`func (o *LibBillingAwsBillingEvent) HasProductID() bool`

HasProductID returns a boolean if a field has been set.

### GetRefundedBuyerTransactionReferenceID

`func (o *LibBillingAwsBillingEvent) GetRefundedBuyerTransactionReferenceID() string`

GetRefundedBuyerTransactionReferenceID returns the RefundedBuyerTransactionReferenceID field if non-nil, zero value otherwise.

### GetRefundedBuyerTransactionReferenceIDOk

`func (o *LibBillingAwsBillingEvent) GetRefundedBuyerTransactionReferenceIDOk() (*string, bool)`

GetRefundedBuyerTransactionReferenceIDOk returns a tuple with the RefundedBuyerTransactionReferenceID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefundedBuyerTransactionReferenceID

`func (o *LibBillingAwsBillingEvent) SetRefundedBuyerTransactionReferenceID(v string)`

SetRefundedBuyerTransactionReferenceID sets RefundedBuyerTransactionReferenceID field to given value.

### HasRefundedBuyerTransactionReferenceID

`func (o *LibBillingAwsBillingEvent) HasRefundedBuyerTransactionReferenceID() bool`

HasRefundedBuyerTransactionReferenceID returns a boolean if a field has been set.

### GetToAccountID

`func (o *LibBillingAwsBillingEvent) GetToAccountID() string`

GetToAccountID returns the ToAccountID field if non-nil, zero value otherwise.

### GetToAccountIDOk

`func (o *LibBillingAwsBillingEvent) GetToAccountIDOk() (*string, bool)`

GetToAccountIDOk returns a tuple with the ToAccountID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToAccountID

`func (o *LibBillingAwsBillingEvent) SetToAccountID(v string)`

SetToAccountID sets ToAccountID field to given value.

### HasToAccountID

`func (o *LibBillingAwsBillingEvent) HasToAccountID() bool`

HasToAccountID returns a boolean if a field has been set.

### GetTransactionReferenceID

`func (o *LibBillingAwsBillingEvent) GetTransactionReferenceID() string`

GetTransactionReferenceID returns the TransactionReferenceID field if non-nil, zero value otherwise.

### GetTransactionReferenceIDOk

`func (o *LibBillingAwsBillingEvent) GetTransactionReferenceIDOk() (*string, bool)`

GetTransactionReferenceIDOk returns a tuple with the TransactionReferenceID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionReferenceID

`func (o *LibBillingAwsBillingEvent) SetTransactionReferenceID(v string)`

SetTransactionReferenceID sets TransactionReferenceID field to given value.

### HasTransactionReferenceID

`func (o *LibBillingAwsBillingEvent) HasTransactionReferenceID() bool`

HasTransactionReferenceID returns a boolean if a field has been set.

### GetTransactionType

`func (o *LibBillingAwsBillingEvent) GetTransactionType() string`

GetTransactionType returns the TransactionType field if non-nil, zero value otherwise.

### GetTransactionTypeOk

`func (o *LibBillingAwsBillingEvent) GetTransactionTypeOk() (*string, bool)`

GetTransactionTypeOk returns a tuple with the TransactionType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionType

`func (o *LibBillingAwsBillingEvent) SetTransactionType(v string)`

SetTransactionType sets TransactionType field to given value.

### HasTransactionType

`func (o *LibBillingAwsBillingEvent) HasTransactionType() bool`

HasTransactionType returns a boolean if a field has been set.

### GetUsagePeriodEndDate

`func (o *LibBillingAwsBillingEvent) GetUsagePeriodEndDate() DatabaseSqlNullTime`

GetUsagePeriodEndDate returns the UsagePeriodEndDate field if non-nil, zero value otherwise.

### GetUsagePeriodEndDateOk

`func (o *LibBillingAwsBillingEvent) GetUsagePeriodEndDateOk() (*DatabaseSqlNullTime, bool)`

GetUsagePeriodEndDateOk returns a tuple with the UsagePeriodEndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsagePeriodEndDate

`func (o *LibBillingAwsBillingEvent) SetUsagePeriodEndDate(v DatabaseSqlNullTime)`

SetUsagePeriodEndDate sets UsagePeriodEndDate field to given value.

### HasUsagePeriodEndDate

`func (o *LibBillingAwsBillingEvent) HasUsagePeriodEndDate() bool`

HasUsagePeriodEndDate returns a boolean if a field has been set.

### GetUsagePeriodStartDate

`func (o *LibBillingAwsBillingEvent) GetUsagePeriodStartDate() DatabaseSqlNullTime`

GetUsagePeriodStartDate returns the UsagePeriodStartDate field if non-nil, zero value otherwise.

### GetUsagePeriodStartDateOk

`func (o *LibBillingAwsBillingEvent) GetUsagePeriodStartDateOk() (*DatabaseSqlNullTime, bool)`

GetUsagePeriodStartDateOk returns a tuple with the UsagePeriodStartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsagePeriodStartDate

`func (o *LibBillingAwsBillingEvent) SetUsagePeriodStartDate(v DatabaseSqlNullTime)`

SetUsagePeriodStartDate sets UsagePeriodStartDate field to given value.

### HasUsagePeriodStartDate

`func (o *LibBillingAwsBillingEvent) HasUsagePeriodStartDate() bool`

HasUsagePeriodStartDate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


