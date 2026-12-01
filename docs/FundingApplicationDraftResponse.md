# FundingApplicationDraftResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Errors** | Pointer to [**[]StructsFundingApplicationFieldMappingIssue**](StructsFundingApplicationFieldMappingIssue.md) | Errors lists what AWS Partner Central would reject today, one entry per field; empty when the draft is ready to submit. | [optional] 
**FundingApplication** | Pointer to [**OrmFundingApplication**](OrmFundingApplication.md) |  | [optional] 

## Methods

### NewFundingApplicationDraftResponse

`func NewFundingApplicationDraftResponse() *FundingApplicationDraftResponse`

NewFundingApplicationDraftResponse instantiates a new FundingApplicationDraftResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFundingApplicationDraftResponseWithDefaults

`func NewFundingApplicationDraftResponseWithDefaults() *FundingApplicationDraftResponse`

NewFundingApplicationDraftResponseWithDefaults instantiates a new FundingApplicationDraftResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetErrors

`func (o *FundingApplicationDraftResponse) GetErrors() []StructsFundingApplicationFieldMappingIssue`

GetErrors returns the Errors field if non-nil, zero value otherwise.

### GetErrorsOk

`func (o *FundingApplicationDraftResponse) GetErrorsOk() (*[]StructsFundingApplicationFieldMappingIssue, bool)`

GetErrorsOk returns a tuple with the Errors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrors

`func (o *FundingApplicationDraftResponse) SetErrors(v []StructsFundingApplicationFieldMappingIssue)`

SetErrors sets Errors field to given value.

### HasErrors

`func (o *FundingApplicationDraftResponse) HasErrors() bool`

HasErrors returns a boolean if a field has been set.

### GetFundingApplication

`func (o *FundingApplicationDraftResponse) GetFundingApplication() OrmFundingApplication`

GetFundingApplication returns the FundingApplication field if non-nil, zero value otherwise.

### GetFundingApplicationOk

`func (o *FundingApplicationDraftResponse) GetFundingApplicationOk() (*OrmFundingApplication, bool)`

GetFundingApplicationOk returns a tuple with the FundingApplication field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFundingApplication

`func (o *FundingApplicationDraftResponse) SetFundingApplication(v OrmFundingApplication)`

SetFundingApplication sets FundingApplication field to given value.

### HasFundingApplication

`func (o *FundingApplicationDraftResponse) HasFundingApplication() bool`

HasFundingApplication returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


