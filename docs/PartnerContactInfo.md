# PartnerContactInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Contact** | Pointer to [**IdentityContact**](IdentityContact.md) | The identity contact | [optional] 
**PartnerCounts** | Pointer to **map[string]int32** | Referral counts per partner (e.g., {\&quot;AWS\&quot;: 3, \&quot;AZURE\&quot;: 1}) | [optional] 

## Methods

### NewPartnerContactInfo

`func NewPartnerContactInfo() *PartnerContactInfo`

NewPartnerContactInfo instantiates a new PartnerContactInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPartnerContactInfoWithDefaults

`func NewPartnerContactInfoWithDefaults() *PartnerContactInfo`

NewPartnerContactInfoWithDefaults instantiates a new PartnerContactInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContact

`func (o *PartnerContactInfo) GetContact() IdentityContact`

GetContact returns the Contact field if non-nil, zero value otherwise.

### GetContactOk

`func (o *PartnerContactInfo) GetContactOk() (*IdentityContact, bool)`

GetContactOk returns a tuple with the Contact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContact

`func (o *PartnerContactInfo) SetContact(v IdentityContact)`

SetContact sets Contact field to given value.

### HasContact

`func (o *PartnerContactInfo) HasContact() bool`

HasContact returns a boolean if a field has been set.

### GetPartnerCounts

`func (o *PartnerContactInfo) GetPartnerCounts() map[string]int32`

GetPartnerCounts returns the PartnerCounts field if non-nil, zero value otherwise.

### GetPartnerCountsOk

`func (o *PartnerContactInfo) GetPartnerCountsOk() (*map[string]int32, bool)`

GetPartnerCountsOk returns a tuple with the PartnerCounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerCounts

`func (o *PartnerContactInfo) SetPartnerCounts(v map[string]int32)`

SetPartnerCounts sets PartnerCounts field to given value.

### HasPartnerCounts

`func (o *PartnerContactInfo) HasPartnerCounts() bool`

HasPartnerCounts returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


