# SugerDealDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClosingDateTime** | Pointer to **time.Time** |  | [optional] 
**CustomerBusinessProblem** | Pointer to **string** |  | [optional] 
**DealValueAmount** | Pointer to **float32** |  | [optional] 
**DealValueCurrency** | Pointer to **string** | DealValueCurrency is the ISO 4217 currency code (e.g., \&quot;USD\&quot;, \&quot;EUR\&quot;, \&quot;GBP\&quot;). | [optional] 
**DeliveryModel** | Pointer to **[]string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**TargetCloseDate** | Pointer to **time.Time** |  | [optional] 
**UseCase** | Pointer to **string** |  | [optional] 

## Methods

### NewSugerDealDetails

`func NewSugerDealDetails() *SugerDealDetails`

NewSugerDealDetails instantiates a new SugerDealDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSugerDealDetailsWithDefaults

`func NewSugerDealDetailsWithDefaults() *SugerDealDetails`

NewSugerDealDetailsWithDefaults instantiates a new SugerDealDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClosingDateTime

`func (o *SugerDealDetails) GetClosingDateTime() time.Time`

GetClosingDateTime returns the ClosingDateTime field if non-nil, zero value otherwise.

### GetClosingDateTimeOk

`func (o *SugerDealDetails) GetClosingDateTimeOk() (*time.Time, bool)`

GetClosingDateTimeOk returns a tuple with the ClosingDateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClosingDateTime

`func (o *SugerDealDetails) SetClosingDateTime(v time.Time)`

SetClosingDateTime sets ClosingDateTime field to given value.

### HasClosingDateTime

`func (o *SugerDealDetails) HasClosingDateTime() bool`

HasClosingDateTime returns a boolean if a field has been set.

### GetCustomerBusinessProblem

`func (o *SugerDealDetails) GetCustomerBusinessProblem() string`

GetCustomerBusinessProblem returns the CustomerBusinessProblem field if non-nil, zero value otherwise.

### GetCustomerBusinessProblemOk

`func (o *SugerDealDetails) GetCustomerBusinessProblemOk() (*string, bool)`

GetCustomerBusinessProblemOk returns a tuple with the CustomerBusinessProblem field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerBusinessProblem

`func (o *SugerDealDetails) SetCustomerBusinessProblem(v string)`

SetCustomerBusinessProblem sets CustomerBusinessProblem field to given value.

### HasCustomerBusinessProblem

`func (o *SugerDealDetails) HasCustomerBusinessProblem() bool`

HasCustomerBusinessProblem returns a boolean if a field has been set.

### GetDealValueAmount

`func (o *SugerDealDetails) GetDealValueAmount() float32`

GetDealValueAmount returns the DealValueAmount field if non-nil, zero value otherwise.

### GetDealValueAmountOk

`func (o *SugerDealDetails) GetDealValueAmountOk() (*float32, bool)`

GetDealValueAmountOk returns a tuple with the DealValueAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDealValueAmount

`func (o *SugerDealDetails) SetDealValueAmount(v float32)`

SetDealValueAmount sets DealValueAmount field to given value.

### HasDealValueAmount

`func (o *SugerDealDetails) HasDealValueAmount() bool`

HasDealValueAmount returns a boolean if a field has been set.

### GetDealValueCurrency

`func (o *SugerDealDetails) GetDealValueCurrency() string`

GetDealValueCurrency returns the DealValueCurrency field if non-nil, zero value otherwise.

### GetDealValueCurrencyOk

`func (o *SugerDealDetails) GetDealValueCurrencyOk() (*string, bool)`

GetDealValueCurrencyOk returns a tuple with the DealValueCurrency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDealValueCurrency

`func (o *SugerDealDetails) SetDealValueCurrency(v string)`

SetDealValueCurrency sets DealValueCurrency field to given value.

### HasDealValueCurrency

`func (o *SugerDealDetails) HasDealValueCurrency() bool`

HasDealValueCurrency returns a boolean if a field has been set.

### GetDeliveryModel

`func (o *SugerDealDetails) GetDeliveryModel() []string`

GetDeliveryModel returns the DeliveryModel field if non-nil, zero value otherwise.

### GetDeliveryModelOk

`func (o *SugerDealDetails) GetDeliveryModelOk() (*[]string, bool)`

GetDeliveryModelOk returns a tuple with the DeliveryModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeliveryModel

`func (o *SugerDealDetails) SetDeliveryModel(v []string)`

SetDeliveryModel sets DeliveryModel field to given value.

### HasDeliveryModel

`func (o *SugerDealDetails) HasDeliveryModel() bool`

HasDeliveryModel returns a boolean if a field has been set.

### GetName

`func (o *SugerDealDetails) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SugerDealDetails) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SugerDealDetails) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SugerDealDetails) HasName() bool`

HasName returns a boolean if a field has been set.

### GetTargetCloseDate

`func (o *SugerDealDetails) GetTargetCloseDate() time.Time`

GetTargetCloseDate returns the TargetCloseDate field if non-nil, zero value otherwise.

### GetTargetCloseDateOk

`func (o *SugerDealDetails) GetTargetCloseDateOk() (*time.Time, bool)`

GetTargetCloseDateOk returns a tuple with the TargetCloseDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetCloseDate

`func (o *SugerDealDetails) SetTargetCloseDate(v time.Time)`

SetTargetCloseDate sets TargetCloseDate field to given value.

### HasTargetCloseDate

`func (o *SugerDealDetails) HasTargetCloseDate() bool`

HasTargetCloseDate returns a boolean if a field has been set.

### GetUseCase

`func (o *SugerDealDetails) GetUseCase() string`

GetUseCase returns the UseCase field if non-nil, zero value otherwise.

### GetUseCaseOk

`func (o *SugerDealDetails) GetUseCaseOk() (*string, bool)`

GetUseCaseOk returns a tuple with the UseCase field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseCase

`func (o *SugerDealDetails) SetUseCase(v string)`

SetUseCase sets UseCase field to given value.

### HasUseCase

`func (o *SugerDealDetails) HasUseCase() bool`

HasUseCase returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


