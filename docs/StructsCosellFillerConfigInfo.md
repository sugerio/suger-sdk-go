# StructsCosellFillerConfigInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**From** | Pointer to [**Partner**](Partner.md) | From specifies the source partner system from which data originates | [optional] 
**LastModifyTime** | Pointer to **time.Time** | LastModifyTime is the last modify time of the from-to configuration. | [optional] 
**MappingInfo** | Pointer to [**StructsCosellFillerFieldMappingInfo**](StructsCosellFillerFieldMappingInfo.md) | MappingInfo contains the detailed field mappings, sync rules, and automation settings that control how data is transformed between the partner systems | [optional] 
**To** | Pointer to [**Partner**](Partner.md) | To specifies the destination partner system to which data will be synchronized | [optional] 
**Version** | Pointer to **string** | Version indicates the configuration schema version for backward compatibility. The default value is an empty string. | [optional] 

## Methods

### NewStructsCosellFillerConfigInfo

`func NewStructsCosellFillerConfigInfo() *StructsCosellFillerConfigInfo`

NewStructsCosellFillerConfigInfo instantiates a new StructsCosellFillerConfigInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStructsCosellFillerConfigInfoWithDefaults

`func NewStructsCosellFillerConfigInfoWithDefaults() *StructsCosellFillerConfigInfo`

NewStructsCosellFillerConfigInfoWithDefaults instantiates a new StructsCosellFillerConfigInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFrom

`func (o *StructsCosellFillerConfigInfo) GetFrom() Partner`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *StructsCosellFillerConfigInfo) GetFromOk() (*Partner, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *StructsCosellFillerConfigInfo) SetFrom(v Partner)`

SetFrom sets From field to given value.

### HasFrom

`func (o *StructsCosellFillerConfigInfo) HasFrom() bool`

HasFrom returns a boolean if a field has been set.

### GetLastModifyTime

`func (o *StructsCosellFillerConfigInfo) GetLastModifyTime() time.Time`

GetLastModifyTime returns the LastModifyTime field if non-nil, zero value otherwise.

### GetLastModifyTimeOk

`func (o *StructsCosellFillerConfigInfo) GetLastModifyTimeOk() (*time.Time, bool)`

GetLastModifyTimeOk returns a tuple with the LastModifyTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastModifyTime

`func (o *StructsCosellFillerConfigInfo) SetLastModifyTime(v time.Time)`

SetLastModifyTime sets LastModifyTime field to given value.

### HasLastModifyTime

`func (o *StructsCosellFillerConfigInfo) HasLastModifyTime() bool`

HasLastModifyTime returns a boolean if a field has been set.

### GetMappingInfo

`func (o *StructsCosellFillerConfigInfo) GetMappingInfo() StructsCosellFillerFieldMappingInfo`

GetMappingInfo returns the MappingInfo field if non-nil, zero value otherwise.

### GetMappingInfoOk

`func (o *StructsCosellFillerConfigInfo) GetMappingInfoOk() (*StructsCosellFillerFieldMappingInfo, bool)`

GetMappingInfoOk returns a tuple with the MappingInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMappingInfo

`func (o *StructsCosellFillerConfigInfo) SetMappingInfo(v StructsCosellFillerFieldMappingInfo)`

SetMappingInfo sets MappingInfo field to given value.

### HasMappingInfo

`func (o *StructsCosellFillerConfigInfo) HasMappingInfo() bool`

HasMappingInfo returns a boolean if a field has been set.

### GetTo

`func (o *StructsCosellFillerConfigInfo) GetTo() Partner`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *StructsCosellFillerConfigInfo) GetToOk() (*Partner, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *StructsCosellFillerConfigInfo) SetTo(v Partner)`

SetTo sets To field to given value.

### HasTo

`func (o *StructsCosellFillerConfigInfo) HasTo() bool`

HasTo returns a boolean if a field has been set.

### GetVersion

`func (o *StructsCosellFillerConfigInfo) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *StructsCosellFillerConfigInfo) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *StructsCosellFillerConfigInfo) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *StructsCosellFillerConfigInfo) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


