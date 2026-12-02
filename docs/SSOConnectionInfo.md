# SSOConnectionInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | Pointer to **time.Time** | When the connection was created | [optional] 
**Enabled** | Pointer to **bool** | Whether the connection is enabled | [optional] 
**Id** | Pointer to **string** | The Auth0 connection ID | [optional] 
**Metadata** | Pointer to **map[string]interface{}** | Additional metadata about the connection | [optional] 
**Name** | Pointer to **string** | The connection name | [optional] 
**Strategy** | Pointer to **string** | The connection strategy (samlp, oidc, etc.) | [optional] 

## Methods

### NewSSOConnectionInfo

`func NewSSOConnectionInfo() *SSOConnectionInfo`

NewSSOConnectionInfo instantiates a new SSOConnectionInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSSOConnectionInfoWithDefaults

`func NewSSOConnectionInfoWithDefaults() *SSOConnectionInfo`

NewSSOConnectionInfoWithDefaults instantiates a new SSOConnectionInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *SSOConnectionInfo) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *SSOConnectionInfo) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *SSOConnectionInfo) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *SSOConnectionInfo) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetEnabled

`func (o *SSOConnectionInfo) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *SSOConnectionInfo) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *SSOConnectionInfo) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *SSOConnectionInfo) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetId

`func (o *SSOConnectionInfo) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SSOConnectionInfo) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SSOConnectionInfo) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SSOConnectionInfo) HasId() bool`

HasId returns a boolean if a field has been set.

### GetMetadata

`func (o *SSOConnectionInfo) GetMetadata() map[string]interface{}`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *SSOConnectionInfo) GetMetadataOk() (*map[string]interface{}, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *SSOConnectionInfo) SetMetadata(v map[string]interface{})`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *SSOConnectionInfo) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetName

`func (o *SSOConnectionInfo) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SSOConnectionInfo) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SSOConnectionInfo) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SSOConnectionInfo) HasName() bool`

HasName returns a boolean if a field has been set.

### GetStrategy

`func (o *SSOConnectionInfo) GetStrategy() string`

GetStrategy returns the Strategy field if non-nil, zero value otherwise.

### GetStrategyOk

`func (o *SSOConnectionInfo) GetStrategyOk() (*string, bool)`

GetStrategyOk returns a tuple with the Strategy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStrategy

`func (o *SSOConnectionInfo) SetStrategy(v string)`

SetStrategy sets Strategy field to given value.

### HasStrategy

`func (o *SSOConnectionInfo) HasStrategy() bool`

HasStrategy returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


