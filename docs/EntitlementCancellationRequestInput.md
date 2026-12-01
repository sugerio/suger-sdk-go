# EntitlementCancellationRequestInput

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | Description is the description of the cancellation reason. | [optional] 
**ReasonCode** | Pointer to **string** | ReasonCode is the cancellation reason code from AWS SDK. | [optional] 

## Methods

### NewEntitlementCancellationRequestInput

`func NewEntitlementCancellationRequestInput() *EntitlementCancellationRequestInput`

NewEntitlementCancellationRequestInput instantiates a new EntitlementCancellationRequestInput object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntitlementCancellationRequestInputWithDefaults

`func NewEntitlementCancellationRequestInputWithDefaults() *EntitlementCancellationRequestInput`

NewEntitlementCancellationRequestInputWithDefaults instantiates a new EntitlementCancellationRequestInput object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *EntitlementCancellationRequestInput) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *EntitlementCancellationRequestInput) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *EntitlementCancellationRequestInput) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *EntitlementCancellationRequestInput) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetReasonCode

`func (o *EntitlementCancellationRequestInput) GetReasonCode() string`

GetReasonCode returns the ReasonCode field if non-nil, zero value otherwise.

### GetReasonCodeOk

`func (o *EntitlementCancellationRequestInput) GetReasonCodeOk() (*string, bool)`

GetReasonCodeOk returns a tuple with the ReasonCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReasonCode

`func (o *EntitlementCancellationRequestInput) SetReasonCode(v string)`

SetReasonCode sets ReasonCode field to given value.

### HasReasonCode

`func (o *EntitlementCancellationRequestInput) HasReasonCode() bool`

HasReasonCode returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


