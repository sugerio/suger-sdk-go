# EntitlementCancellationRequestInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AwsClientToken** | Pointer to **string** | AwsClientToken is the UUID client token for idempotency. | [optional] 
**AwsReasonCode** | Pointer to **string** | AwsReasonCode is the cancellation reason code from AWS SDK. | [optional] 
**AwsReasonDescription** | Pointer to **string** | AwsReasonDescription is the description of the cancellation reason. | [optional] 

## Methods

### NewEntitlementCancellationRequestInfo

`func NewEntitlementCancellationRequestInfo() *EntitlementCancellationRequestInfo`

NewEntitlementCancellationRequestInfo instantiates a new EntitlementCancellationRequestInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntitlementCancellationRequestInfoWithDefaults

`func NewEntitlementCancellationRequestInfoWithDefaults() *EntitlementCancellationRequestInfo`

NewEntitlementCancellationRequestInfoWithDefaults instantiates a new EntitlementCancellationRequestInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAwsClientToken

`func (o *EntitlementCancellationRequestInfo) GetAwsClientToken() string`

GetAwsClientToken returns the AwsClientToken field if non-nil, zero value otherwise.

### GetAwsClientTokenOk

`func (o *EntitlementCancellationRequestInfo) GetAwsClientTokenOk() (*string, bool)`

GetAwsClientTokenOk returns a tuple with the AwsClientToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsClientToken

`func (o *EntitlementCancellationRequestInfo) SetAwsClientToken(v string)`

SetAwsClientToken sets AwsClientToken field to given value.

### HasAwsClientToken

`func (o *EntitlementCancellationRequestInfo) HasAwsClientToken() bool`

HasAwsClientToken returns a boolean if a field has been set.

### GetAwsReasonCode

`func (o *EntitlementCancellationRequestInfo) GetAwsReasonCode() string`

GetAwsReasonCode returns the AwsReasonCode field if non-nil, zero value otherwise.

### GetAwsReasonCodeOk

`func (o *EntitlementCancellationRequestInfo) GetAwsReasonCodeOk() (*string, bool)`

GetAwsReasonCodeOk returns a tuple with the AwsReasonCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsReasonCode

`func (o *EntitlementCancellationRequestInfo) SetAwsReasonCode(v string)`

SetAwsReasonCode sets AwsReasonCode field to given value.

### HasAwsReasonCode

`func (o *EntitlementCancellationRequestInfo) HasAwsReasonCode() bool`

HasAwsReasonCode returns a boolean if a field has been set.

### GetAwsReasonDescription

`func (o *EntitlementCancellationRequestInfo) GetAwsReasonDescription() string`

GetAwsReasonDescription returns the AwsReasonDescription field if non-nil, zero value otherwise.

### GetAwsReasonDescriptionOk

`func (o *EntitlementCancellationRequestInfo) GetAwsReasonDescriptionOk() (*string, bool)`

GetAwsReasonDescriptionOk returns a tuple with the AwsReasonDescription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsReasonDescription

`func (o *EntitlementCancellationRequestInfo) SetAwsReasonDescription(v string)`

SetAwsReasonDescription sets AwsReasonDescription field to given value.

### HasAwsReasonDescription

`func (o *EntitlementCancellationRequestInfo) HasAwsReasonDescription() bool`

HasAwsReasonDescription returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


