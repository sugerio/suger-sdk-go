# OracleMarketplaceBuyer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CompanyName** | Pointer to **string** | CompanyName is the buyer&#39;s company name. | [optional] 
**PrimaryContact** | Pointer to [**OracleContact**](OracleContact.md) | PrimaryContact is the buyer&#39;s primary contact. | [optional] 
**TenancyOCID** | Pointer to **string** | TenancyOCID is the buyer&#39;s tenancy OCID (Offer.buyerCompartmentId). | [optional] 

## Methods

### NewOracleMarketplaceBuyer

`func NewOracleMarketplaceBuyer() *OracleMarketplaceBuyer`

NewOracleMarketplaceBuyer instantiates a new OracleMarketplaceBuyer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOracleMarketplaceBuyerWithDefaults

`func NewOracleMarketplaceBuyerWithDefaults() *OracleMarketplaceBuyer`

NewOracleMarketplaceBuyerWithDefaults instantiates a new OracleMarketplaceBuyer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompanyName

`func (o *OracleMarketplaceBuyer) GetCompanyName() string`

GetCompanyName returns the CompanyName field if non-nil, zero value otherwise.

### GetCompanyNameOk

`func (o *OracleMarketplaceBuyer) GetCompanyNameOk() (*string, bool)`

GetCompanyNameOk returns a tuple with the CompanyName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanyName

`func (o *OracleMarketplaceBuyer) SetCompanyName(v string)`

SetCompanyName sets CompanyName field to given value.

### HasCompanyName

`func (o *OracleMarketplaceBuyer) HasCompanyName() bool`

HasCompanyName returns a boolean if a field has been set.

### GetPrimaryContact

`func (o *OracleMarketplaceBuyer) GetPrimaryContact() OracleContact`

GetPrimaryContact returns the PrimaryContact field if non-nil, zero value otherwise.

### GetPrimaryContactOk

`func (o *OracleMarketplaceBuyer) GetPrimaryContactOk() (*OracleContact, bool)`

GetPrimaryContactOk returns a tuple with the PrimaryContact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrimaryContact

`func (o *OracleMarketplaceBuyer) SetPrimaryContact(v OracleContact)`

SetPrimaryContact sets PrimaryContact field to given value.

### HasPrimaryContact

`func (o *OracleMarketplaceBuyer) HasPrimaryContact() bool`

HasPrimaryContact returns a boolean if a field has been set.

### GetTenancyOCID

`func (o *OracleMarketplaceBuyer) GetTenancyOCID() string`

GetTenancyOCID returns the TenancyOCID field if non-nil, zero value otherwise.

### GetTenancyOCIDOk

`func (o *OracleMarketplaceBuyer) GetTenancyOCIDOk() (*string, bool)`

GetTenancyOCIDOk returns a tuple with the TenancyOCID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenancyOCID

`func (o *OracleMarketplaceBuyer) SetTenancyOCID(v string)`

SetTenancyOCID sets TenancyOCID field to given value.

### HasTenancyOCID

`func (o *OracleMarketplaceBuyer) HasTenancyOCID() bool`

HasTenancyOCID returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


