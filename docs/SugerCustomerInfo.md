# SugerCustomerInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Address** | Pointer to [**SugerAddress**](SugerAddress.md) |  | [optional] 
**CompanyName** | Pointer to **string** |  | [optional] 
**Contact** | Pointer to [**SugerCustomerContact**](SugerCustomerContact.md) | Contact is the person at the customer the deal is about. Like the rest of CustomerInfo it is on every copy and the Seller copy is the source of truth. It is shown in notifications but is never a recipient, and it is never sent to a cloud marketplace. | [optional] 
**Country** | Pointer to **string** | Country is the ISO 3166-1 alpha-2 country code (e.g., \&quot;US\&quot;, \&quot;CA\&quot;, \&quot;GB\&quot;). | [optional] 
**Industry** | Pointer to **string** |  | [optional] 
**Website** | Pointer to **string** |  | [optional] 

## Methods

### NewSugerCustomerInfo

`func NewSugerCustomerInfo() *SugerCustomerInfo`

NewSugerCustomerInfo instantiates a new SugerCustomerInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSugerCustomerInfoWithDefaults

`func NewSugerCustomerInfoWithDefaults() *SugerCustomerInfo`

NewSugerCustomerInfoWithDefaults instantiates a new SugerCustomerInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAddress

`func (o *SugerCustomerInfo) GetAddress() SugerAddress`

GetAddress returns the Address field if non-nil, zero value otherwise.

### GetAddressOk

`func (o *SugerCustomerInfo) GetAddressOk() (*SugerAddress, bool)`

GetAddressOk returns a tuple with the Address field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress

`func (o *SugerCustomerInfo) SetAddress(v SugerAddress)`

SetAddress sets Address field to given value.

### HasAddress

`func (o *SugerCustomerInfo) HasAddress() bool`

HasAddress returns a boolean if a field has been set.

### GetCompanyName

`func (o *SugerCustomerInfo) GetCompanyName() string`

GetCompanyName returns the CompanyName field if non-nil, zero value otherwise.

### GetCompanyNameOk

`func (o *SugerCustomerInfo) GetCompanyNameOk() (*string, bool)`

GetCompanyNameOk returns a tuple with the CompanyName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanyName

`func (o *SugerCustomerInfo) SetCompanyName(v string)`

SetCompanyName sets CompanyName field to given value.

### HasCompanyName

`func (o *SugerCustomerInfo) HasCompanyName() bool`

HasCompanyName returns a boolean if a field has been set.

### GetContact

`func (o *SugerCustomerInfo) GetContact() SugerCustomerContact`

GetContact returns the Contact field if non-nil, zero value otherwise.

### GetContactOk

`func (o *SugerCustomerInfo) GetContactOk() (*SugerCustomerContact, bool)`

GetContactOk returns a tuple with the Contact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContact

`func (o *SugerCustomerInfo) SetContact(v SugerCustomerContact)`

SetContact sets Contact field to given value.

### HasContact

`func (o *SugerCustomerInfo) HasContact() bool`

HasContact returns a boolean if a field has been set.

### GetCountry

`func (o *SugerCustomerInfo) GetCountry() string`

GetCountry returns the Country field if non-nil, zero value otherwise.

### GetCountryOk

`func (o *SugerCustomerInfo) GetCountryOk() (*string, bool)`

GetCountryOk returns a tuple with the Country field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountry

`func (o *SugerCustomerInfo) SetCountry(v string)`

SetCountry sets Country field to given value.

### HasCountry

`func (o *SugerCustomerInfo) HasCountry() bool`

HasCountry returns a boolean if a field has been set.

### GetIndustry

`func (o *SugerCustomerInfo) GetIndustry() string`

GetIndustry returns the Industry field if non-nil, zero value otherwise.

### GetIndustryOk

`func (o *SugerCustomerInfo) GetIndustryOk() (*string, bool)`

GetIndustryOk returns a tuple with the Industry field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndustry

`func (o *SugerCustomerInfo) SetIndustry(v string)`

SetIndustry sets Industry field to given value.

### HasIndustry

`func (o *SugerCustomerInfo) HasIndustry() bool`

HasIndustry returns a boolean if a field has been set.

### GetWebsite

`func (o *SugerCustomerInfo) GetWebsite() string`

GetWebsite returns the Website field if non-nil, zero value otherwise.

### GetWebsiteOk

`func (o *SugerCustomerInfo) GetWebsiteOk() (*string, bool)`

GetWebsiteOk returns a tuple with the Website field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebsite

`func (o *SugerCustomerInfo) SetWebsite(v string)`

SetWebsite sets Website field to given value.

### HasWebsite

`func (o *SugerCustomerInfo) HasWebsite() bool`

HasWebsite returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


