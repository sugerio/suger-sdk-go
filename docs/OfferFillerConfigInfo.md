# OfferFillerConfigInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**From** | Pointer to [**Partner**](Partner.md) |  | [optional] 
**MappingInfo** | Pointer to [**OfferFillerFieldMappingInfo**](OfferFillerFieldMappingInfo.md) |  | [optional] 
**TargetObject** | Pointer to [**OfferTargetObject**](OfferTargetObject.md) | Empty &#x3D;&#x3D; OfferTargetObject_OFFER | [optional] 
**To** | Pointer to [**Partner**](Partner.md) |  | [optional] 

## Methods

### NewOfferFillerConfigInfo

`func NewOfferFillerConfigInfo() *OfferFillerConfigInfo`

NewOfferFillerConfigInfo instantiates a new OfferFillerConfigInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOfferFillerConfigInfoWithDefaults

`func NewOfferFillerConfigInfoWithDefaults() *OfferFillerConfigInfo`

NewOfferFillerConfigInfoWithDefaults instantiates a new OfferFillerConfigInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFrom

`func (o *OfferFillerConfigInfo) GetFrom() Partner`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *OfferFillerConfigInfo) GetFromOk() (*Partner, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *OfferFillerConfigInfo) SetFrom(v Partner)`

SetFrom sets From field to given value.

### HasFrom

`func (o *OfferFillerConfigInfo) HasFrom() bool`

HasFrom returns a boolean if a field has been set.

### GetMappingInfo

`func (o *OfferFillerConfigInfo) GetMappingInfo() OfferFillerFieldMappingInfo`

GetMappingInfo returns the MappingInfo field if non-nil, zero value otherwise.

### GetMappingInfoOk

`func (o *OfferFillerConfigInfo) GetMappingInfoOk() (*OfferFillerFieldMappingInfo, bool)`

GetMappingInfoOk returns a tuple with the MappingInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMappingInfo

`func (o *OfferFillerConfigInfo) SetMappingInfo(v OfferFillerFieldMappingInfo)`

SetMappingInfo sets MappingInfo field to given value.

### HasMappingInfo

`func (o *OfferFillerConfigInfo) HasMappingInfo() bool`

HasMappingInfo returns a boolean if a field has been set.

### GetTargetObject

`func (o *OfferFillerConfigInfo) GetTargetObject() OfferTargetObject`

GetTargetObject returns the TargetObject field if non-nil, zero value otherwise.

### GetTargetObjectOk

`func (o *OfferFillerConfigInfo) GetTargetObjectOk() (*OfferTargetObject, bool)`

GetTargetObjectOk returns a tuple with the TargetObject field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetObject

`func (o *OfferFillerConfigInfo) SetTargetObject(v OfferTargetObject)`

SetTargetObject sets TargetObject field to given value.

### HasTargetObject

`func (o *OfferFillerConfigInfo) HasTargetObject() bool`

HasTargetObject returns a boolean if a field has been set.

### GetTo

`func (o *OfferFillerConfigInfo) GetTo() Partner`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *OfferFillerConfigInfo) GetToOk() (*Partner, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *OfferFillerConfigInfo) SetTo(v Partner)`

SetTo sets To field to given value.

### HasTo

`func (o *OfferFillerConfigInfo) HasTo() bool`

HasTo returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


