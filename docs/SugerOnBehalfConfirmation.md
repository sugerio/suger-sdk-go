# SugerOnBehalfConfirmation

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ConfirmedAt** | Pointer to **time.Time** | ConfirmedAt is when the partner confirmed. | [optional] 
**IssuedToEmail** | Pointer to **string** | IssuedToEmail is the recipient the confirmation credential was sent to — the evidence of WHO consented, not merely that some holder submitted. | [optional] 
**State** | Pointer to [**SugerOnBehalfConfirmationState**](SugerOnBehalfConfirmationState.md) |  | [optional] 
**TokenExpiresAt** | Pointer to **time.Time** | TokenExpiresAt bounds the credential&#39;s lifetime. 15 days, matching the PRM invitation window. | [optional] 
**TokenHash** | Pointer to **string** | TokenHash is the SHA-256 of the opaque credential mailed to the partner. The plaintext token exists only in the email and the URL the partner clicks — it is NEVER persisted, so a database or log leak yields nothing usable. Incoming tokens are hashed and compared in constant time.  Cleared once the confirmation is recorded, and rotated by a resend — that is the revocation lever the design otherwise lacks. | [optional] 

## Methods

### NewSugerOnBehalfConfirmation

`func NewSugerOnBehalfConfirmation() *SugerOnBehalfConfirmation`

NewSugerOnBehalfConfirmation instantiates a new SugerOnBehalfConfirmation object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSugerOnBehalfConfirmationWithDefaults

`func NewSugerOnBehalfConfirmationWithDefaults() *SugerOnBehalfConfirmation`

NewSugerOnBehalfConfirmationWithDefaults instantiates a new SugerOnBehalfConfirmation object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConfirmedAt

`func (o *SugerOnBehalfConfirmation) GetConfirmedAt() time.Time`

GetConfirmedAt returns the ConfirmedAt field if non-nil, zero value otherwise.

### GetConfirmedAtOk

`func (o *SugerOnBehalfConfirmation) GetConfirmedAtOk() (*time.Time, bool)`

GetConfirmedAtOk returns a tuple with the ConfirmedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfirmedAt

`func (o *SugerOnBehalfConfirmation) SetConfirmedAt(v time.Time)`

SetConfirmedAt sets ConfirmedAt field to given value.

### HasConfirmedAt

`func (o *SugerOnBehalfConfirmation) HasConfirmedAt() bool`

HasConfirmedAt returns a boolean if a field has been set.

### GetIssuedToEmail

`func (o *SugerOnBehalfConfirmation) GetIssuedToEmail() string`

GetIssuedToEmail returns the IssuedToEmail field if non-nil, zero value otherwise.

### GetIssuedToEmailOk

`func (o *SugerOnBehalfConfirmation) GetIssuedToEmailOk() (*string, bool)`

GetIssuedToEmailOk returns a tuple with the IssuedToEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIssuedToEmail

`func (o *SugerOnBehalfConfirmation) SetIssuedToEmail(v string)`

SetIssuedToEmail sets IssuedToEmail field to given value.

### HasIssuedToEmail

`func (o *SugerOnBehalfConfirmation) HasIssuedToEmail() bool`

HasIssuedToEmail returns a boolean if a field has been set.

### GetState

`func (o *SugerOnBehalfConfirmation) GetState() SugerOnBehalfConfirmationState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *SugerOnBehalfConfirmation) GetStateOk() (*SugerOnBehalfConfirmationState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *SugerOnBehalfConfirmation) SetState(v SugerOnBehalfConfirmationState)`

SetState sets State field to given value.

### HasState

`func (o *SugerOnBehalfConfirmation) HasState() bool`

HasState returns a boolean if a field has been set.

### GetTokenExpiresAt

`func (o *SugerOnBehalfConfirmation) GetTokenExpiresAt() time.Time`

GetTokenExpiresAt returns the TokenExpiresAt field if non-nil, zero value otherwise.

### GetTokenExpiresAtOk

`func (o *SugerOnBehalfConfirmation) GetTokenExpiresAtOk() (*time.Time, bool)`

GetTokenExpiresAtOk returns a tuple with the TokenExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenExpiresAt

`func (o *SugerOnBehalfConfirmation) SetTokenExpiresAt(v time.Time)`

SetTokenExpiresAt sets TokenExpiresAt field to given value.

### HasTokenExpiresAt

`func (o *SugerOnBehalfConfirmation) HasTokenExpiresAt() bool`

HasTokenExpiresAt returns a boolean if a field has been set.

### GetTokenHash

`func (o *SugerOnBehalfConfirmation) GetTokenHash() string`

GetTokenHash returns the TokenHash field if non-nil, zero value otherwise.

### GetTokenHashOk

`func (o *SugerOnBehalfConfirmation) GetTokenHashOk() (*string, bool)`

GetTokenHashOk returns a tuple with the TokenHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenHash

`func (o *SugerOnBehalfConfirmation) SetTokenHash(v string)`

SetTokenHash sets TokenHash field to given value.

### HasTokenHash

`func (o *SugerOnBehalfConfirmation) HasTokenHash() bool`

HasTokenHash returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


