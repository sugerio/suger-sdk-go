# NotificationLease

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClaimedAt** | Pointer to **time.Time** |  | [optional] 
**SentAt** | Pointer to **time.Time** |  | [optional] 

## Methods

### NewNotificationLease

`func NewNotificationLease() *NotificationLease`

NewNotificationLease instantiates a new NotificationLease object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNotificationLeaseWithDefaults

`func NewNotificationLeaseWithDefaults() *NotificationLease`

NewNotificationLeaseWithDefaults instantiates a new NotificationLease object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClaimedAt

`func (o *NotificationLease) GetClaimedAt() time.Time`

GetClaimedAt returns the ClaimedAt field if non-nil, zero value otherwise.

### GetClaimedAtOk

`func (o *NotificationLease) GetClaimedAtOk() (*time.Time, bool)`

GetClaimedAtOk returns a tuple with the ClaimedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimedAt

`func (o *NotificationLease) SetClaimedAt(v time.Time)`

SetClaimedAt sets ClaimedAt field to given value.

### HasClaimedAt

`func (o *NotificationLease) HasClaimedAt() bool`

HasClaimedAt returns a boolean if a field has been set.

### GetSentAt

`func (o *NotificationLease) GetSentAt() time.Time`

GetSentAt returns the SentAt field if non-nil, zero value otherwise.

### GetSentAtOk

`func (o *NotificationLease) GetSentAtOk() (*time.Time, bool)`

GetSentAtOk returns a tuple with the SentAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSentAt

`func (o *NotificationLease) SetSentAt(v time.Time)`

SetSentAt sets SentAt field to given value.

### HasSentAt

`func (o *NotificationLease) HasSentAt() bool`

HasSentAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


