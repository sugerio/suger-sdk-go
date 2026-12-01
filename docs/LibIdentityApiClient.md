# LibIdentityApiClient

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiKeyHash** | Pointer to **string** |  | [optional] 
**CreationTime** | Pointer to **string** |  | [optional] 
**Id** | Pointer to **string** |  | [optional] 
**Info** | Pointer to **[]int32** |  | [optional] 
**LastUpdateTime** | Pointer to **string** |  | [optional] 
**OrganizationID** | Pointer to **string** |  | [optional] 
**Provider** | Pointer to **string** |  | [optional] 
**Role** | Pointer to **string** |  | [optional] 
**Secret** | Pointer to **string** |  | [optional] 
**Type** | Pointer to **string** |  | [optional] 

## Methods

### NewLibIdentityApiClient

`func NewLibIdentityApiClient() *LibIdentityApiClient`

NewLibIdentityApiClient instantiates a new LibIdentityApiClient object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLibIdentityApiClientWithDefaults

`func NewLibIdentityApiClientWithDefaults() *LibIdentityApiClient`

NewLibIdentityApiClientWithDefaults instantiates a new LibIdentityApiClient object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiKeyHash

`func (o *LibIdentityApiClient) GetApiKeyHash() string`

GetApiKeyHash returns the ApiKeyHash field if non-nil, zero value otherwise.

### GetApiKeyHashOk

`func (o *LibIdentityApiClient) GetApiKeyHashOk() (*string, bool)`

GetApiKeyHashOk returns a tuple with the ApiKeyHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiKeyHash

`func (o *LibIdentityApiClient) SetApiKeyHash(v string)`

SetApiKeyHash sets ApiKeyHash field to given value.

### HasApiKeyHash

`func (o *LibIdentityApiClient) HasApiKeyHash() bool`

HasApiKeyHash returns a boolean if a field has been set.

### GetCreationTime

`func (o *LibIdentityApiClient) GetCreationTime() string`

GetCreationTime returns the CreationTime field if non-nil, zero value otherwise.

### GetCreationTimeOk

`func (o *LibIdentityApiClient) GetCreationTimeOk() (*string, bool)`

GetCreationTimeOk returns a tuple with the CreationTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationTime

`func (o *LibIdentityApiClient) SetCreationTime(v string)`

SetCreationTime sets CreationTime field to given value.

### HasCreationTime

`func (o *LibIdentityApiClient) HasCreationTime() bool`

HasCreationTime returns a boolean if a field has been set.

### GetId

`func (o *LibIdentityApiClient) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *LibIdentityApiClient) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *LibIdentityApiClient) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *LibIdentityApiClient) HasId() bool`

HasId returns a boolean if a field has been set.

### GetInfo

`func (o *LibIdentityApiClient) GetInfo() []int32`

GetInfo returns the Info field if non-nil, zero value otherwise.

### GetInfoOk

`func (o *LibIdentityApiClient) GetInfoOk() (*[]int32, bool)`

GetInfoOk returns a tuple with the Info field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfo

`func (o *LibIdentityApiClient) SetInfo(v []int32)`

SetInfo sets Info field to given value.

### HasInfo

`func (o *LibIdentityApiClient) HasInfo() bool`

HasInfo returns a boolean if a field has been set.

### GetLastUpdateTime

`func (o *LibIdentityApiClient) GetLastUpdateTime() string`

GetLastUpdateTime returns the LastUpdateTime field if non-nil, zero value otherwise.

### GetLastUpdateTimeOk

`func (o *LibIdentityApiClient) GetLastUpdateTimeOk() (*string, bool)`

GetLastUpdateTimeOk returns a tuple with the LastUpdateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdateTime

`func (o *LibIdentityApiClient) SetLastUpdateTime(v string)`

SetLastUpdateTime sets LastUpdateTime field to given value.

### HasLastUpdateTime

`func (o *LibIdentityApiClient) HasLastUpdateTime() bool`

HasLastUpdateTime returns a boolean if a field has been set.

### GetOrganizationID

`func (o *LibIdentityApiClient) GetOrganizationID() string`

GetOrganizationID returns the OrganizationID field if non-nil, zero value otherwise.

### GetOrganizationIDOk

`func (o *LibIdentityApiClient) GetOrganizationIDOk() (*string, bool)`

GetOrganizationIDOk returns a tuple with the OrganizationID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationID

`func (o *LibIdentityApiClient) SetOrganizationID(v string)`

SetOrganizationID sets OrganizationID field to given value.

### HasOrganizationID

`func (o *LibIdentityApiClient) HasOrganizationID() bool`

HasOrganizationID returns a boolean if a field has been set.

### GetProvider

`func (o *LibIdentityApiClient) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *LibIdentityApiClient) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *LibIdentityApiClient) SetProvider(v string)`

SetProvider sets Provider field to given value.

### HasProvider

`func (o *LibIdentityApiClient) HasProvider() bool`

HasProvider returns a boolean if a field has been set.

### GetRole

`func (o *LibIdentityApiClient) GetRole() string`

GetRole returns the Role field if non-nil, zero value otherwise.

### GetRoleOk

`func (o *LibIdentityApiClient) GetRoleOk() (*string, bool)`

GetRoleOk returns a tuple with the Role field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRole

`func (o *LibIdentityApiClient) SetRole(v string)`

SetRole sets Role field to given value.

### HasRole

`func (o *LibIdentityApiClient) HasRole() bool`

HasRole returns a boolean if a field has been set.

### GetSecret

`func (o *LibIdentityApiClient) GetSecret() string`

GetSecret returns the Secret field if non-nil, zero value otherwise.

### GetSecretOk

`func (o *LibIdentityApiClient) GetSecretOk() (*string, bool)`

GetSecretOk returns a tuple with the Secret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecret

`func (o *LibIdentityApiClient) SetSecret(v string)`

SetSecret sets Secret field to given value.

### HasSecret

`func (o *LibIdentityApiClient) HasSecret() bool`

HasSecret returns a boolean if a field has been set.

### GetType

`func (o *LibIdentityApiClient) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *LibIdentityApiClient) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *LibIdentityApiClient) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *LibIdentityApiClient) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


