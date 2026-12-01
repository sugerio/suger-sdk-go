# LeadEnrichmentContactSelection

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PrimaryContactField** | Pointer to **string** | PrimaryContactField is the API name of a Lookup(Contact) field on the Account that names the customer&#39;s primary contact, e.g. \&quot;Primary_Contact__c\&quot;. There is no standard field for this — Salesforce&#39;s Account object has none — so the name is whatever the organization called theirs.  A contact reached through this field is used AS-IS: the email-domain rule that every other candidate must pass is deliberately NOT applied to it. The reasoning is that an explicitly maintained field is a stronger statement about who the right person is than a domain heuristic, and the owner chose that trade-off knowingly. Do not \&quot;fix\&quot; this by adding the domain check back.  The contact must still belong to THIS Account, which is a data-integrity check rather than a policy one: a Lookup can point at any contact in the org, so a stale or automation-written value could otherwise send one customer&#39;s contact as another customer&#39;s lead.  Blank disables the whole tier. | [optional] 

## Methods

### NewLeadEnrichmentContactSelection

`func NewLeadEnrichmentContactSelection() *LeadEnrichmentContactSelection`

NewLeadEnrichmentContactSelection instantiates a new LeadEnrichmentContactSelection object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLeadEnrichmentContactSelectionWithDefaults

`func NewLeadEnrichmentContactSelectionWithDefaults() *LeadEnrichmentContactSelection`

NewLeadEnrichmentContactSelectionWithDefaults instantiates a new LeadEnrichmentContactSelection object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPrimaryContactField

`func (o *LeadEnrichmentContactSelection) GetPrimaryContactField() string`

GetPrimaryContactField returns the PrimaryContactField field if non-nil, zero value otherwise.

### GetPrimaryContactFieldOk

`func (o *LeadEnrichmentContactSelection) GetPrimaryContactFieldOk() (*string, bool)`

GetPrimaryContactFieldOk returns a tuple with the PrimaryContactField field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrimaryContactField

`func (o *LeadEnrichmentContactSelection) SetPrimaryContactField(v string)`

SetPrimaryContactField sets PrimaryContactField field to given value.

### HasPrimaryContactField

`func (o *LeadEnrichmentContactSelection) HasPrimaryContactField() bool`

HasPrimaryContactField returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


