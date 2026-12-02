# OrmIdentityContact

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CompanyContactId** | Pointer to **string** | CompanyContactID holds the value of the \&quot;company_contact_id\&quot; field. | [optional] 
**CreationTime** | Pointer to **time.Time** | CreationTime holds the value of the \&quot;creation_time\&quot; field. | [optional] 
**EmailAddress** | Pointer to **string** | EmailAddress holds the value of the \&quot;email_address\&quot; field. | [optional] 
**Id** | Pointer to **string** | ID of the ent. | [optional] 
**Info** | Pointer to [**IdentityConctactInfo**](IdentityConctactInfo.md) | Info holds the value of the \&quot;info\&quot; field. | [optional] 
**LastUpdateTime** | Pointer to **time.Time** | LastUpdateTime holds the value of the \&quot;last_update_time\&quot; field. | [optional] 
**Name** | Pointer to **string** | Name holds the value of the \&quot;name\&quot; field. | [optional] 
**OrganizationID** | Pointer to **string** | OrganizationID holds the value of the \&quot;organization_id\&quot; field. | [optional] 
**Tags** | Pointer to **[]string** | Tags holds the value of the \&quot;tags\&quot; field. | [optional] 

## Methods

### NewOrmIdentityContact

`func NewOrmIdentityContact() *OrmIdentityContact`

NewOrmIdentityContact instantiates a new OrmIdentityContact object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrmIdentityContactWithDefaults

`func NewOrmIdentityContactWithDefaults() *OrmIdentityContact`

NewOrmIdentityContactWithDefaults instantiates a new OrmIdentityContact object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompanyContactId

`func (o *OrmIdentityContact) GetCompanyContactId() string`

GetCompanyContactId returns the CompanyContactId field if non-nil, zero value otherwise.

### GetCompanyContactIdOk

`func (o *OrmIdentityContact) GetCompanyContactIdOk() (*string, bool)`

GetCompanyContactIdOk returns a tuple with the CompanyContactId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanyContactId

`func (o *OrmIdentityContact) SetCompanyContactId(v string)`

SetCompanyContactId sets CompanyContactId field to given value.

### HasCompanyContactId

`func (o *OrmIdentityContact) HasCompanyContactId() bool`

HasCompanyContactId returns a boolean if a field has been set.

### GetCreationTime

`func (o *OrmIdentityContact) GetCreationTime() time.Time`

GetCreationTime returns the CreationTime field if non-nil, zero value otherwise.

### GetCreationTimeOk

`func (o *OrmIdentityContact) GetCreationTimeOk() (*time.Time, bool)`

GetCreationTimeOk returns a tuple with the CreationTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationTime

`func (o *OrmIdentityContact) SetCreationTime(v time.Time)`

SetCreationTime sets CreationTime field to given value.

### HasCreationTime

`func (o *OrmIdentityContact) HasCreationTime() bool`

HasCreationTime returns a boolean if a field has been set.

### GetEmailAddress

`func (o *OrmIdentityContact) GetEmailAddress() string`

GetEmailAddress returns the EmailAddress field if non-nil, zero value otherwise.

### GetEmailAddressOk

`func (o *OrmIdentityContact) GetEmailAddressOk() (*string, bool)`

GetEmailAddressOk returns a tuple with the EmailAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailAddress

`func (o *OrmIdentityContact) SetEmailAddress(v string)`

SetEmailAddress sets EmailAddress field to given value.

### HasEmailAddress

`func (o *OrmIdentityContact) HasEmailAddress() bool`

HasEmailAddress returns a boolean if a field has been set.

### GetId

`func (o *OrmIdentityContact) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OrmIdentityContact) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OrmIdentityContact) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OrmIdentityContact) HasId() bool`

HasId returns a boolean if a field has been set.

### GetInfo

`func (o *OrmIdentityContact) GetInfo() IdentityConctactInfo`

GetInfo returns the Info field if non-nil, zero value otherwise.

### GetInfoOk

`func (o *OrmIdentityContact) GetInfoOk() (*IdentityConctactInfo, bool)`

GetInfoOk returns a tuple with the Info field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfo

`func (o *OrmIdentityContact) SetInfo(v IdentityConctactInfo)`

SetInfo sets Info field to given value.

### HasInfo

`func (o *OrmIdentityContact) HasInfo() bool`

HasInfo returns a boolean if a field has been set.

### GetLastUpdateTime

`func (o *OrmIdentityContact) GetLastUpdateTime() time.Time`

GetLastUpdateTime returns the LastUpdateTime field if non-nil, zero value otherwise.

### GetLastUpdateTimeOk

`func (o *OrmIdentityContact) GetLastUpdateTimeOk() (*time.Time, bool)`

GetLastUpdateTimeOk returns a tuple with the LastUpdateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdateTime

`func (o *OrmIdentityContact) SetLastUpdateTime(v time.Time)`

SetLastUpdateTime sets LastUpdateTime field to given value.

### HasLastUpdateTime

`func (o *OrmIdentityContact) HasLastUpdateTime() bool`

HasLastUpdateTime returns a boolean if a field has been set.

### GetName

`func (o *OrmIdentityContact) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OrmIdentityContact) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OrmIdentityContact) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *OrmIdentityContact) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOrganizationID

`func (o *OrmIdentityContact) GetOrganizationID() string`

GetOrganizationID returns the OrganizationID field if non-nil, zero value otherwise.

### GetOrganizationIDOk

`func (o *OrmIdentityContact) GetOrganizationIDOk() (*string, bool)`

GetOrganizationIDOk returns a tuple with the OrganizationID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationID

`func (o *OrmIdentityContact) SetOrganizationID(v string)`

SetOrganizationID sets OrganizationID field to given value.

### HasOrganizationID

`func (o *OrmIdentityContact) HasOrganizationID() bool`

HasOrganizationID returns a boolean if a field has been set.

### GetTags

`func (o *OrmIdentityContact) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *OrmIdentityContact) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *OrmIdentityContact) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *OrmIdentityContact) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


