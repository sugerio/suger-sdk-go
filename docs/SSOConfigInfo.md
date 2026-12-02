# SSOConfigInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Auth0OrganizationId** | Pointer to **string** | The Auth0 organization ID mapped to this Suger organization | [optional] 
**Auth0OrganizationName** | Pointer to **string** | The Auth0 organization name | [optional] 
**Connections** | Pointer to [**[]SSOConnectionInfo**](SSOConnectionInfo.md) | List of SSO connections configured for this organization | [optional] 
**LastConfiguredAt** | Pointer to **time.Time** | When SSO was last configured | [optional] 
**LastConfiguredBy** | Pointer to **string** | User ID who last configured SSO | [optional] 
**MaxConnections** | Pointer to **int32** | Maximum number of connections allowed (default 2) | [optional] 
**SelfServiceProfileId** | Pointer to **string** | The self-service profile ID used for ticket creation | [optional] 

## Methods

### NewSSOConfigInfo

`func NewSSOConfigInfo() *SSOConfigInfo`

NewSSOConfigInfo instantiates a new SSOConfigInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSSOConfigInfoWithDefaults

`func NewSSOConfigInfoWithDefaults() *SSOConfigInfo`

NewSSOConfigInfoWithDefaults instantiates a new SSOConfigInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuth0OrganizationId

`func (o *SSOConfigInfo) GetAuth0OrganizationId() string`

GetAuth0OrganizationId returns the Auth0OrganizationId field if non-nil, zero value otherwise.

### GetAuth0OrganizationIdOk

`func (o *SSOConfigInfo) GetAuth0OrganizationIdOk() (*string, bool)`

GetAuth0OrganizationIdOk returns a tuple with the Auth0OrganizationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuth0OrganizationId

`func (o *SSOConfigInfo) SetAuth0OrganizationId(v string)`

SetAuth0OrganizationId sets Auth0OrganizationId field to given value.

### HasAuth0OrganizationId

`func (o *SSOConfigInfo) HasAuth0OrganizationId() bool`

HasAuth0OrganizationId returns a boolean if a field has been set.

### GetAuth0OrganizationName

`func (o *SSOConfigInfo) GetAuth0OrganizationName() string`

GetAuth0OrganizationName returns the Auth0OrganizationName field if non-nil, zero value otherwise.

### GetAuth0OrganizationNameOk

`func (o *SSOConfigInfo) GetAuth0OrganizationNameOk() (*string, bool)`

GetAuth0OrganizationNameOk returns a tuple with the Auth0OrganizationName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuth0OrganizationName

`func (o *SSOConfigInfo) SetAuth0OrganizationName(v string)`

SetAuth0OrganizationName sets Auth0OrganizationName field to given value.

### HasAuth0OrganizationName

`func (o *SSOConfigInfo) HasAuth0OrganizationName() bool`

HasAuth0OrganizationName returns a boolean if a field has been set.

### GetConnections

`func (o *SSOConfigInfo) GetConnections() []SSOConnectionInfo`

GetConnections returns the Connections field if non-nil, zero value otherwise.

### GetConnectionsOk

`func (o *SSOConfigInfo) GetConnectionsOk() (*[]SSOConnectionInfo, bool)`

GetConnectionsOk returns a tuple with the Connections field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnections

`func (o *SSOConfigInfo) SetConnections(v []SSOConnectionInfo)`

SetConnections sets Connections field to given value.

### HasConnections

`func (o *SSOConfigInfo) HasConnections() bool`

HasConnections returns a boolean if a field has been set.

### GetLastConfiguredAt

`func (o *SSOConfigInfo) GetLastConfiguredAt() time.Time`

GetLastConfiguredAt returns the LastConfiguredAt field if non-nil, zero value otherwise.

### GetLastConfiguredAtOk

`func (o *SSOConfigInfo) GetLastConfiguredAtOk() (*time.Time, bool)`

GetLastConfiguredAtOk returns a tuple with the LastConfiguredAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastConfiguredAt

`func (o *SSOConfigInfo) SetLastConfiguredAt(v time.Time)`

SetLastConfiguredAt sets LastConfiguredAt field to given value.

### HasLastConfiguredAt

`func (o *SSOConfigInfo) HasLastConfiguredAt() bool`

HasLastConfiguredAt returns a boolean if a field has been set.

### GetLastConfiguredBy

`func (o *SSOConfigInfo) GetLastConfiguredBy() string`

GetLastConfiguredBy returns the LastConfiguredBy field if non-nil, zero value otherwise.

### GetLastConfiguredByOk

`func (o *SSOConfigInfo) GetLastConfiguredByOk() (*string, bool)`

GetLastConfiguredByOk returns a tuple with the LastConfiguredBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastConfiguredBy

`func (o *SSOConfigInfo) SetLastConfiguredBy(v string)`

SetLastConfiguredBy sets LastConfiguredBy field to given value.

### HasLastConfiguredBy

`func (o *SSOConfigInfo) HasLastConfiguredBy() bool`

HasLastConfiguredBy returns a boolean if a field has been set.

### GetMaxConnections

`func (o *SSOConfigInfo) GetMaxConnections() int32`

GetMaxConnections returns the MaxConnections field if non-nil, zero value otherwise.

### GetMaxConnectionsOk

`func (o *SSOConfigInfo) GetMaxConnectionsOk() (*int32, bool)`

GetMaxConnectionsOk returns a tuple with the MaxConnections field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxConnections

`func (o *SSOConfigInfo) SetMaxConnections(v int32)`

SetMaxConnections sets MaxConnections field to given value.

### HasMaxConnections

`func (o *SSOConfigInfo) HasMaxConnections() bool`

HasMaxConnections returns a boolean if a field has been set.

### GetSelfServiceProfileId

`func (o *SSOConfigInfo) GetSelfServiceProfileId() string`

GetSelfServiceProfileId returns the SelfServiceProfileId field if non-nil, zero value otherwise.

### GetSelfServiceProfileIdOk

`func (o *SSOConfigInfo) GetSelfServiceProfileIdOk() (*string, bool)`

GetSelfServiceProfileIdOk returns a tuple with the SelfServiceProfileId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelfServiceProfileId

`func (o *SSOConfigInfo) SetSelfServiceProfileId(v string)`

SetSelfServiceProfileId sets SelfServiceProfileId field to given value.

### HasSelfServiceProfileId

`func (o *SSOConfigInfo) HasSelfServiceProfileId() bool`

HasSelfServiceProfileId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


