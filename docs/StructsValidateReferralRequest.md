# StructsValidateReferralRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Opportunity** | Pointer to **map[string]interface{}** | Opportunity is the bare partner opportunity, not a whole referral: the info.aceOpportunityV2 value (AWS), info.createMicrosoftReferralRequest (AZURE) or info.gcpOpportunityV2 (GCP). | [optional] 
**Partner** | Pointer to **string** | Partner is the cloud marketplace partner: \&quot;AWS\&quot;, \&quot;GCP\&quot;, or \&quot;AZURE\&quot;. | [optional] 
**ReferralId** | Pointer to **string** | ReferralID is the referral being validated, set only when validating an update to an existing referral. It is excluded from the same-title duplicate check, which would otherwise always report the referral under validation as its own duplicate: same organization, same partner, identical title, not yet concluded. Leave empty when validating a referral that does not exist yet. | [optional] 

## Methods

### NewStructsValidateReferralRequest

`func NewStructsValidateReferralRequest() *StructsValidateReferralRequest`

NewStructsValidateReferralRequest instantiates a new StructsValidateReferralRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStructsValidateReferralRequestWithDefaults

`func NewStructsValidateReferralRequestWithDefaults() *StructsValidateReferralRequest`

NewStructsValidateReferralRequestWithDefaults instantiates a new StructsValidateReferralRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOpportunity

`func (o *StructsValidateReferralRequest) GetOpportunity() map[string]interface{}`

GetOpportunity returns the Opportunity field if non-nil, zero value otherwise.

### GetOpportunityOk

`func (o *StructsValidateReferralRequest) GetOpportunityOk() (*map[string]interface{}, bool)`

GetOpportunityOk returns a tuple with the Opportunity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpportunity

`func (o *StructsValidateReferralRequest) SetOpportunity(v map[string]interface{})`

SetOpportunity sets Opportunity field to given value.

### HasOpportunity

`func (o *StructsValidateReferralRequest) HasOpportunity() bool`

HasOpportunity returns a boolean if a field has been set.

### GetPartner

`func (o *StructsValidateReferralRequest) GetPartner() string`

GetPartner returns the Partner field if non-nil, zero value otherwise.

### GetPartnerOk

`func (o *StructsValidateReferralRequest) GetPartnerOk() (*string, bool)`

GetPartnerOk returns a tuple with the Partner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartner

`func (o *StructsValidateReferralRequest) SetPartner(v string)`

SetPartner sets Partner field to given value.

### HasPartner

`func (o *StructsValidateReferralRequest) HasPartner() bool`

HasPartner returns a boolean if a field has been set.

### GetReferralId

`func (o *StructsValidateReferralRequest) GetReferralId() string`

GetReferralId returns the ReferralId field if non-nil, zero value otherwise.

### GetReferralIdOk

`func (o *StructsValidateReferralRequest) GetReferralIdOk() (*string, bool)`

GetReferralIdOk returns a tuple with the ReferralId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferralId

`func (o *StructsValidateReferralRequest) SetReferralId(v string)`

SetReferralId sets ReferralId field to given value.

### HasReferralId

`func (o *StructsValidateReferralRequest) HasReferralId() bool`

HasReferralId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


