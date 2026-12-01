# EnrichmentInputSource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DefaultValue** | Pointer to **string** | DefaultValue is a constant used for every record. The UI labels this \&quot;Fixed value\&quot;, never \&quot;Default\&quot; — \&quot;default\&quot; already names the blank-falls-back-to-standard-column behavior, and one word for two things is how a settings page becomes unexplainable. | [optional] 
**SourceField** | Pointer to **string** | SourceField is a CRM field API name, optionally one level of \&quot;Account.\&quot; traversal on a CONTACT mapping. See validateFieldPath for exactly what is permitted and why. | [optional] 

## Methods

### NewEnrichmentInputSource

`func NewEnrichmentInputSource() *EnrichmentInputSource`

NewEnrichmentInputSource instantiates a new EnrichmentInputSource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEnrichmentInputSourceWithDefaults

`func NewEnrichmentInputSourceWithDefaults() *EnrichmentInputSource`

NewEnrichmentInputSourceWithDefaults instantiates a new EnrichmentInputSource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDefaultValue

`func (o *EnrichmentInputSource) GetDefaultValue() string`

GetDefaultValue returns the DefaultValue field if non-nil, zero value otherwise.

### GetDefaultValueOk

`func (o *EnrichmentInputSource) GetDefaultValueOk() (*string, bool)`

GetDefaultValueOk returns a tuple with the DefaultValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultValue

`func (o *EnrichmentInputSource) SetDefaultValue(v string)`

SetDefaultValue sets DefaultValue field to given value.

### HasDefaultValue

`func (o *EnrichmentInputSource) HasDefaultValue() bool`

HasDefaultValue returns a boolean if a field has been set.

### GetSourceField

`func (o *EnrichmentInputSource) GetSourceField() string`

GetSourceField returns the SourceField field if non-nil, zero value otherwise.

### GetSourceFieldOk

`func (o *EnrichmentInputSource) GetSourceFieldOk() (*string, bool)`

GetSourceFieldOk returns a tuple with the SourceField field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceField

`func (o *EnrichmentInputSource) SetSourceField(v string)`

SetSourceField sets SourceField field to given value.

### HasSourceField

`func (o *EnrichmentInputSource) HasSourceField() bool`

HasSourceField returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


