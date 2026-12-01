# OrganizationServiceView

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Available** | Pointer to **bool** |  | [optional] 
**DisplayName** | Pointer to **string** |  | [optional] 
**Enabled** | Pointer to **bool** |  | [optional] 
**Id** | Pointer to [**StructsServiceID**](StructsServiceID.md) |  | [optional] 
**OverQuota** | Pointer to **int32** |  | [optional] 
**Quota** | Pointer to **int32** |  | [optional] 
**QuotaBearing** | Pointer to **bool** |  | [optional] 
**QuotaUnit** | Pointer to [**StructsQuotaUnit**](StructsQuotaUnit.md) |  | [optional] 
**Quotas** | Pointer to [**[]ProfessionalServicesQuotaPeriodView**](ProfessionalServicesQuotaPeriodView.md) |  | [optional] 
**Remaining** | Pointer to **int32** |  | [optional] 
**UsageMtd** | Pointer to **int32** |  | [optional] 

## Methods

### NewOrganizationServiceView

`func NewOrganizationServiceView() *OrganizationServiceView`

NewOrganizationServiceView instantiates a new OrganizationServiceView object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrganizationServiceViewWithDefaults

`func NewOrganizationServiceViewWithDefaults() *OrganizationServiceView`

NewOrganizationServiceViewWithDefaults instantiates a new OrganizationServiceView object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAvailable

`func (o *OrganizationServiceView) GetAvailable() bool`

GetAvailable returns the Available field if non-nil, zero value otherwise.

### GetAvailableOk

`func (o *OrganizationServiceView) GetAvailableOk() (*bool, bool)`

GetAvailableOk returns a tuple with the Available field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvailable

`func (o *OrganizationServiceView) SetAvailable(v bool)`

SetAvailable sets Available field to given value.

### HasAvailable

`func (o *OrganizationServiceView) HasAvailable() bool`

HasAvailable returns a boolean if a field has been set.

### GetDisplayName

`func (o *OrganizationServiceView) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *OrganizationServiceView) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *OrganizationServiceView) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *OrganizationServiceView) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetEnabled

`func (o *OrganizationServiceView) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *OrganizationServiceView) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *OrganizationServiceView) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *OrganizationServiceView) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetId

`func (o *OrganizationServiceView) GetId() StructsServiceID`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OrganizationServiceView) GetIdOk() (*StructsServiceID, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OrganizationServiceView) SetId(v StructsServiceID)`

SetId sets Id field to given value.

### HasId

`func (o *OrganizationServiceView) HasId() bool`

HasId returns a boolean if a field has been set.

### GetOverQuota

`func (o *OrganizationServiceView) GetOverQuota() int32`

GetOverQuota returns the OverQuota field if non-nil, zero value otherwise.

### GetOverQuotaOk

`func (o *OrganizationServiceView) GetOverQuotaOk() (*int32, bool)`

GetOverQuotaOk returns a tuple with the OverQuota field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverQuota

`func (o *OrganizationServiceView) SetOverQuota(v int32)`

SetOverQuota sets OverQuota field to given value.

### HasOverQuota

`func (o *OrganizationServiceView) HasOverQuota() bool`

HasOverQuota returns a boolean if a field has been set.

### GetQuota

`func (o *OrganizationServiceView) GetQuota() int32`

GetQuota returns the Quota field if non-nil, zero value otherwise.

### GetQuotaOk

`func (o *OrganizationServiceView) GetQuotaOk() (*int32, bool)`

GetQuotaOk returns a tuple with the Quota field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuota

`func (o *OrganizationServiceView) SetQuota(v int32)`

SetQuota sets Quota field to given value.

### HasQuota

`func (o *OrganizationServiceView) HasQuota() bool`

HasQuota returns a boolean if a field has been set.

### GetQuotaBearing

`func (o *OrganizationServiceView) GetQuotaBearing() bool`

GetQuotaBearing returns the QuotaBearing field if non-nil, zero value otherwise.

### GetQuotaBearingOk

`func (o *OrganizationServiceView) GetQuotaBearingOk() (*bool, bool)`

GetQuotaBearingOk returns a tuple with the QuotaBearing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuotaBearing

`func (o *OrganizationServiceView) SetQuotaBearing(v bool)`

SetQuotaBearing sets QuotaBearing field to given value.

### HasQuotaBearing

`func (o *OrganizationServiceView) HasQuotaBearing() bool`

HasQuotaBearing returns a boolean if a field has been set.

### GetQuotaUnit

`func (o *OrganizationServiceView) GetQuotaUnit() StructsQuotaUnit`

GetQuotaUnit returns the QuotaUnit field if non-nil, zero value otherwise.

### GetQuotaUnitOk

`func (o *OrganizationServiceView) GetQuotaUnitOk() (*StructsQuotaUnit, bool)`

GetQuotaUnitOk returns a tuple with the QuotaUnit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuotaUnit

`func (o *OrganizationServiceView) SetQuotaUnit(v StructsQuotaUnit)`

SetQuotaUnit sets QuotaUnit field to given value.

### HasQuotaUnit

`func (o *OrganizationServiceView) HasQuotaUnit() bool`

HasQuotaUnit returns a boolean if a field has been set.

### GetQuotas

`func (o *OrganizationServiceView) GetQuotas() []ProfessionalServicesQuotaPeriodView`

GetQuotas returns the Quotas field if non-nil, zero value otherwise.

### GetQuotasOk

`func (o *OrganizationServiceView) GetQuotasOk() (*[]ProfessionalServicesQuotaPeriodView, bool)`

GetQuotasOk returns a tuple with the Quotas field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuotas

`func (o *OrganizationServiceView) SetQuotas(v []ProfessionalServicesQuotaPeriodView)`

SetQuotas sets Quotas field to given value.

### HasQuotas

`func (o *OrganizationServiceView) HasQuotas() bool`

HasQuotas returns a boolean if a field has been set.

### GetRemaining

`func (o *OrganizationServiceView) GetRemaining() int32`

GetRemaining returns the Remaining field if non-nil, zero value otherwise.

### GetRemainingOk

`func (o *OrganizationServiceView) GetRemainingOk() (*int32, bool)`

GetRemainingOk returns a tuple with the Remaining field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemaining

`func (o *OrganizationServiceView) SetRemaining(v int32)`

SetRemaining sets Remaining field to given value.

### HasRemaining

`func (o *OrganizationServiceView) HasRemaining() bool`

HasRemaining returns a boolean if a field has been set.

### GetUsageMtd

`func (o *OrganizationServiceView) GetUsageMtd() int32`

GetUsageMtd returns the UsageMtd field if non-nil, zero value otherwise.

### GetUsageMtdOk

`func (o *OrganizationServiceView) GetUsageMtdOk() (*int32, bool)`

GetUsageMtdOk returns a tuple with the UsageMtd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageMtd

`func (o *OrganizationServiceView) SetUsageMtd(v int32)`

SetUsageMtd sets UsageMtd field to given value.

### HasUsageMtd

`func (o *OrganizationServiceView) HasUsageMtd() bool`

HasUsageMtd returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


