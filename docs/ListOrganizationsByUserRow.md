# ListOrganizationsByUserRow

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AllowedAuthMethods** | Pointer to **[]string** |  | [optional] 
**AuthID** | Pointer to **string** |  | [optional] 
**CreatedBy** | Pointer to **string** |  | [optional] 
**CreationTime** | Pointer to **time.Time** |  | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**EmailDomain** | Pointer to **string** |  | [optional] 
**Environment** | Pointer to [**OrganizationEnvironment**](OrganizationEnvironment.md) |  | [optional] 
**ExpireAt** | Pointer to **time.Time** | nullable | [optional] 
**Id** | Pointer to **string** |  | [optional] 
**Info** | Pointer to [**OrganizationInfo**](OrganizationInfo.md) |  | [optional] 
**JoinOrganizationTime** | Pointer to **time.Time** |  | [optional] 
**LastUpdateTime** | Pointer to **time.Time** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**Status** | Pointer to **string** |  | [optional] 
**Type** | Pointer to [**OrganizationType**](OrganizationType.md) |  | [optional] 
**UserEmail** | Pointer to **string** |  | [optional] 
**UserID** | Pointer to **string** |  | [optional] 
**UserName** | Pointer to **string** | The following fields are not included in the DB schema. | [optional] 
**UserRole** | Pointer to **string** |  | [optional] 
**Website** | Pointer to **string** |  | [optional] 

## Methods

### NewListOrganizationsByUserRow

`func NewListOrganizationsByUserRow() *ListOrganizationsByUserRow`

NewListOrganizationsByUserRow instantiates a new ListOrganizationsByUserRow object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListOrganizationsByUserRowWithDefaults

`func NewListOrganizationsByUserRowWithDefaults() *ListOrganizationsByUserRow`

NewListOrganizationsByUserRowWithDefaults instantiates a new ListOrganizationsByUserRow object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAllowedAuthMethods

`func (o *ListOrganizationsByUserRow) GetAllowedAuthMethods() []string`

GetAllowedAuthMethods returns the AllowedAuthMethods field if non-nil, zero value otherwise.

### GetAllowedAuthMethodsOk

`func (o *ListOrganizationsByUserRow) GetAllowedAuthMethodsOk() (*[]string, bool)`

GetAllowedAuthMethodsOk returns a tuple with the AllowedAuthMethods field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowedAuthMethods

`func (o *ListOrganizationsByUserRow) SetAllowedAuthMethods(v []string)`

SetAllowedAuthMethods sets AllowedAuthMethods field to given value.

### HasAllowedAuthMethods

`func (o *ListOrganizationsByUserRow) HasAllowedAuthMethods() bool`

HasAllowedAuthMethods returns a boolean if a field has been set.

### GetAuthID

`func (o *ListOrganizationsByUserRow) GetAuthID() string`

GetAuthID returns the AuthID field if non-nil, zero value otherwise.

### GetAuthIDOk

`func (o *ListOrganizationsByUserRow) GetAuthIDOk() (*string, bool)`

GetAuthIDOk returns a tuple with the AuthID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthID

`func (o *ListOrganizationsByUserRow) SetAuthID(v string)`

SetAuthID sets AuthID field to given value.

### HasAuthID

`func (o *ListOrganizationsByUserRow) HasAuthID() bool`

HasAuthID returns a boolean if a field has been set.

### GetCreatedBy

`func (o *ListOrganizationsByUserRow) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *ListOrganizationsByUserRow) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *ListOrganizationsByUserRow) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *ListOrganizationsByUserRow) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### GetCreationTime

`func (o *ListOrganizationsByUserRow) GetCreationTime() time.Time`

GetCreationTime returns the CreationTime field if non-nil, zero value otherwise.

### GetCreationTimeOk

`func (o *ListOrganizationsByUserRow) GetCreationTimeOk() (*time.Time, bool)`

GetCreationTimeOk returns a tuple with the CreationTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationTime

`func (o *ListOrganizationsByUserRow) SetCreationTime(v time.Time)`

SetCreationTime sets CreationTime field to given value.

### HasCreationTime

`func (o *ListOrganizationsByUserRow) HasCreationTime() bool`

HasCreationTime returns a boolean if a field has been set.

### GetDescription

`func (o *ListOrganizationsByUserRow) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ListOrganizationsByUserRow) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ListOrganizationsByUserRow) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *ListOrganizationsByUserRow) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetEmailDomain

`func (o *ListOrganizationsByUserRow) GetEmailDomain() string`

GetEmailDomain returns the EmailDomain field if non-nil, zero value otherwise.

### GetEmailDomainOk

`func (o *ListOrganizationsByUserRow) GetEmailDomainOk() (*string, bool)`

GetEmailDomainOk returns a tuple with the EmailDomain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailDomain

`func (o *ListOrganizationsByUserRow) SetEmailDomain(v string)`

SetEmailDomain sets EmailDomain field to given value.

### HasEmailDomain

`func (o *ListOrganizationsByUserRow) HasEmailDomain() bool`

HasEmailDomain returns a boolean if a field has been set.

### GetEnvironment

`func (o *ListOrganizationsByUserRow) GetEnvironment() OrganizationEnvironment`

GetEnvironment returns the Environment field if non-nil, zero value otherwise.

### GetEnvironmentOk

`func (o *ListOrganizationsByUserRow) GetEnvironmentOk() (*OrganizationEnvironment, bool)`

GetEnvironmentOk returns a tuple with the Environment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnvironment

`func (o *ListOrganizationsByUserRow) SetEnvironment(v OrganizationEnvironment)`

SetEnvironment sets Environment field to given value.

### HasEnvironment

`func (o *ListOrganizationsByUserRow) HasEnvironment() bool`

HasEnvironment returns a boolean if a field has been set.

### GetExpireAt

`func (o *ListOrganizationsByUserRow) GetExpireAt() time.Time`

GetExpireAt returns the ExpireAt field if non-nil, zero value otherwise.

### GetExpireAtOk

`func (o *ListOrganizationsByUserRow) GetExpireAtOk() (*time.Time, bool)`

GetExpireAtOk returns a tuple with the ExpireAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireAt

`func (o *ListOrganizationsByUserRow) SetExpireAt(v time.Time)`

SetExpireAt sets ExpireAt field to given value.

### HasExpireAt

`func (o *ListOrganizationsByUserRow) HasExpireAt() bool`

HasExpireAt returns a boolean if a field has been set.

### GetId

`func (o *ListOrganizationsByUserRow) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ListOrganizationsByUserRow) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ListOrganizationsByUserRow) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ListOrganizationsByUserRow) HasId() bool`

HasId returns a boolean if a field has been set.

### GetInfo

`func (o *ListOrganizationsByUserRow) GetInfo() OrganizationInfo`

GetInfo returns the Info field if non-nil, zero value otherwise.

### GetInfoOk

`func (o *ListOrganizationsByUserRow) GetInfoOk() (*OrganizationInfo, bool)`

GetInfoOk returns a tuple with the Info field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfo

`func (o *ListOrganizationsByUserRow) SetInfo(v OrganizationInfo)`

SetInfo sets Info field to given value.

### HasInfo

`func (o *ListOrganizationsByUserRow) HasInfo() bool`

HasInfo returns a boolean if a field has been set.

### GetJoinOrganizationTime

`func (o *ListOrganizationsByUserRow) GetJoinOrganizationTime() time.Time`

GetJoinOrganizationTime returns the JoinOrganizationTime field if non-nil, zero value otherwise.

### GetJoinOrganizationTimeOk

`func (o *ListOrganizationsByUserRow) GetJoinOrganizationTimeOk() (*time.Time, bool)`

GetJoinOrganizationTimeOk returns a tuple with the JoinOrganizationTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJoinOrganizationTime

`func (o *ListOrganizationsByUserRow) SetJoinOrganizationTime(v time.Time)`

SetJoinOrganizationTime sets JoinOrganizationTime field to given value.

### HasJoinOrganizationTime

`func (o *ListOrganizationsByUserRow) HasJoinOrganizationTime() bool`

HasJoinOrganizationTime returns a boolean if a field has been set.

### GetLastUpdateTime

`func (o *ListOrganizationsByUserRow) GetLastUpdateTime() time.Time`

GetLastUpdateTime returns the LastUpdateTime field if non-nil, zero value otherwise.

### GetLastUpdateTimeOk

`func (o *ListOrganizationsByUserRow) GetLastUpdateTimeOk() (*time.Time, bool)`

GetLastUpdateTimeOk returns a tuple with the LastUpdateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdateTime

`func (o *ListOrganizationsByUserRow) SetLastUpdateTime(v time.Time)`

SetLastUpdateTime sets LastUpdateTime field to given value.

### HasLastUpdateTime

`func (o *ListOrganizationsByUserRow) HasLastUpdateTime() bool`

HasLastUpdateTime returns a boolean if a field has been set.

### GetName

`func (o *ListOrganizationsByUserRow) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ListOrganizationsByUserRow) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ListOrganizationsByUserRow) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ListOrganizationsByUserRow) HasName() bool`

HasName returns a boolean if a field has been set.

### GetStatus

`func (o *ListOrganizationsByUserRow) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ListOrganizationsByUserRow) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ListOrganizationsByUserRow) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *ListOrganizationsByUserRow) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetType

`func (o *ListOrganizationsByUserRow) GetType() OrganizationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ListOrganizationsByUserRow) GetTypeOk() (*OrganizationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ListOrganizationsByUserRow) SetType(v OrganizationType)`

SetType sets Type field to given value.

### HasType

`func (o *ListOrganizationsByUserRow) HasType() bool`

HasType returns a boolean if a field has been set.

### GetUserEmail

`func (o *ListOrganizationsByUserRow) GetUserEmail() string`

GetUserEmail returns the UserEmail field if non-nil, zero value otherwise.

### GetUserEmailOk

`func (o *ListOrganizationsByUserRow) GetUserEmailOk() (*string, bool)`

GetUserEmailOk returns a tuple with the UserEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserEmail

`func (o *ListOrganizationsByUserRow) SetUserEmail(v string)`

SetUserEmail sets UserEmail field to given value.

### HasUserEmail

`func (o *ListOrganizationsByUserRow) HasUserEmail() bool`

HasUserEmail returns a boolean if a field has been set.

### GetUserID

`func (o *ListOrganizationsByUserRow) GetUserID() string`

GetUserID returns the UserID field if non-nil, zero value otherwise.

### GetUserIDOk

`func (o *ListOrganizationsByUserRow) GetUserIDOk() (*string, bool)`

GetUserIDOk returns a tuple with the UserID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserID

`func (o *ListOrganizationsByUserRow) SetUserID(v string)`

SetUserID sets UserID field to given value.

### HasUserID

`func (o *ListOrganizationsByUserRow) HasUserID() bool`

HasUserID returns a boolean if a field has been set.

### GetUserName

`func (o *ListOrganizationsByUserRow) GetUserName() string`

GetUserName returns the UserName field if non-nil, zero value otherwise.

### GetUserNameOk

`func (o *ListOrganizationsByUserRow) GetUserNameOk() (*string, bool)`

GetUserNameOk returns a tuple with the UserName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserName

`func (o *ListOrganizationsByUserRow) SetUserName(v string)`

SetUserName sets UserName field to given value.

### HasUserName

`func (o *ListOrganizationsByUserRow) HasUserName() bool`

HasUserName returns a boolean if a field has been set.

### GetUserRole

`func (o *ListOrganizationsByUserRow) GetUserRole() string`

GetUserRole returns the UserRole field if non-nil, zero value otherwise.

### GetUserRoleOk

`func (o *ListOrganizationsByUserRow) GetUserRoleOk() (*string, bool)`

GetUserRoleOk returns a tuple with the UserRole field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserRole

`func (o *ListOrganizationsByUserRow) SetUserRole(v string)`

SetUserRole sets UserRole field to given value.

### HasUserRole

`func (o *ListOrganizationsByUserRow) HasUserRole() bool`

HasUserRole returns a boolean if a field has been set.

### GetWebsite

`func (o *ListOrganizationsByUserRow) GetWebsite() string`

GetWebsite returns the Website field if non-nil, zero value otherwise.

### GetWebsiteOk

`func (o *ListOrganizationsByUserRow) GetWebsiteOk() (*string, bool)`

GetWebsiteOk returns a tuple with the Website field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebsite

`func (o *ListOrganizationsByUserRow) SetWebsite(v string)`

SetWebsite sets Website field to given value.

### HasWebsite

`func (o *ListOrganizationsByUserRow) HasWebsite() bool`

HasWebsite returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


