# AttachFundingApplicationFileRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ContentBase64** | Pointer to **string** | ContentBase64 is the file&#39;s bytes, base64-encoded, for any other file. | [optional] 
**ContentText** | Pointer to **string** | ContentText is the file&#39;s text, for a CSV. Send exactly one of contentText and contentBase64. | [optional] 
**DocumentType** | **string** | DocumentType is what the file is to AWS (the FileDetails BusinessUseCase), e.g. \&quot;Proof of Cost\&quot; for a POC request&#39;s AWS pricing calculator export, or \&quot;Marketing Plan\&quot; for an MDF request&#39;s supporting document. One of: Project Plan/Checklist, Innovation Plan, Marketing Plan, Proof of Cost, Assess Analysis Report, Well Architected Review Report, Success Criteria Report, Customer Sign Off Template, Partner Sign Off Template, Customer Satisfaction Survey (CSAT), Migration Capability Review, Other. | 
**FileName** | **string** | FileName is the name AWS shows, letters, digits, &#39;.&#39;, &#39;_&#39; and &#39;-&#39; only, with an extension AWS accepts: csv, pdf, doc, docx, xlsx, pptx, png, jpg, jpeg or svg. Attaching a second file with the same name replaces the first. | 

## Methods

### NewAttachFundingApplicationFileRequest

`func NewAttachFundingApplicationFileRequest(documentType string, fileName string, ) *AttachFundingApplicationFileRequest`

NewAttachFundingApplicationFileRequest instantiates a new AttachFundingApplicationFileRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAttachFundingApplicationFileRequestWithDefaults

`func NewAttachFundingApplicationFileRequestWithDefaults() *AttachFundingApplicationFileRequest`

NewAttachFundingApplicationFileRequestWithDefaults instantiates a new AttachFundingApplicationFileRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContentBase64

`func (o *AttachFundingApplicationFileRequest) GetContentBase64() string`

GetContentBase64 returns the ContentBase64 field if non-nil, zero value otherwise.

### GetContentBase64Ok

`func (o *AttachFundingApplicationFileRequest) GetContentBase64Ok() (*string, bool)`

GetContentBase64Ok returns a tuple with the ContentBase64 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentBase64

`func (o *AttachFundingApplicationFileRequest) SetContentBase64(v string)`

SetContentBase64 sets ContentBase64 field to given value.

### HasContentBase64

`func (o *AttachFundingApplicationFileRequest) HasContentBase64() bool`

HasContentBase64 returns a boolean if a field has been set.

### GetContentText

`func (o *AttachFundingApplicationFileRequest) GetContentText() string`

GetContentText returns the ContentText field if non-nil, zero value otherwise.

### GetContentTextOk

`func (o *AttachFundingApplicationFileRequest) GetContentTextOk() (*string, bool)`

GetContentTextOk returns a tuple with the ContentText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentText

`func (o *AttachFundingApplicationFileRequest) SetContentText(v string)`

SetContentText sets ContentText field to given value.

### HasContentText

`func (o *AttachFundingApplicationFileRequest) HasContentText() bool`

HasContentText returns a boolean if a field has been set.

### GetDocumentType

`func (o *AttachFundingApplicationFileRequest) GetDocumentType() string`

GetDocumentType returns the DocumentType field if non-nil, zero value otherwise.

### GetDocumentTypeOk

`func (o *AttachFundingApplicationFileRequest) GetDocumentTypeOk() (*string, bool)`

GetDocumentTypeOk returns a tuple with the DocumentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDocumentType

`func (o *AttachFundingApplicationFileRequest) SetDocumentType(v string)`

SetDocumentType sets DocumentType field to given value.


### GetFileName

`func (o *AttachFundingApplicationFileRequest) GetFileName() string`

GetFileName returns the FileName field if non-nil, zero value otherwise.

### GetFileNameOk

`func (o *AttachFundingApplicationFileRequest) GetFileNameOk() (*string, bool)`

GetFileNameOk returns a tuple with the FileName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileName

`func (o *AttachFundingApplicationFileRequest) SetFileName(v string)`

SetFileName sets FileName field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


