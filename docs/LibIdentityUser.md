# LibIdentityUser

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreationTime** | Pointer to **string** |  | [optional] 
**Email** | Pointer to **string** |  | [optional] 
**FirstName** | Pointer to **string** |  | [optional] 
**Id** | Pointer to **string** |  | [optional] 
**LastLoginTime** | Pointer to **string** | ISO-8601 timestamp of the user&#39;s most recent authenticated request, or null if the user has never authenticated since the column was introduced. Throttled to one write per 5 minutes per user, so it tracks session starts rather than individual API calls. | [optional] 
**LastName** | Pointer to **string** |  | [optional] 
**LastUpdateTime** | Pointer to **string** |  | [optional] 

## Methods

### NewLibIdentityUser

`func NewLibIdentityUser() *LibIdentityUser`

NewLibIdentityUser instantiates a new LibIdentityUser object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLibIdentityUserWithDefaults

`func NewLibIdentityUserWithDefaults() *LibIdentityUser`

NewLibIdentityUserWithDefaults instantiates a new LibIdentityUser object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreationTime

`func (o *LibIdentityUser) GetCreationTime() string`

GetCreationTime returns the CreationTime field if non-nil, zero value otherwise.

### GetCreationTimeOk

`func (o *LibIdentityUser) GetCreationTimeOk() (*string, bool)`

GetCreationTimeOk returns a tuple with the CreationTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationTime

`func (o *LibIdentityUser) SetCreationTime(v string)`

SetCreationTime sets CreationTime field to given value.

### HasCreationTime

`func (o *LibIdentityUser) HasCreationTime() bool`

HasCreationTime returns a boolean if a field has been set.

### GetEmail

`func (o *LibIdentityUser) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *LibIdentityUser) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *LibIdentityUser) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *LibIdentityUser) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetFirstName

`func (o *LibIdentityUser) GetFirstName() string`

GetFirstName returns the FirstName field if non-nil, zero value otherwise.

### GetFirstNameOk

`func (o *LibIdentityUser) GetFirstNameOk() (*string, bool)`

GetFirstNameOk returns a tuple with the FirstName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstName

`func (o *LibIdentityUser) SetFirstName(v string)`

SetFirstName sets FirstName field to given value.

### HasFirstName

`func (o *LibIdentityUser) HasFirstName() bool`

HasFirstName returns a boolean if a field has been set.

### GetId

`func (o *LibIdentityUser) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *LibIdentityUser) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *LibIdentityUser) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *LibIdentityUser) HasId() bool`

HasId returns a boolean if a field has been set.

### GetLastLoginTime

`func (o *LibIdentityUser) GetLastLoginTime() string`

GetLastLoginTime returns the LastLoginTime field if non-nil, zero value otherwise.

### GetLastLoginTimeOk

`func (o *LibIdentityUser) GetLastLoginTimeOk() (*string, bool)`

GetLastLoginTimeOk returns a tuple with the LastLoginTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastLoginTime

`func (o *LibIdentityUser) SetLastLoginTime(v string)`

SetLastLoginTime sets LastLoginTime field to given value.

### HasLastLoginTime

`func (o *LibIdentityUser) HasLastLoginTime() bool`

HasLastLoginTime returns a boolean if a field has been set.

### GetLastName

`func (o *LibIdentityUser) GetLastName() string`

GetLastName returns the LastName field if non-nil, zero value otherwise.

### GetLastNameOk

`func (o *LibIdentityUser) GetLastNameOk() (*string, bool)`

GetLastNameOk returns a tuple with the LastName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastName

`func (o *LibIdentityUser) SetLastName(v string)`

SetLastName sets LastName field to given value.

### HasLastName

`func (o *LibIdentityUser) HasLastName() bool`

HasLastName returns a boolean if a field has been set.

### GetLastUpdateTime

`func (o *LibIdentityUser) GetLastUpdateTime() string`

GetLastUpdateTime returns the LastUpdateTime field if non-nil, zero value otherwise.

### GetLastUpdateTimeOk

`func (o *LibIdentityUser) GetLastUpdateTimeOk() (*string, bool)`

GetLastUpdateTimeOk returns a tuple with the LastUpdateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdateTime

`func (o *LibIdentityUser) SetLastUpdateTime(v string)`

SetLastUpdateTime sets LastUpdateTime field to given value.

### HasLastUpdateTime

`func (o *LibIdentityUser) HasLastUpdateTime() bool`

HasLastUpdateTime returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


