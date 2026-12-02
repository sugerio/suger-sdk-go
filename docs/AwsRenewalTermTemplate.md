# AwsRenewalTermTemplate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PaymentSchedule** | Pointer to [**[]AwsRenewalScheduleEntry**](AwsRenewalScheduleEntry.md) |  | [optional] 
**Type** | Pointer to **string** | \&quot;PaymentScheduleTermTemplate\&quot; | [optional] 

## Methods

### NewAwsRenewalTermTemplate

`func NewAwsRenewalTermTemplate() *AwsRenewalTermTemplate`

NewAwsRenewalTermTemplate instantiates a new AwsRenewalTermTemplate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsRenewalTermTemplateWithDefaults

`func NewAwsRenewalTermTemplateWithDefaults() *AwsRenewalTermTemplate`

NewAwsRenewalTermTemplateWithDefaults instantiates a new AwsRenewalTermTemplate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPaymentSchedule

`func (o *AwsRenewalTermTemplate) GetPaymentSchedule() []AwsRenewalScheduleEntry`

GetPaymentSchedule returns the PaymentSchedule field if non-nil, zero value otherwise.

### GetPaymentScheduleOk

`func (o *AwsRenewalTermTemplate) GetPaymentScheduleOk() (*[]AwsRenewalScheduleEntry, bool)`

GetPaymentScheduleOk returns a tuple with the PaymentSchedule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentSchedule

`func (o *AwsRenewalTermTemplate) SetPaymentSchedule(v []AwsRenewalScheduleEntry)`

SetPaymentSchedule sets PaymentSchedule field to given value.

### HasPaymentSchedule

`func (o *AwsRenewalTermTemplate) HasPaymentSchedule() bool`

HasPaymentSchedule returns a boolean if a field has been set.

### GetType

`func (o *AwsRenewalTermTemplate) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AwsRenewalTermTemplate) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AwsRenewalTermTemplate) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *AwsRenewalTermTemplate) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


