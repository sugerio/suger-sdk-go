# OnboardingCheck

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Blocking** | Pointer to **bool** | Blocking checks gate the readiness step; non-blocking rows are recommendations or informational. | [optional] 
**IntegrationId** | Pointer to **string** | The marketplace integration this row belongs to (multi-integration orgs). | [optional] 
**Key** | Pointer to [**OnboardingCheckKey**](OnboardingCheckKey.md) | Which check this row represents. | [optional] 
**Reason** | Pointer to **string** | Machine-readable reason when not green (e.g. DATA_FEED_NOT_ENROLLED). | [optional] 
**State** | Pointer to [**OnboardingCheckState**](OnboardingCheckState.md) | green, pending (first sync in progress — not a failure), red, or unknown. | [optional] 

## Methods

### NewOnboardingCheck

`func NewOnboardingCheck() *OnboardingCheck`

NewOnboardingCheck instantiates a new OnboardingCheck object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOnboardingCheckWithDefaults

`func NewOnboardingCheckWithDefaults() *OnboardingCheck`

NewOnboardingCheckWithDefaults instantiates a new OnboardingCheck object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBlocking

`func (o *OnboardingCheck) GetBlocking() bool`

GetBlocking returns the Blocking field if non-nil, zero value otherwise.

### GetBlockingOk

`func (o *OnboardingCheck) GetBlockingOk() (*bool, bool)`

GetBlockingOk returns a tuple with the Blocking field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlocking

`func (o *OnboardingCheck) SetBlocking(v bool)`

SetBlocking sets Blocking field to given value.

### HasBlocking

`func (o *OnboardingCheck) HasBlocking() bool`

HasBlocking returns a boolean if a field has been set.

### GetIntegrationId

`func (o *OnboardingCheck) GetIntegrationId() string`

GetIntegrationId returns the IntegrationId field if non-nil, zero value otherwise.

### GetIntegrationIdOk

`func (o *OnboardingCheck) GetIntegrationIdOk() (*string, bool)`

GetIntegrationIdOk returns a tuple with the IntegrationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrationId

`func (o *OnboardingCheck) SetIntegrationId(v string)`

SetIntegrationId sets IntegrationId field to given value.

### HasIntegrationId

`func (o *OnboardingCheck) HasIntegrationId() bool`

HasIntegrationId returns a boolean if a field has been set.

### GetKey

`func (o *OnboardingCheck) GetKey() OnboardingCheckKey`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *OnboardingCheck) GetKeyOk() (*OnboardingCheckKey, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *OnboardingCheck) SetKey(v OnboardingCheckKey)`

SetKey sets Key field to given value.

### HasKey

`func (o *OnboardingCheck) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetReason

`func (o *OnboardingCheck) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *OnboardingCheck) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *OnboardingCheck) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *OnboardingCheck) HasReason() bool`

HasReason returns a boolean if a field has been set.

### GetState

`func (o *OnboardingCheck) GetState() OnboardingCheckState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *OnboardingCheck) GetStateOk() (*OnboardingCheckState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *OnboardingCheck) SetState(v OnboardingCheckState)`

SetState sets State field to given value.

### HasState

`func (o *OnboardingCheck) HasState() bool`

HasState returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


