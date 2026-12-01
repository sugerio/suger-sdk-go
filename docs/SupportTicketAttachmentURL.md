# SupportTicketAttachmentURL

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ExpiresIn** | Pointer to **int32** | ExpiresIn is how long the URL stays valid, in seconds. | [optional] 
**Url** | Pointer to **string** |  | [optional] 

## Methods

### NewSupportTicketAttachmentURL

`func NewSupportTicketAttachmentURL() *SupportTicketAttachmentURL`

NewSupportTicketAttachmentURL instantiates a new SupportTicketAttachmentURL object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSupportTicketAttachmentURLWithDefaults

`func NewSupportTicketAttachmentURLWithDefaults() *SupportTicketAttachmentURL`

NewSupportTicketAttachmentURLWithDefaults instantiates a new SupportTicketAttachmentURL object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetExpiresIn

`func (o *SupportTicketAttachmentURL) GetExpiresIn() int32`

GetExpiresIn returns the ExpiresIn field if non-nil, zero value otherwise.

### GetExpiresInOk

`func (o *SupportTicketAttachmentURL) GetExpiresInOk() (*int32, bool)`

GetExpiresInOk returns a tuple with the ExpiresIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresIn

`func (o *SupportTicketAttachmentURL) SetExpiresIn(v int32)`

SetExpiresIn sets ExpiresIn field to given value.

### HasExpiresIn

`func (o *SupportTicketAttachmentURL) HasExpiresIn() bool`

HasExpiresIn returns a boolean if a field has been set.

### GetUrl

`func (o *SupportTicketAttachmentURL) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *SupportTicketAttachmentURL) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *SupportTicketAttachmentURL) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *SupportTicketAttachmentURL) HasUrl() bool`

HasUrl returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


