# StructsCosellConfigInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CloudPartner** | Pointer to [**Partner**](Partner.md) |  | [optional] 
**CrmPartner** | Pointer to [**Partner**](Partner.md) |  | [optional] 
**Info** | Pointer to [**StructsCosellPairConfigInfo**](StructsCosellPairConfigInfo.md) |  | [optional] 

## Methods

### NewStructsCosellConfigInfo

`func NewStructsCosellConfigInfo() *StructsCosellConfigInfo`

NewStructsCosellConfigInfo instantiates a new StructsCosellConfigInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStructsCosellConfigInfoWithDefaults

`func NewStructsCosellConfigInfoWithDefaults() *StructsCosellConfigInfo`

NewStructsCosellConfigInfoWithDefaults instantiates a new StructsCosellConfigInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCloudPartner

`func (o *StructsCosellConfigInfo) GetCloudPartner() Partner`

GetCloudPartner returns the CloudPartner field if non-nil, zero value otherwise.

### GetCloudPartnerOk

`func (o *StructsCosellConfigInfo) GetCloudPartnerOk() (*Partner, bool)`

GetCloudPartnerOk returns a tuple with the CloudPartner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudPartner

`func (o *StructsCosellConfigInfo) SetCloudPartner(v Partner)`

SetCloudPartner sets CloudPartner field to given value.

### HasCloudPartner

`func (o *StructsCosellConfigInfo) HasCloudPartner() bool`

HasCloudPartner returns a boolean if a field has been set.

### GetCrmPartner

`func (o *StructsCosellConfigInfo) GetCrmPartner() Partner`

GetCrmPartner returns the CrmPartner field if non-nil, zero value otherwise.

### GetCrmPartnerOk

`func (o *StructsCosellConfigInfo) GetCrmPartnerOk() (*Partner, bool)`

GetCrmPartnerOk returns a tuple with the CrmPartner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrmPartner

`func (o *StructsCosellConfigInfo) SetCrmPartner(v Partner)`

SetCrmPartner sets CrmPartner field to given value.

### HasCrmPartner

`func (o *StructsCosellConfigInfo) HasCrmPartner() bool`

HasCrmPartner returns a boolean if a field has been set.

### GetInfo

`func (o *StructsCosellConfigInfo) GetInfo() StructsCosellPairConfigInfo`

GetInfo returns the Info field if non-nil, zero value otherwise.

### GetInfoOk

`func (o *StructsCosellConfigInfo) GetInfoOk() (*StructsCosellPairConfigInfo, bool)`

GetInfoOk returns a tuple with the Info field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfo

`func (o *StructsCosellConfigInfo) SetInfo(v StructsCosellPairConfigInfo)`

SetInfo sets Info field to given value.

### HasInfo

`func (o *StructsCosellConfigInfo) HasInfo() bool`

HasInfo returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


