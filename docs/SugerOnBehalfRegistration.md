# SugerOnBehalfRegistration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Confirmation** | Pointer to [**SugerOnBehalfConfirmation**](SugerOnBehalfConfirmation.md) | Confirmation is the partner&#39;s decision. It gates Close Won. | [optional] 
**PendingPartnerInput** | Pointer to [**SugerCoSellPartnerInput**](SugerCoSellPartnerInput.md) | PendingPartnerInput is the partner&#39;s side of the deal as the ISV entered it — attribution role, commission terms, deal-value visibility.  On an ordinary co-sell these live on the partner&#39;s OWN copy, and the Seller copy deliberately carries none (the data-separation invariant in create_referral.go). Here the partner copy does not exist until they confirm, so the values are parked here rather than written onto the Seller copy — which would break that invariant and leak partner terms into every Seller-side read path. Confirmation moves them onto the partner copy it creates, and the review page reads them from here to show the partner the terms they are agreeing to. | [optional] 
**RegisteredByUserId** | Pointer to **string** | RegisteredByUserID is the ISV user who performed the registration. | [optional] 
**RegisteredByUserName** | Pointer to **string** | RegisteredByUserName is denormalized for display so the attribution line survives the user being removed and rendering needs no user lookup. Same rationale as SugerInvitedByInfo.OrganizationName. | [optional] 
**RegistrationSource** | Pointer to [**SugerRegistrationSource**](SugerRegistrationSource.md) | RegistrationSource names the surface that created the row. | [optional] 

## Methods

### NewSugerOnBehalfRegistration

`func NewSugerOnBehalfRegistration() *SugerOnBehalfRegistration`

NewSugerOnBehalfRegistration instantiates a new SugerOnBehalfRegistration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSugerOnBehalfRegistrationWithDefaults

`func NewSugerOnBehalfRegistrationWithDefaults() *SugerOnBehalfRegistration`

NewSugerOnBehalfRegistrationWithDefaults instantiates a new SugerOnBehalfRegistration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConfirmation

`func (o *SugerOnBehalfRegistration) GetConfirmation() SugerOnBehalfConfirmation`

GetConfirmation returns the Confirmation field if non-nil, zero value otherwise.

### GetConfirmationOk

`func (o *SugerOnBehalfRegistration) GetConfirmationOk() (*SugerOnBehalfConfirmation, bool)`

GetConfirmationOk returns a tuple with the Confirmation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfirmation

`func (o *SugerOnBehalfRegistration) SetConfirmation(v SugerOnBehalfConfirmation)`

SetConfirmation sets Confirmation field to given value.

### HasConfirmation

`func (o *SugerOnBehalfRegistration) HasConfirmation() bool`

HasConfirmation returns a boolean if a field has been set.

### GetPendingPartnerInput

`func (o *SugerOnBehalfRegistration) GetPendingPartnerInput() SugerCoSellPartnerInput`

GetPendingPartnerInput returns the PendingPartnerInput field if non-nil, zero value otherwise.

### GetPendingPartnerInputOk

`func (o *SugerOnBehalfRegistration) GetPendingPartnerInputOk() (*SugerCoSellPartnerInput, bool)`

GetPendingPartnerInputOk returns a tuple with the PendingPartnerInput field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPendingPartnerInput

`func (o *SugerOnBehalfRegistration) SetPendingPartnerInput(v SugerCoSellPartnerInput)`

SetPendingPartnerInput sets PendingPartnerInput field to given value.

### HasPendingPartnerInput

`func (o *SugerOnBehalfRegistration) HasPendingPartnerInput() bool`

HasPendingPartnerInput returns a boolean if a field has been set.

### GetRegisteredByUserId

`func (o *SugerOnBehalfRegistration) GetRegisteredByUserId() string`

GetRegisteredByUserId returns the RegisteredByUserId field if non-nil, zero value otherwise.

### GetRegisteredByUserIdOk

`func (o *SugerOnBehalfRegistration) GetRegisteredByUserIdOk() (*string, bool)`

GetRegisteredByUserIdOk returns a tuple with the RegisteredByUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegisteredByUserId

`func (o *SugerOnBehalfRegistration) SetRegisteredByUserId(v string)`

SetRegisteredByUserId sets RegisteredByUserId field to given value.

### HasRegisteredByUserId

`func (o *SugerOnBehalfRegistration) HasRegisteredByUserId() bool`

HasRegisteredByUserId returns a boolean if a field has been set.

### GetRegisteredByUserName

`func (o *SugerOnBehalfRegistration) GetRegisteredByUserName() string`

GetRegisteredByUserName returns the RegisteredByUserName field if non-nil, zero value otherwise.

### GetRegisteredByUserNameOk

`func (o *SugerOnBehalfRegistration) GetRegisteredByUserNameOk() (*string, bool)`

GetRegisteredByUserNameOk returns a tuple with the RegisteredByUserName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegisteredByUserName

`func (o *SugerOnBehalfRegistration) SetRegisteredByUserName(v string)`

SetRegisteredByUserName sets RegisteredByUserName field to given value.

### HasRegisteredByUserName

`func (o *SugerOnBehalfRegistration) HasRegisteredByUserName() bool`

HasRegisteredByUserName returns a boolean if a field has been set.

### GetRegistrationSource

`func (o *SugerOnBehalfRegistration) GetRegistrationSource() SugerRegistrationSource`

GetRegistrationSource returns the RegistrationSource field if non-nil, zero value otherwise.

### GetRegistrationSourceOk

`func (o *SugerOnBehalfRegistration) GetRegistrationSourceOk() (*SugerRegistrationSource, bool)`

GetRegistrationSourceOk returns a tuple with the RegistrationSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegistrationSource

`func (o *SugerOnBehalfRegistration) SetRegistrationSource(v SugerRegistrationSource)`

SetRegistrationSource sets RegistrationSource field to given value.

### HasRegistrationSource

`func (o *SugerOnBehalfRegistration) HasRegistrationSource() bool`

HasRegistrationSource returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


