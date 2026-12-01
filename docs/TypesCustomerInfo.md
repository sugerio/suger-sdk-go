# TypesCustomerInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Contact** | Pointer to [**TypesGCPCustomerContact**](TypesGCPCustomerContact.md) |  | [optional] 
**CustomerDetails** | Pointer to [**TypesCustomerDetails**](TypesCustomerDetails.md) |  | [optional] 
**Region** | Pointer to **string** |  | [optional] 

## Methods

### NewTypesCustomerInfo

`func NewTypesCustomerInfo() *TypesCustomerInfo`

NewTypesCustomerInfo instantiates a new TypesCustomerInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTypesCustomerInfoWithDefaults

`func NewTypesCustomerInfoWithDefaults() *TypesCustomerInfo`

NewTypesCustomerInfoWithDefaults instantiates a new TypesCustomerInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContact

`func (o *TypesCustomerInfo) GetContact() TypesGCPCustomerContact`

GetContact returns the Contact field if non-nil, zero value otherwise.

### GetContactOk

`func (o *TypesCustomerInfo) GetContactOk() (*TypesGCPCustomerContact, bool)`

GetContactOk returns a tuple with the Contact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContact

`func (o *TypesCustomerInfo) SetContact(v TypesGCPCustomerContact)`

SetContact sets Contact field to given value.

### HasContact

`func (o *TypesCustomerInfo) HasContact() bool`

HasContact returns a boolean if a field has been set.

### GetCustomerDetails

`func (o *TypesCustomerInfo) GetCustomerDetails() TypesCustomerDetails`

GetCustomerDetails returns the CustomerDetails field if non-nil, zero value otherwise.

### GetCustomerDetailsOk

`func (o *TypesCustomerInfo) GetCustomerDetailsOk() (*TypesCustomerDetails, bool)`

GetCustomerDetailsOk returns a tuple with the CustomerDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerDetails

`func (o *TypesCustomerInfo) SetCustomerDetails(v TypesCustomerDetails)`

SetCustomerDetails sets CustomerDetails field to given value.

### HasCustomerDetails

`func (o *TypesCustomerInfo) HasCustomerDetails() bool`

HasCustomerDetails returns a boolean if a field has been set.

### GetRegion

`func (o *TypesCustomerInfo) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *TypesCustomerInfo) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *TypesCustomerInfo) SetRegion(v string)`

SetRegion sets Region field to given value.

### HasRegion

`func (o *TypesCustomerInfo) HasRegion() bool`

HasRegion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


