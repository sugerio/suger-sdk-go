# DuplicateOpenReferral

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ExternalId** | Pointer to **string** | ExternalID is the partner-side opportunity ID; empty until the referral has been submitted to the partner. | [optional] 
**Partner** | Pointer to **string** | Partner always equals the partner in the request. | [optional] 
**ReferralId** | Pointer to **string** | ReferralID is the Suger-side referral ID. | [optional] 
**Status** | Pointer to **string** | Status is the unified Suger status, always one of the not-yet-concluded set. | [optional] 
**Title** | Pointer to **string** | Title is the title as stored, not the normalised form used for comparison, so the reader sees what was actually recorded. | [optional] 

## Methods

### NewDuplicateOpenReferral

`func NewDuplicateOpenReferral() *DuplicateOpenReferral`

NewDuplicateOpenReferral instantiates a new DuplicateOpenReferral object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDuplicateOpenReferralWithDefaults

`func NewDuplicateOpenReferralWithDefaults() *DuplicateOpenReferral`

NewDuplicateOpenReferralWithDefaults instantiates a new DuplicateOpenReferral object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetExternalId

`func (o *DuplicateOpenReferral) GetExternalId() string`

GetExternalId returns the ExternalId field if non-nil, zero value otherwise.

### GetExternalIdOk

`func (o *DuplicateOpenReferral) GetExternalIdOk() (*string, bool)`

GetExternalIdOk returns a tuple with the ExternalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalId

`func (o *DuplicateOpenReferral) SetExternalId(v string)`

SetExternalId sets ExternalId field to given value.

### HasExternalId

`func (o *DuplicateOpenReferral) HasExternalId() bool`

HasExternalId returns a boolean if a field has been set.

### GetPartner

`func (o *DuplicateOpenReferral) GetPartner() string`

GetPartner returns the Partner field if non-nil, zero value otherwise.

### GetPartnerOk

`func (o *DuplicateOpenReferral) GetPartnerOk() (*string, bool)`

GetPartnerOk returns a tuple with the Partner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartner

`func (o *DuplicateOpenReferral) SetPartner(v string)`

SetPartner sets Partner field to given value.

### HasPartner

`func (o *DuplicateOpenReferral) HasPartner() bool`

HasPartner returns a boolean if a field has been set.

### GetReferralId

`func (o *DuplicateOpenReferral) GetReferralId() string`

GetReferralId returns the ReferralId field if non-nil, zero value otherwise.

### GetReferralIdOk

`func (o *DuplicateOpenReferral) GetReferralIdOk() (*string, bool)`

GetReferralIdOk returns a tuple with the ReferralId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferralId

`func (o *DuplicateOpenReferral) SetReferralId(v string)`

SetReferralId sets ReferralId field to given value.

### HasReferralId

`func (o *DuplicateOpenReferral) HasReferralId() bool`

HasReferralId returns a boolean if a field has been set.

### GetStatus

`func (o *DuplicateOpenReferral) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *DuplicateOpenReferral) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *DuplicateOpenReferral) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *DuplicateOpenReferral) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetTitle

`func (o *DuplicateOpenReferral) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *DuplicateOpenReferral) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *DuplicateOpenReferral) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *DuplicateOpenReferral) HasTitle() bool`

HasTitle returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


