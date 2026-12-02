# StructsValidateReferralResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DuplicateOpenReferrals** | Pointer to [**[]DuplicateOpenReferral**](DuplicateOpenReferral.md) | DuplicateOpenReferrals lists existing referrals in the same organization and for the same partner whose normalised title matches and whose status is not yet concluded.  It does not affect Valid and does not block creation. Two referrals can legitimately share a title — a renewal, or a phased project — so blocking outright would stand in the way of real work. This informs the seller and leaves the decision to them. The field is additive, so existing consumers ignore it. | [optional] 
**Errors** | Pointer to [**[]StructsValidateReferralFieldError**](StructsValidateReferralFieldError.md) |  | [optional] 
**NormalizedOpportunity** | Pointer to **map[string]interface{}** | NormalizedOpportunity is the opportunity after the partner validator&#39;s own normalisation -- the payload the partner would actually receive.  The validators silently DROP values they cannot accept and raise no error for any of it: an AWS account ID failing the pattern is blanked, additional comments over 255 characters are truncated, an unparseable SoftwareRevenue amount or date is blanked, and the whole SoftwareRevenue block is dropped unless the org&#39;s ACE partner type is ISV Accelerator or SaaS Revenue Recognition (cosell/aws/create_referral_validator.go:635-643, :769-789, applySoftwareRevenueRules). So a caller that shows the pre-validation payload shows values that will never arrive, with nothing to indicate it.  The handler already computes this -- Validate mutates the opportunity in place -- and used to throw it away. Additive: existing consumers ignore it. | [optional] 
**Valid** | Pointer to **bool** |  | [optional] 

## Methods

### NewStructsValidateReferralResponse

`func NewStructsValidateReferralResponse() *StructsValidateReferralResponse`

NewStructsValidateReferralResponse instantiates a new StructsValidateReferralResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStructsValidateReferralResponseWithDefaults

`func NewStructsValidateReferralResponseWithDefaults() *StructsValidateReferralResponse`

NewStructsValidateReferralResponseWithDefaults instantiates a new StructsValidateReferralResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDuplicateOpenReferrals

`func (o *StructsValidateReferralResponse) GetDuplicateOpenReferrals() []DuplicateOpenReferral`

GetDuplicateOpenReferrals returns the DuplicateOpenReferrals field if non-nil, zero value otherwise.

### GetDuplicateOpenReferralsOk

`func (o *StructsValidateReferralResponse) GetDuplicateOpenReferralsOk() (*[]DuplicateOpenReferral, bool)`

GetDuplicateOpenReferralsOk returns a tuple with the DuplicateOpenReferrals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuplicateOpenReferrals

`func (o *StructsValidateReferralResponse) SetDuplicateOpenReferrals(v []DuplicateOpenReferral)`

SetDuplicateOpenReferrals sets DuplicateOpenReferrals field to given value.

### HasDuplicateOpenReferrals

`func (o *StructsValidateReferralResponse) HasDuplicateOpenReferrals() bool`

HasDuplicateOpenReferrals returns a boolean if a field has been set.

### GetErrors

`func (o *StructsValidateReferralResponse) GetErrors() []StructsValidateReferralFieldError`

GetErrors returns the Errors field if non-nil, zero value otherwise.

### GetErrorsOk

`func (o *StructsValidateReferralResponse) GetErrorsOk() (*[]StructsValidateReferralFieldError, bool)`

GetErrorsOk returns a tuple with the Errors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrors

`func (o *StructsValidateReferralResponse) SetErrors(v []StructsValidateReferralFieldError)`

SetErrors sets Errors field to given value.

### HasErrors

`func (o *StructsValidateReferralResponse) HasErrors() bool`

HasErrors returns a boolean if a field has been set.

### GetNormalizedOpportunity

`func (o *StructsValidateReferralResponse) GetNormalizedOpportunity() map[string]interface{}`

GetNormalizedOpportunity returns the NormalizedOpportunity field if non-nil, zero value otherwise.

### GetNormalizedOpportunityOk

`func (o *StructsValidateReferralResponse) GetNormalizedOpportunityOk() (*map[string]interface{}, bool)`

GetNormalizedOpportunityOk returns a tuple with the NormalizedOpportunity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNormalizedOpportunity

`func (o *StructsValidateReferralResponse) SetNormalizedOpportunity(v map[string]interface{})`

SetNormalizedOpportunity sets NormalizedOpportunity field to given value.

### HasNormalizedOpportunity

`func (o *StructsValidateReferralResponse) HasNormalizedOpportunity() bool`

HasNormalizedOpportunity returns a boolean if a field has been set.

### GetValid

`func (o *StructsValidateReferralResponse) GetValid() bool`

GetValid returns the Valid field if non-nil, zero value otherwise.

### GetValidOk

`func (o *StructsValidateReferralResponse) GetValidOk() (*bool, bool)`

GetValidOk returns a tuple with the Valid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValid

`func (o *StructsValidateReferralResponse) SetValid(v bool)`

SetValid sets Valid field to given value.

### HasValid

`func (o *StructsValidateReferralResponse) HasValid() bool`

HasValid returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


