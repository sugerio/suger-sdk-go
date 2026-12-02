# HubspotList

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | Pointer to **time.Time** |  | [optional] 
**CreatedById** | Pointer to **string** |  | [optional] 
**DeletedAt** | Pointer to **time.Time** |  | [optional] 
**FilterBranch** | Pointer to [**StructsHubspotListFilterBranch**](StructsHubspotListFilterBranch.md) | Required parameters when creating a list that processingType is DYNAMIC or SNAPSHOT | [optional] 
**FiltersUpdatedAt** | Pointer to **time.Time** |  | [optional] 
**ListId** | Pointer to **string** |  | [optional] 
**ListVersion** | Pointer to **int32** |  | [optional] 
**Name** | Pointer to **string** | Required parameters when creating a list | [optional] 
**ObjectTypeId** | Pointer to **string** | Required parameters when creating a list | [optional] 
**ProcessingStatus** | Pointer to **string** |  | [optional] 
**ProcessingType** | Pointer to **string** | Required parameters when creating a list | [optional] 
**Size** | Pointer to **int32** |  | [optional] 
**UpdatedAt** | Pointer to **time.Time** |  | [optional] 
**UpdatedById** | Pointer to **string** |  | [optional] 

## Methods

### NewHubspotList

`func NewHubspotList() *HubspotList`

NewHubspotList instantiates a new HubspotList object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHubspotListWithDefaults

`func NewHubspotListWithDefaults() *HubspotList`

NewHubspotListWithDefaults instantiates a new HubspotList object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *HubspotList) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *HubspotList) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *HubspotList) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *HubspotList) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetCreatedById

`func (o *HubspotList) GetCreatedById() string`

GetCreatedById returns the CreatedById field if non-nil, zero value otherwise.

### GetCreatedByIdOk

`func (o *HubspotList) GetCreatedByIdOk() (*string, bool)`

GetCreatedByIdOk returns a tuple with the CreatedById field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedById

`func (o *HubspotList) SetCreatedById(v string)`

SetCreatedById sets CreatedById field to given value.

### HasCreatedById

`func (o *HubspotList) HasCreatedById() bool`

HasCreatedById returns a boolean if a field has been set.

### GetDeletedAt

`func (o *HubspotList) GetDeletedAt() time.Time`

GetDeletedAt returns the DeletedAt field if non-nil, zero value otherwise.

### GetDeletedAtOk

`func (o *HubspotList) GetDeletedAtOk() (*time.Time, bool)`

GetDeletedAtOk returns a tuple with the DeletedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeletedAt

`func (o *HubspotList) SetDeletedAt(v time.Time)`

SetDeletedAt sets DeletedAt field to given value.

### HasDeletedAt

`func (o *HubspotList) HasDeletedAt() bool`

HasDeletedAt returns a boolean if a field has been set.

### GetFilterBranch

`func (o *HubspotList) GetFilterBranch() StructsHubspotListFilterBranch`

GetFilterBranch returns the FilterBranch field if non-nil, zero value otherwise.

### GetFilterBranchOk

`func (o *HubspotList) GetFilterBranchOk() (*StructsHubspotListFilterBranch, bool)`

GetFilterBranchOk returns a tuple with the FilterBranch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilterBranch

`func (o *HubspotList) SetFilterBranch(v StructsHubspotListFilterBranch)`

SetFilterBranch sets FilterBranch field to given value.

### HasFilterBranch

`func (o *HubspotList) HasFilterBranch() bool`

HasFilterBranch returns a boolean if a field has been set.

### GetFiltersUpdatedAt

`func (o *HubspotList) GetFiltersUpdatedAt() time.Time`

GetFiltersUpdatedAt returns the FiltersUpdatedAt field if non-nil, zero value otherwise.

### GetFiltersUpdatedAtOk

`func (o *HubspotList) GetFiltersUpdatedAtOk() (*time.Time, bool)`

GetFiltersUpdatedAtOk returns a tuple with the FiltersUpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFiltersUpdatedAt

`func (o *HubspotList) SetFiltersUpdatedAt(v time.Time)`

SetFiltersUpdatedAt sets FiltersUpdatedAt field to given value.

### HasFiltersUpdatedAt

`func (o *HubspotList) HasFiltersUpdatedAt() bool`

HasFiltersUpdatedAt returns a boolean if a field has been set.

### GetListId

`func (o *HubspotList) GetListId() string`

GetListId returns the ListId field if non-nil, zero value otherwise.

### GetListIdOk

`func (o *HubspotList) GetListIdOk() (*string, bool)`

GetListIdOk returns a tuple with the ListId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetListId

`func (o *HubspotList) SetListId(v string)`

SetListId sets ListId field to given value.

### HasListId

`func (o *HubspotList) HasListId() bool`

HasListId returns a boolean if a field has been set.

### GetListVersion

`func (o *HubspotList) GetListVersion() int32`

GetListVersion returns the ListVersion field if non-nil, zero value otherwise.

### GetListVersionOk

`func (o *HubspotList) GetListVersionOk() (*int32, bool)`

GetListVersionOk returns a tuple with the ListVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetListVersion

`func (o *HubspotList) SetListVersion(v int32)`

SetListVersion sets ListVersion field to given value.

### HasListVersion

`func (o *HubspotList) HasListVersion() bool`

HasListVersion returns a boolean if a field has been set.

### GetName

`func (o *HubspotList) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *HubspotList) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *HubspotList) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *HubspotList) HasName() bool`

HasName returns a boolean if a field has been set.

### GetObjectTypeId

`func (o *HubspotList) GetObjectTypeId() string`

GetObjectTypeId returns the ObjectTypeId field if non-nil, zero value otherwise.

### GetObjectTypeIdOk

`func (o *HubspotList) GetObjectTypeIdOk() (*string, bool)`

GetObjectTypeIdOk returns a tuple with the ObjectTypeId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObjectTypeId

`func (o *HubspotList) SetObjectTypeId(v string)`

SetObjectTypeId sets ObjectTypeId field to given value.

### HasObjectTypeId

`func (o *HubspotList) HasObjectTypeId() bool`

HasObjectTypeId returns a boolean if a field has been set.

### GetProcessingStatus

`func (o *HubspotList) GetProcessingStatus() string`

GetProcessingStatus returns the ProcessingStatus field if non-nil, zero value otherwise.

### GetProcessingStatusOk

`func (o *HubspotList) GetProcessingStatusOk() (*string, bool)`

GetProcessingStatusOk returns a tuple with the ProcessingStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessingStatus

`func (o *HubspotList) SetProcessingStatus(v string)`

SetProcessingStatus sets ProcessingStatus field to given value.

### HasProcessingStatus

`func (o *HubspotList) HasProcessingStatus() bool`

HasProcessingStatus returns a boolean if a field has been set.

### GetProcessingType

`func (o *HubspotList) GetProcessingType() string`

GetProcessingType returns the ProcessingType field if non-nil, zero value otherwise.

### GetProcessingTypeOk

`func (o *HubspotList) GetProcessingTypeOk() (*string, bool)`

GetProcessingTypeOk returns a tuple with the ProcessingType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessingType

`func (o *HubspotList) SetProcessingType(v string)`

SetProcessingType sets ProcessingType field to given value.

### HasProcessingType

`func (o *HubspotList) HasProcessingType() bool`

HasProcessingType returns a boolean if a field has been set.

### GetSize

`func (o *HubspotList) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *HubspotList) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *HubspotList) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *HubspotList) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *HubspotList) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *HubspotList) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *HubspotList) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *HubspotList) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUpdatedById

`func (o *HubspotList) GetUpdatedById() string`

GetUpdatedById returns the UpdatedById field if non-nil, zero value otherwise.

### GetUpdatedByIdOk

`func (o *HubspotList) GetUpdatedByIdOk() (*string, bool)`

GetUpdatedByIdOk returns a tuple with the UpdatedById field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedById

`func (o *HubspotList) SetUpdatedById(v string)`

SetUpdatedById sets UpdatedById field to given value.

### HasUpdatedById

`func (o *HubspotList) HasUpdatedById() bool`

HasUpdatedById returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


