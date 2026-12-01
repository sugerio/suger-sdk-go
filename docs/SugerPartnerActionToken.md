# SugerPartnerActionToken

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ConsumedAt** | Pointer to **time.Time** | ConsumedAt is when the action was performed. Retained after TokenHash is cleared so a repeat click can be answered \&quot;already done\&quot; rather than \&quot;invalid\&quot;. | [optional] 
**IssuedToEmail** | Pointer to **string** | IssuedToEmail is the recipient the credential was sent to — evidence of WHO acted, not merely that some holder submitted. | [optional] 
**SubjectId** | Pointer to **string** | SubjectID pins a credential to the specific thing it was issued to act on when the row alone is too coarse — an APPROVE_TERMS grant carries the ProposalID of the commission change the email described, so a link mailed for proposal A cannot approve a proposal B that superseded it. Empty for actions whose subject IS the row (accept, close). | [optional] 
**TokenExpiresAt** | Pointer to **time.Time** | TokenExpiresAt bounds the credential&#39;s lifetime. | [optional] 
**TokenHash** | Pointer to **string** | TokenHash is the SHA-256 of the opaque credential mailed to the partner. The credential itself is never stored and never returned by the API — only this hash is, and it cannot be used to perform the action. Cleared on use, so a forwarded email cannot be replayed. | [optional] 

## Methods

### NewSugerPartnerActionToken

`func NewSugerPartnerActionToken() *SugerPartnerActionToken`

NewSugerPartnerActionToken instantiates a new SugerPartnerActionToken object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSugerPartnerActionTokenWithDefaults

`func NewSugerPartnerActionTokenWithDefaults() *SugerPartnerActionToken`

NewSugerPartnerActionTokenWithDefaults instantiates a new SugerPartnerActionToken object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConsumedAt

`func (o *SugerPartnerActionToken) GetConsumedAt() time.Time`

GetConsumedAt returns the ConsumedAt field if non-nil, zero value otherwise.

### GetConsumedAtOk

`func (o *SugerPartnerActionToken) GetConsumedAtOk() (*time.Time, bool)`

GetConsumedAtOk returns a tuple with the ConsumedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsumedAt

`func (o *SugerPartnerActionToken) SetConsumedAt(v time.Time)`

SetConsumedAt sets ConsumedAt field to given value.

### HasConsumedAt

`func (o *SugerPartnerActionToken) HasConsumedAt() bool`

HasConsumedAt returns a boolean if a field has been set.

### GetIssuedToEmail

`func (o *SugerPartnerActionToken) GetIssuedToEmail() string`

GetIssuedToEmail returns the IssuedToEmail field if non-nil, zero value otherwise.

### GetIssuedToEmailOk

`func (o *SugerPartnerActionToken) GetIssuedToEmailOk() (*string, bool)`

GetIssuedToEmailOk returns a tuple with the IssuedToEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIssuedToEmail

`func (o *SugerPartnerActionToken) SetIssuedToEmail(v string)`

SetIssuedToEmail sets IssuedToEmail field to given value.

### HasIssuedToEmail

`func (o *SugerPartnerActionToken) HasIssuedToEmail() bool`

HasIssuedToEmail returns a boolean if a field has been set.

### GetSubjectId

`func (o *SugerPartnerActionToken) GetSubjectId() string`

GetSubjectId returns the SubjectId field if non-nil, zero value otherwise.

### GetSubjectIdOk

`func (o *SugerPartnerActionToken) GetSubjectIdOk() (*string, bool)`

GetSubjectIdOk returns a tuple with the SubjectId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectId

`func (o *SugerPartnerActionToken) SetSubjectId(v string)`

SetSubjectId sets SubjectId field to given value.

### HasSubjectId

`func (o *SugerPartnerActionToken) HasSubjectId() bool`

HasSubjectId returns a boolean if a field has been set.

### GetTokenExpiresAt

`func (o *SugerPartnerActionToken) GetTokenExpiresAt() time.Time`

GetTokenExpiresAt returns the TokenExpiresAt field if non-nil, zero value otherwise.

### GetTokenExpiresAtOk

`func (o *SugerPartnerActionToken) GetTokenExpiresAtOk() (*time.Time, bool)`

GetTokenExpiresAtOk returns a tuple with the TokenExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenExpiresAt

`func (o *SugerPartnerActionToken) SetTokenExpiresAt(v time.Time)`

SetTokenExpiresAt sets TokenExpiresAt field to given value.

### HasTokenExpiresAt

`func (o *SugerPartnerActionToken) HasTokenExpiresAt() bool`

HasTokenExpiresAt returns a boolean if a field has been set.

### GetTokenHash

`func (o *SugerPartnerActionToken) GetTokenHash() string`

GetTokenHash returns the TokenHash field if non-nil, zero value otherwise.

### GetTokenHashOk

`func (o *SugerPartnerActionToken) GetTokenHashOk() (*string, bool)`

GetTokenHashOk returns a tuple with the TokenHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenHash

`func (o *SugerPartnerActionToken) SetTokenHash(v string)`

SetTokenHash sets TokenHash field to given value.

### HasTokenHash

`func (o *SugerPartnerActionToken) HasTokenHash() bool`

HasTokenHash returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


