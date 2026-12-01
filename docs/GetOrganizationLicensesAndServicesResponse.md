# GetOrganizationLicensesAndServicesResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Licenses** | Pointer to [**[]LicenseView**](LicenseView.md) |  | [optional] 
**OrganizationId** | Pointer to **string** |  | [optional] 
**Services** | Pointer to [**[]OrganizationServiceView**](OrganizationServiceView.md) |  | [optional] 
**SugerContacts** | Pointer to [**SugerContacts**](SugerContacts.md) |  | [optional] 

## Methods

### NewGetOrganizationLicensesAndServicesResponse

`func NewGetOrganizationLicensesAndServicesResponse() *GetOrganizationLicensesAndServicesResponse`

NewGetOrganizationLicensesAndServicesResponse instantiates a new GetOrganizationLicensesAndServicesResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetOrganizationLicensesAndServicesResponseWithDefaults

`func NewGetOrganizationLicensesAndServicesResponseWithDefaults() *GetOrganizationLicensesAndServicesResponse`

NewGetOrganizationLicensesAndServicesResponseWithDefaults instantiates a new GetOrganizationLicensesAndServicesResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLicenses

`func (o *GetOrganizationLicensesAndServicesResponse) GetLicenses() []LicenseView`

GetLicenses returns the Licenses field if non-nil, zero value otherwise.

### GetLicensesOk

`func (o *GetOrganizationLicensesAndServicesResponse) GetLicensesOk() (*[]LicenseView, bool)`

GetLicensesOk returns a tuple with the Licenses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLicenses

`func (o *GetOrganizationLicensesAndServicesResponse) SetLicenses(v []LicenseView)`

SetLicenses sets Licenses field to given value.

### HasLicenses

`func (o *GetOrganizationLicensesAndServicesResponse) HasLicenses() bool`

HasLicenses returns a boolean if a field has been set.

### GetOrganizationId

`func (o *GetOrganizationLicensesAndServicesResponse) GetOrganizationId() string`

GetOrganizationId returns the OrganizationId field if non-nil, zero value otherwise.

### GetOrganizationIdOk

`func (o *GetOrganizationLicensesAndServicesResponse) GetOrganizationIdOk() (*string, bool)`

GetOrganizationIdOk returns a tuple with the OrganizationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationId

`func (o *GetOrganizationLicensesAndServicesResponse) SetOrganizationId(v string)`

SetOrganizationId sets OrganizationId field to given value.

### HasOrganizationId

`func (o *GetOrganizationLicensesAndServicesResponse) HasOrganizationId() bool`

HasOrganizationId returns a boolean if a field has been set.

### GetServices

`func (o *GetOrganizationLicensesAndServicesResponse) GetServices() []OrganizationServiceView`

GetServices returns the Services field if non-nil, zero value otherwise.

### GetServicesOk

`func (o *GetOrganizationLicensesAndServicesResponse) GetServicesOk() (*[]OrganizationServiceView, bool)`

GetServicesOk returns a tuple with the Services field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServices

`func (o *GetOrganizationLicensesAndServicesResponse) SetServices(v []OrganizationServiceView)`

SetServices sets Services field to given value.

### HasServices

`func (o *GetOrganizationLicensesAndServicesResponse) HasServices() bool`

HasServices returns a boolean if a field has been set.

### GetSugerContacts

`func (o *GetOrganizationLicensesAndServicesResponse) GetSugerContacts() SugerContacts`

GetSugerContacts returns the SugerContacts field if non-nil, zero value otherwise.

### GetSugerContactsOk

`func (o *GetOrganizationLicensesAndServicesResponse) GetSugerContactsOk() (*SugerContacts, bool)`

GetSugerContactsOk returns a tuple with the SugerContacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSugerContacts

`func (o *GetOrganizationLicensesAndServicesResponse) SetSugerContacts(v SugerContacts)`

SetSugerContacts sets SugerContacts field to given value.

### HasSugerContacts

`func (o *GetOrganizationLicensesAndServicesResponse) HasSugerContacts() bool`

HasSugerContacts returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


