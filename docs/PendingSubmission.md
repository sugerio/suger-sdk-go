# PendingSubmission

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | Pointer to **time.Time** | CreatedAt is when the submission was created, if known. | [optional] 
**Env** | Pointer to **string** | Env is the environment the in-flight submission targets (\&quot;preview\&quot; | \&quot;live\&quot;). | [optional] 
**Exists** | Pointer to **bool** | Exists is true when there is an in-review or staged-but-not-live update. | [optional] 
**Result** | Pointer to **string** | Result of the submission (\&quot;pending\&quot; | \&quot;succeeded\&quot; | \&quot;failed\&quot;). | [optional] 
**Status** | Pointer to **string** | Status of the submission (\&quot;notStarted\&quot; | \&quot;running\&quot; | \&quot;completed\&quot;). | [optional] 
**SubmissionId** | Pointer to **string** | SubmissionId is the partner submission identifier. | [optional] 

## Methods

### NewPendingSubmission

`func NewPendingSubmission() *PendingSubmission`

NewPendingSubmission instantiates a new PendingSubmission object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPendingSubmissionWithDefaults

`func NewPendingSubmissionWithDefaults() *PendingSubmission`

NewPendingSubmissionWithDefaults instantiates a new PendingSubmission object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *PendingSubmission) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *PendingSubmission) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *PendingSubmission) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *PendingSubmission) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetEnv

`func (o *PendingSubmission) GetEnv() string`

GetEnv returns the Env field if non-nil, zero value otherwise.

### GetEnvOk

`func (o *PendingSubmission) GetEnvOk() (*string, bool)`

GetEnvOk returns a tuple with the Env field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnv

`func (o *PendingSubmission) SetEnv(v string)`

SetEnv sets Env field to given value.

### HasEnv

`func (o *PendingSubmission) HasEnv() bool`

HasEnv returns a boolean if a field has been set.

### GetExists

`func (o *PendingSubmission) GetExists() bool`

GetExists returns the Exists field if non-nil, zero value otherwise.

### GetExistsOk

`func (o *PendingSubmission) GetExistsOk() (*bool, bool)`

GetExistsOk returns a tuple with the Exists field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExists

`func (o *PendingSubmission) SetExists(v bool)`

SetExists sets Exists field to given value.

### HasExists

`func (o *PendingSubmission) HasExists() bool`

HasExists returns a boolean if a field has been set.

### GetResult

`func (o *PendingSubmission) GetResult() string`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *PendingSubmission) GetResultOk() (*string, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *PendingSubmission) SetResult(v string)`

SetResult sets Result field to given value.

### HasResult

`func (o *PendingSubmission) HasResult() bool`

HasResult returns a boolean if a field has been set.

### GetStatus

`func (o *PendingSubmission) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *PendingSubmission) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *PendingSubmission) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *PendingSubmission) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetSubmissionId

`func (o *PendingSubmission) GetSubmissionId() string`

GetSubmissionId returns the SubmissionId field if non-nil, zero value otherwise.

### GetSubmissionIdOk

`func (o *PendingSubmission) GetSubmissionIdOk() (*string, bool)`

GetSubmissionIdOk returns a tuple with the SubmissionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmissionId

`func (o *PendingSubmission) SetSubmissionId(v string)`

SetSubmissionId sets SubmissionId field to given value.

### HasSubmissionId

`func (o *PendingSubmission) HasSubmissionId() bool`

HasSubmissionId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


