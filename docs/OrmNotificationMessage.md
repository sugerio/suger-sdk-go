# OrmNotificationMessage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreationTime** | Pointer to **time.Time** | CreationTime holds the value of the \&quot;creation_time\&quot; field. | [optional] 
**Id** | Pointer to **string** | ID of the ent. | [optional] 
**Info** | Pointer to [**NotificationMessageInfo**](NotificationMessageInfo.md) | Info holds the value of the \&quot;info\&quot; field. | [optional] 
**OrganizationID** | Pointer to **string** | OrganizationID holds the value of the \&quot;organization_id\&quot; field. | [optional] 
**Recipient** | Pointer to **string** | supports multiple recipients as a comma-separated string | [optional] 
**Type** | Pointer to [**NotificationmessageType**](NotificationmessageType.md) | Type holds the value of the \&quot;type\&quot; field. | [optional] 

## Methods

### NewOrmNotificationMessage

`func NewOrmNotificationMessage() *OrmNotificationMessage`

NewOrmNotificationMessage instantiates a new OrmNotificationMessage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrmNotificationMessageWithDefaults

`func NewOrmNotificationMessageWithDefaults() *OrmNotificationMessage`

NewOrmNotificationMessageWithDefaults instantiates a new OrmNotificationMessage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreationTime

`func (o *OrmNotificationMessage) GetCreationTime() time.Time`

GetCreationTime returns the CreationTime field if non-nil, zero value otherwise.

### GetCreationTimeOk

`func (o *OrmNotificationMessage) GetCreationTimeOk() (*time.Time, bool)`

GetCreationTimeOk returns a tuple with the CreationTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationTime

`func (o *OrmNotificationMessage) SetCreationTime(v time.Time)`

SetCreationTime sets CreationTime field to given value.

### HasCreationTime

`func (o *OrmNotificationMessage) HasCreationTime() bool`

HasCreationTime returns a boolean if a field has been set.

### GetId

`func (o *OrmNotificationMessage) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OrmNotificationMessage) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OrmNotificationMessage) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OrmNotificationMessage) HasId() bool`

HasId returns a boolean if a field has been set.

### GetInfo

`func (o *OrmNotificationMessage) GetInfo() NotificationMessageInfo`

GetInfo returns the Info field if non-nil, zero value otherwise.

### GetInfoOk

`func (o *OrmNotificationMessage) GetInfoOk() (*NotificationMessageInfo, bool)`

GetInfoOk returns a tuple with the Info field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfo

`func (o *OrmNotificationMessage) SetInfo(v NotificationMessageInfo)`

SetInfo sets Info field to given value.

### HasInfo

`func (o *OrmNotificationMessage) HasInfo() bool`

HasInfo returns a boolean if a field has been set.

### GetOrganizationID

`func (o *OrmNotificationMessage) GetOrganizationID() string`

GetOrganizationID returns the OrganizationID field if non-nil, zero value otherwise.

### GetOrganizationIDOk

`func (o *OrmNotificationMessage) GetOrganizationIDOk() (*string, bool)`

GetOrganizationIDOk returns a tuple with the OrganizationID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationID

`func (o *OrmNotificationMessage) SetOrganizationID(v string)`

SetOrganizationID sets OrganizationID field to given value.

### HasOrganizationID

`func (o *OrmNotificationMessage) HasOrganizationID() bool`

HasOrganizationID returns a boolean if a field has been set.

### GetRecipient

`func (o *OrmNotificationMessage) GetRecipient() string`

GetRecipient returns the Recipient field if non-nil, zero value otherwise.

### GetRecipientOk

`func (o *OrmNotificationMessage) GetRecipientOk() (*string, bool)`

GetRecipientOk returns a tuple with the Recipient field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecipient

`func (o *OrmNotificationMessage) SetRecipient(v string)`

SetRecipient sets Recipient field to given value.

### HasRecipient

`func (o *OrmNotificationMessage) HasRecipient() bool`

HasRecipient returns a boolean if a field has been set.

### GetType

`func (o *OrmNotificationMessage) GetType() NotificationmessageType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OrmNotificationMessage) GetTypeOk() (*NotificationmessageType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OrmNotificationMessage) SetType(v NotificationmessageType)`

SetType sets Type field to given value.

### HasType

`func (o *OrmNotificationMessage) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


