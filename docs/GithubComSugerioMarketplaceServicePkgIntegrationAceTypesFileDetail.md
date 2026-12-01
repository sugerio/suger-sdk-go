# GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BusinessUseCase** | Pointer to **string** | Project Plan/Checklist\&quot;, \&quot;Innovation Plan\&quot;, \&quot;Marketing Plan\&quot;, \&quot; Proof of Cost\&quot;, \&quot;Assess Analysis Report\&quot;, \&quot;Well Architected Review Report\&quot;, \&quot;Success Criteria Report\&quot;, \&quot;Customer Sign Off Template\&quot;, \&quot;Partner Sign Off Template\&quot;, \&quot;Customer Satisfaction Survey (CSAT)\&quot;, \&quot;Migration Capability Review\&quot;, \&quot;Other\&quot; | [optional] 
**CreatedAt** | Pointer to **string** |  | [optional] 
**FileName** | Pointer to **string** | ^[a-zA-Z0-9._-]+$ | [optional] 
**FileStatus** | Pointer to **string** | PENDING, SUCCEDED, FAILED | [optional] 
**FileType** | Pointer to **string** | Valid mime type:application/msword, application/vnd.openxmlformats-officedocument.wordprocessingml.document, application/vnd.openxmlformats-officedocument.spreadsheetml.sheet, application/vnd.openxmlformats-officedocument.presentationml.presentation, application/pdf, image/png, image/jpeg, image/svg+xml, text/csv | [optional] 
**FileURI** | Pointer to **string** |  | [optional] 
**UpdatedAt** | Pointer to **string** |  | [optional] 

## Methods

### NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail

`func NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail() *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail`

NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail instantiates a new GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetailWithDefaults

`func NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetailWithDefaults() *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail`

NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetailWithDefaults instantiates a new GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBusinessUseCase

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) GetBusinessUseCase() string`

GetBusinessUseCase returns the BusinessUseCase field if non-nil, zero value otherwise.

### GetBusinessUseCaseOk

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) GetBusinessUseCaseOk() (*string, bool)`

GetBusinessUseCaseOk returns a tuple with the BusinessUseCase field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBusinessUseCase

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) SetBusinessUseCase(v string)`

SetBusinessUseCase sets BusinessUseCase field to given value.

### HasBusinessUseCase

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) HasBusinessUseCase() bool`

HasBusinessUseCase returns a boolean if a field has been set.

### GetCreatedAt

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetFileName

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) GetFileName() string`

GetFileName returns the FileName field if non-nil, zero value otherwise.

### GetFileNameOk

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) GetFileNameOk() (*string, bool)`

GetFileNameOk returns a tuple with the FileName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileName

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) SetFileName(v string)`

SetFileName sets FileName field to given value.

### HasFileName

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) HasFileName() bool`

HasFileName returns a boolean if a field has been set.

### GetFileStatus

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) GetFileStatus() string`

GetFileStatus returns the FileStatus field if non-nil, zero value otherwise.

### GetFileStatusOk

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) GetFileStatusOk() (*string, bool)`

GetFileStatusOk returns a tuple with the FileStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileStatus

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) SetFileStatus(v string)`

SetFileStatus sets FileStatus field to given value.

### HasFileStatus

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) HasFileStatus() bool`

HasFileStatus returns a boolean if a field has been set.

### GetFileType

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) GetFileType() string`

GetFileType returns the FileType field if non-nil, zero value otherwise.

### GetFileTypeOk

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) GetFileTypeOk() (*string, bool)`

GetFileTypeOk returns a tuple with the FileType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileType

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) SetFileType(v string)`

SetFileType sets FileType field to given value.

### HasFileType

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) HasFileType() bool`

HasFileType returns a boolean if a field has been set.

### GetFileURI

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) GetFileURI() string`

GetFileURI returns the FileURI field if non-nil, zero value otherwise.

### GetFileURIOk

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) GetFileURIOk() (*string, bool)`

GetFileURIOk returns a tuple with the FileURI field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileURI

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) SetFileURI(v string)`

SetFileURI sets FileURI field to given value.

### HasFileURI

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) HasFileURI() bool`

HasFileURI returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


