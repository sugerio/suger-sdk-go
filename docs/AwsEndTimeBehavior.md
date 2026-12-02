# AwsEndTimeBehavior

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ReasonCode** | Pointer to **string** | e.g. PROPOSER_RENEW_OPTED_OUT | ACCEPTOR_RENEW_OPTED_OUT | NO_RENEWAL_TERM | RENEWAL_LIMIT_EXHAUSTED | [optional] 
**RenewalSummary** | Pointer to [**AwsRenewalSummary**](AwsRenewalSummary.md) |  | [optional] 
**Type** | Pointer to **string** | \&quot;RENEW\&quot; | \&quot;REPLACE\&quot; | \&quot;EXPIRE\&quot; | [optional] 

## Methods

### NewAwsEndTimeBehavior

`func NewAwsEndTimeBehavior() *AwsEndTimeBehavior`

NewAwsEndTimeBehavior instantiates a new AwsEndTimeBehavior object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsEndTimeBehaviorWithDefaults

`func NewAwsEndTimeBehaviorWithDefaults() *AwsEndTimeBehavior`

NewAwsEndTimeBehaviorWithDefaults instantiates a new AwsEndTimeBehavior object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetReasonCode

`func (o *AwsEndTimeBehavior) GetReasonCode() string`

GetReasonCode returns the ReasonCode field if non-nil, zero value otherwise.

### GetReasonCodeOk

`func (o *AwsEndTimeBehavior) GetReasonCodeOk() (*string, bool)`

GetReasonCodeOk returns a tuple with the ReasonCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReasonCode

`func (o *AwsEndTimeBehavior) SetReasonCode(v string)`

SetReasonCode sets ReasonCode field to given value.

### HasReasonCode

`func (o *AwsEndTimeBehavior) HasReasonCode() bool`

HasReasonCode returns a boolean if a field has been set.

### GetRenewalSummary

`func (o *AwsEndTimeBehavior) GetRenewalSummary() AwsRenewalSummary`

GetRenewalSummary returns the RenewalSummary field if non-nil, zero value otherwise.

### GetRenewalSummaryOk

`func (o *AwsEndTimeBehavior) GetRenewalSummaryOk() (*AwsRenewalSummary, bool)`

GetRenewalSummaryOk returns a tuple with the RenewalSummary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRenewalSummary

`func (o *AwsEndTimeBehavior) SetRenewalSummary(v AwsRenewalSummary)`

SetRenewalSummary sets RenewalSummary field to given value.

### HasRenewalSummary

`func (o *AwsEndTimeBehavior) HasRenewalSummary() bool`

HasRenewalSummary returns a boolean if a field has been set.

### GetType

`func (o *AwsEndTimeBehavior) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AwsEndTimeBehavior) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AwsEndTimeBehavior) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *AwsEndTimeBehavior) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


