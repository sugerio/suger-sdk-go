# CrmFieldRecipient

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Crm** | Pointer to [**CrmSource**](CrmSource.md) | The CRM the path is evaluated against. | [optional] 
**Label** | Pointer to **string** | Label is the human-readable label shown on the recipient pill in the console. Optional; the console falls back to the Path string when Label is empty. | [optional] 
**Path** | Pointer to **string** | The dotted field path rooted at the linked CRM record.   Salesforce: SOQL relationship traversal (e.g. \&quot;Owner.Email\&quot;,               \&quot;Account.Owner.Email\&quot;, \&quot;_PrimaryContact.Email\&quot;).   HubSpot:    a curated alias from the seed list (no arbitrary traversal). | [optional] 

## Methods

### NewCrmFieldRecipient

`func NewCrmFieldRecipient() *CrmFieldRecipient`

NewCrmFieldRecipient instantiates a new CrmFieldRecipient object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCrmFieldRecipientWithDefaults

`func NewCrmFieldRecipientWithDefaults() *CrmFieldRecipient`

NewCrmFieldRecipientWithDefaults instantiates a new CrmFieldRecipient object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCrm

`func (o *CrmFieldRecipient) GetCrm() CrmSource`

GetCrm returns the Crm field if non-nil, zero value otherwise.

### GetCrmOk

`func (o *CrmFieldRecipient) GetCrmOk() (*CrmSource, bool)`

GetCrmOk returns a tuple with the Crm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrm

`func (o *CrmFieldRecipient) SetCrm(v CrmSource)`

SetCrm sets Crm field to given value.

### HasCrm

`func (o *CrmFieldRecipient) HasCrm() bool`

HasCrm returns a boolean if a field has been set.

### GetLabel

`func (o *CrmFieldRecipient) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *CrmFieldRecipient) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *CrmFieldRecipient) SetLabel(v string)`

SetLabel sets Label field to given value.

### HasLabel

`func (o *CrmFieldRecipient) HasLabel() bool`

HasLabel returns a boolean if a field has been set.

### GetPath

`func (o *CrmFieldRecipient) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *CrmFieldRecipient) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *CrmFieldRecipient) SetPath(v string)`

SetPath sets Path field to given value.

### HasPath

`func (o *CrmFieldRecipient) HasPath() bool`

HasPath returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


