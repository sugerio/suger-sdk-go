# SugerCosellConversation

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthorEmail** | Pointer to **string** | email at post time | [optional] 
**AuthorId** | Pointer to **string** | identity.user.id | [optional] 
**AuthorName** | Pointer to **string** | display name at post time | [optional] 
**AuthorOrgId** | Pointer to **string** | org id of the posting side | [optional] 
**Body** | Pointer to **string** | plain text; rendered as text on the frontend | [optional] 
**CreatedAt** | Pointer to **time.Time** |  | [optional] 
**Id** | Pointer to **string** | UUID generated server-side. | [optional] 
**ParentId** | Pointer to **string** | PE-10525 threading + Slack sync (all optional, zero migration): | [optional] 
**SlackChannelId** | Pointer to **string** | which channel this thread lives in | [optional] 
**SlackMessageTs** | Pointer to **string** | this message&#39;s ts; also dedups the inbound pull | [optional] 
**SlackThreadTs** | Pointer to **string** | Slack sync coordinates, stamped by SyncOutbound after a successful mirror. A mirrored message lives in exactly one Slack channel (the engagement&#39;s shared partner channel), so a single set of scalars is sufficient. | [optional] 
**Source** | Pointer to [**SugerCosellConversationSource**](SugerCosellConversationSource.md) | where the message was posted from | [optional] 
**Visibility** | Pointer to [**CosellConversationVisibility**](CosellConversationVisibility.md) | \&quot;\&quot; treated as \&quot;all\&quot;; root-level (replies inherit) | [optional] 

## Methods

### NewSugerCosellConversation

`func NewSugerCosellConversation() *SugerCosellConversation`

NewSugerCosellConversation instantiates a new SugerCosellConversation object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSugerCosellConversationWithDefaults

`func NewSugerCosellConversationWithDefaults() *SugerCosellConversation`

NewSugerCosellConversationWithDefaults instantiates a new SugerCosellConversation object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthorEmail

`func (o *SugerCosellConversation) GetAuthorEmail() string`

GetAuthorEmail returns the AuthorEmail field if non-nil, zero value otherwise.

### GetAuthorEmailOk

`func (o *SugerCosellConversation) GetAuthorEmailOk() (*string, bool)`

GetAuthorEmailOk returns a tuple with the AuthorEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorEmail

`func (o *SugerCosellConversation) SetAuthorEmail(v string)`

SetAuthorEmail sets AuthorEmail field to given value.

### HasAuthorEmail

`func (o *SugerCosellConversation) HasAuthorEmail() bool`

HasAuthorEmail returns a boolean if a field has been set.

### GetAuthorId

`func (o *SugerCosellConversation) GetAuthorId() string`

GetAuthorId returns the AuthorId field if non-nil, zero value otherwise.

### GetAuthorIdOk

`func (o *SugerCosellConversation) GetAuthorIdOk() (*string, bool)`

GetAuthorIdOk returns a tuple with the AuthorId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorId

`func (o *SugerCosellConversation) SetAuthorId(v string)`

SetAuthorId sets AuthorId field to given value.

### HasAuthorId

`func (o *SugerCosellConversation) HasAuthorId() bool`

HasAuthorId returns a boolean if a field has been set.

### GetAuthorName

`func (o *SugerCosellConversation) GetAuthorName() string`

GetAuthorName returns the AuthorName field if non-nil, zero value otherwise.

### GetAuthorNameOk

`func (o *SugerCosellConversation) GetAuthorNameOk() (*string, bool)`

GetAuthorNameOk returns a tuple with the AuthorName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorName

`func (o *SugerCosellConversation) SetAuthorName(v string)`

SetAuthorName sets AuthorName field to given value.

### HasAuthorName

`func (o *SugerCosellConversation) HasAuthorName() bool`

HasAuthorName returns a boolean if a field has been set.

### GetAuthorOrgId

`func (o *SugerCosellConversation) GetAuthorOrgId() string`

GetAuthorOrgId returns the AuthorOrgId field if non-nil, zero value otherwise.

### GetAuthorOrgIdOk

`func (o *SugerCosellConversation) GetAuthorOrgIdOk() (*string, bool)`

GetAuthorOrgIdOk returns a tuple with the AuthorOrgId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorOrgId

`func (o *SugerCosellConversation) SetAuthorOrgId(v string)`

SetAuthorOrgId sets AuthorOrgId field to given value.

### HasAuthorOrgId

`func (o *SugerCosellConversation) HasAuthorOrgId() bool`

HasAuthorOrgId returns a boolean if a field has been set.

### GetBody

`func (o *SugerCosellConversation) GetBody() string`

GetBody returns the Body field if non-nil, zero value otherwise.

### GetBodyOk

`func (o *SugerCosellConversation) GetBodyOk() (*string, bool)`

GetBodyOk returns a tuple with the Body field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBody

`func (o *SugerCosellConversation) SetBody(v string)`

SetBody sets Body field to given value.

### HasBody

`func (o *SugerCosellConversation) HasBody() bool`

HasBody returns a boolean if a field has been set.

### GetCreatedAt

`func (o *SugerCosellConversation) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *SugerCosellConversation) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *SugerCosellConversation) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *SugerCosellConversation) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetId

`func (o *SugerCosellConversation) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SugerCosellConversation) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SugerCosellConversation) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SugerCosellConversation) HasId() bool`

HasId returns a boolean if a field has been set.

### GetParentId

`func (o *SugerCosellConversation) GetParentId() string`

GetParentId returns the ParentId field if non-nil, zero value otherwise.

### GetParentIdOk

`func (o *SugerCosellConversation) GetParentIdOk() (*string, bool)`

GetParentIdOk returns a tuple with the ParentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentId

`func (o *SugerCosellConversation) SetParentId(v string)`

SetParentId sets ParentId field to given value.

### HasParentId

`func (o *SugerCosellConversation) HasParentId() bool`

HasParentId returns a boolean if a field has been set.

### GetSlackChannelId

`func (o *SugerCosellConversation) GetSlackChannelId() string`

GetSlackChannelId returns the SlackChannelId field if non-nil, zero value otherwise.

### GetSlackChannelIdOk

`func (o *SugerCosellConversation) GetSlackChannelIdOk() (*string, bool)`

GetSlackChannelIdOk returns a tuple with the SlackChannelId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlackChannelId

`func (o *SugerCosellConversation) SetSlackChannelId(v string)`

SetSlackChannelId sets SlackChannelId field to given value.

### HasSlackChannelId

`func (o *SugerCosellConversation) HasSlackChannelId() bool`

HasSlackChannelId returns a boolean if a field has been set.

### GetSlackMessageTs

`func (o *SugerCosellConversation) GetSlackMessageTs() string`

GetSlackMessageTs returns the SlackMessageTs field if non-nil, zero value otherwise.

### GetSlackMessageTsOk

`func (o *SugerCosellConversation) GetSlackMessageTsOk() (*string, bool)`

GetSlackMessageTsOk returns a tuple with the SlackMessageTs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlackMessageTs

`func (o *SugerCosellConversation) SetSlackMessageTs(v string)`

SetSlackMessageTs sets SlackMessageTs field to given value.

### HasSlackMessageTs

`func (o *SugerCosellConversation) HasSlackMessageTs() bool`

HasSlackMessageTs returns a boolean if a field has been set.

### GetSlackThreadTs

`func (o *SugerCosellConversation) GetSlackThreadTs() string`

GetSlackThreadTs returns the SlackThreadTs field if non-nil, zero value otherwise.

### GetSlackThreadTsOk

`func (o *SugerCosellConversation) GetSlackThreadTsOk() (*string, bool)`

GetSlackThreadTsOk returns a tuple with the SlackThreadTs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlackThreadTs

`func (o *SugerCosellConversation) SetSlackThreadTs(v string)`

SetSlackThreadTs sets SlackThreadTs field to given value.

### HasSlackThreadTs

`func (o *SugerCosellConversation) HasSlackThreadTs() bool`

HasSlackThreadTs returns a boolean if a field has been set.

### GetSource

`func (o *SugerCosellConversation) GetSource() SugerCosellConversationSource`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *SugerCosellConversation) GetSourceOk() (*SugerCosellConversationSource, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *SugerCosellConversation) SetSource(v SugerCosellConversationSource)`

SetSource sets Source field to given value.

### HasSource

`func (o *SugerCosellConversation) HasSource() bool`

HasSource returns a boolean if a field has been set.

### GetVisibility

`func (o *SugerCosellConversation) GetVisibility() CosellConversationVisibility`

GetVisibility returns the Visibility field if non-nil, zero value otherwise.

### GetVisibilityOk

`func (o *SugerCosellConversation) GetVisibilityOk() (*CosellConversationVisibility, bool)`

GetVisibilityOk returns a tuple with the Visibility field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisibility

`func (o *SugerCosellConversation) SetVisibility(v CosellConversationVisibility)`

SetVisibility sets Visibility field to given value.

### HasVisibility

`func (o *SugerCosellConversation) HasVisibility() bool`

HasVisibility returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


