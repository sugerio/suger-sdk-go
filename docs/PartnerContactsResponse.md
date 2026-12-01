# PartnerContactsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CompanyDomain** | Pointer to **string** | The buyer company domain used for the query | [optional] 
**Contacts** | Pointer to [**[]PartnerContactInfo**](PartnerContactInfo.md) | Partner contacts with their referral counts per partner | [optional] 

## Methods

### NewPartnerContactsResponse

`func NewPartnerContactsResponse() *PartnerContactsResponse`

NewPartnerContactsResponse instantiates a new PartnerContactsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPartnerContactsResponseWithDefaults

`func NewPartnerContactsResponseWithDefaults() *PartnerContactsResponse`

NewPartnerContactsResponseWithDefaults instantiates a new PartnerContactsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompanyDomain

`func (o *PartnerContactsResponse) GetCompanyDomain() string`

GetCompanyDomain returns the CompanyDomain field if non-nil, zero value otherwise.

### GetCompanyDomainOk

`func (o *PartnerContactsResponse) GetCompanyDomainOk() (*string, bool)`

GetCompanyDomainOk returns a tuple with the CompanyDomain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanyDomain

`func (o *PartnerContactsResponse) SetCompanyDomain(v string)`

SetCompanyDomain sets CompanyDomain field to given value.

### HasCompanyDomain

`func (o *PartnerContactsResponse) HasCompanyDomain() bool`

HasCompanyDomain returns a boolean if a field has been set.

### GetContacts

`func (o *PartnerContactsResponse) GetContacts() []PartnerContactInfo`

GetContacts returns the Contacts field if non-nil, zero value otherwise.

### GetContactsOk

`func (o *PartnerContactsResponse) GetContactsOk() (*[]PartnerContactInfo, bool)`

GetContactsOk returns a tuple with the Contacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContacts

`func (o *PartnerContactsResponse) SetContacts(v []PartnerContactInfo)`

SetContacts sets Contacts field to given value.

### HasContacts

`func (o *PartnerContactsResponse) HasContacts() bool`

HasContacts returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


