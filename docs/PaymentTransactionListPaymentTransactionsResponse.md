# PaymentTransactionListPaymentTransactionsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Limit** | Pointer to **int32** |  | [optional] 
**Offset** | Pointer to **int32** |  | [optional] 
**Total** | Pointer to **int32** |  | [optional] 
**Transactions** | Pointer to [**[]BillingPaymentTransaction**](BillingPaymentTransaction.md) |  | [optional] 

## Methods

### NewPaymentTransactionListPaymentTransactionsResponse

`func NewPaymentTransactionListPaymentTransactionsResponse() *PaymentTransactionListPaymentTransactionsResponse`

NewPaymentTransactionListPaymentTransactionsResponse instantiates a new PaymentTransactionListPaymentTransactionsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPaymentTransactionListPaymentTransactionsResponseWithDefaults

`func NewPaymentTransactionListPaymentTransactionsResponseWithDefaults() *PaymentTransactionListPaymentTransactionsResponse`

NewPaymentTransactionListPaymentTransactionsResponseWithDefaults instantiates a new PaymentTransactionListPaymentTransactionsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLimit

`func (o *PaymentTransactionListPaymentTransactionsResponse) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *PaymentTransactionListPaymentTransactionsResponse) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *PaymentTransactionListPaymentTransactionsResponse) SetLimit(v int32)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *PaymentTransactionListPaymentTransactionsResponse) HasLimit() bool`

HasLimit returns a boolean if a field has been set.

### GetOffset

`func (o *PaymentTransactionListPaymentTransactionsResponse) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *PaymentTransactionListPaymentTransactionsResponse) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *PaymentTransactionListPaymentTransactionsResponse) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *PaymentTransactionListPaymentTransactionsResponse) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetTotal

`func (o *PaymentTransactionListPaymentTransactionsResponse) GetTotal() int32`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *PaymentTransactionListPaymentTransactionsResponse) GetTotalOk() (*int32, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *PaymentTransactionListPaymentTransactionsResponse) SetTotal(v int32)`

SetTotal sets Total field to given value.

### HasTotal

`func (o *PaymentTransactionListPaymentTransactionsResponse) HasTotal() bool`

HasTotal returns a boolean if a field has been set.

### GetTransactions

`func (o *PaymentTransactionListPaymentTransactionsResponse) GetTransactions() []BillingPaymentTransaction`

GetTransactions returns the Transactions field if non-nil, zero value otherwise.

### GetTransactionsOk

`func (o *PaymentTransactionListPaymentTransactionsResponse) GetTransactionsOk() (*[]BillingPaymentTransaction, bool)`

GetTransactionsOk returns a tuple with the Transactions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactions

`func (o *PaymentTransactionListPaymentTransactionsResponse) SetTransactions(v []BillingPaymentTransaction)`

SetTransactions sets Transactions field to given value.

### HasTransactions

`func (o *PaymentTransactionListPaymentTransactionsResponse) HasTransactions() bool`

HasTransactions returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


