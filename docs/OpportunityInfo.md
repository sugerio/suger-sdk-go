# OpportunityInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Amount** | Pointer to **float32** | Amount is the opportunity deal value. | [optional] 
**CloseDate** | Pointer to **string** | CloseDate is the expected or actual close date (YYYY-MM-DD format). | [optional] 
**CreatedDate** | Pointer to **string** | CreatedDate is the opportunity creation date in Salesforce (YYYY-MM-DDTHH:MM:SS.000+0000 format). | [optional] 
**CurrencyIsoCode** | Pointer to **string** | CurrencyIsoCode is the ISO currency code (e.g., \&quot;USD\&quot;, \&quot;EUR\&quot;). | [optional] 
**Id** | Pointer to **string** | ID is the Salesforce opportunity ID. | [optional] 
**Name** | Pointer to **string** | Name is the opportunity name. | [optional] 
**OwnerEmail** | Pointer to **string** | OwnerEmail is the email of the opportunity owner (from Salesforce User). | [optional] 
**OwnerName** | Pointer to **string** | OwnerName is the name of the opportunity owner (from Salesforce User). | [optional] 
**Probability** | Pointer to **float32** | Probability is the likelihood of closing the deal (0-100 percentage). | [optional] 
**StageName** | Pointer to **string** | StageName is the current sales stage (e.g., \&quot;Prospecting\&quot;, \&quot;Closed Won\&quot;, \&quot;Closed Lost\&quot;). | [optional] 

## Methods

### NewOpportunityInfo

`func NewOpportunityInfo() *OpportunityInfo`

NewOpportunityInfo instantiates a new OpportunityInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpportunityInfoWithDefaults

`func NewOpportunityInfoWithDefaults() *OpportunityInfo`

NewOpportunityInfoWithDefaults instantiates a new OpportunityInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAmount

`func (o *OpportunityInfo) GetAmount() float32`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *OpportunityInfo) GetAmountOk() (*float32, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *OpportunityInfo) SetAmount(v float32)`

SetAmount sets Amount field to given value.

### HasAmount

`func (o *OpportunityInfo) HasAmount() bool`

HasAmount returns a boolean if a field has been set.

### GetCloseDate

`func (o *OpportunityInfo) GetCloseDate() string`

GetCloseDate returns the CloseDate field if non-nil, zero value otherwise.

### GetCloseDateOk

`func (o *OpportunityInfo) GetCloseDateOk() (*string, bool)`

GetCloseDateOk returns a tuple with the CloseDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloseDate

`func (o *OpportunityInfo) SetCloseDate(v string)`

SetCloseDate sets CloseDate field to given value.

### HasCloseDate

`func (o *OpportunityInfo) HasCloseDate() bool`

HasCloseDate returns a boolean if a field has been set.

### GetCreatedDate

`func (o *OpportunityInfo) GetCreatedDate() string`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *OpportunityInfo) GetCreatedDateOk() (*string, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *OpportunityInfo) SetCreatedDate(v string)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *OpportunityInfo) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.

### GetCurrencyIsoCode

`func (o *OpportunityInfo) GetCurrencyIsoCode() string`

GetCurrencyIsoCode returns the CurrencyIsoCode field if non-nil, zero value otherwise.

### GetCurrencyIsoCodeOk

`func (o *OpportunityInfo) GetCurrencyIsoCodeOk() (*string, bool)`

GetCurrencyIsoCodeOk returns a tuple with the CurrencyIsoCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrencyIsoCode

`func (o *OpportunityInfo) SetCurrencyIsoCode(v string)`

SetCurrencyIsoCode sets CurrencyIsoCode field to given value.

### HasCurrencyIsoCode

`func (o *OpportunityInfo) HasCurrencyIsoCode() bool`

HasCurrencyIsoCode returns a boolean if a field has been set.

### GetId

`func (o *OpportunityInfo) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OpportunityInfo) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OpportunityInfo) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OpportunityInfo) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *OpportunityInfo) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OpportunityInfo) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OpportunityInfo) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *OpportunityInfo) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOwnerEmail

`func (o *OpportunityInfo) GetOwnerEmail() string`

GetOwnerEmail returns the OwnerEmail field if non-nil, zero value otherwise.

### GetOwnerEmailOk

`func (o *OpportunityInfo) GetOwnerEmailOk() (*string, bool)`

GetOwnerEmailOk returns a tuple with the OwnerEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwnerEmail

`func (o *OpportunityInfo) SetOwnerEmail(v string)`

SetOwnerEmail sets OwnerEmail field to given value.

### HasOwnerEmail

`func (o *OpportunityInfo) HasOwnerEmail() bool`

HasOwnerEmail returns a boolean if a field has been set.

### GetOwnerName

`func (o *OpportunityInfo) GetOwnerName() string`

GetOwnerName returns the OwnerName field if non-nil, zero value otherwise.

### GetOwnerNameOk

`func (o *OpportunityInfo) GetOwnerNameOk() (*string, bool)`

GetOwnerNameOk returns a tuple with the OwnerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwnerName

`func (o *OpportunityInfo) SetOwnerName(v string)`

SetOwnerName sets OwnerName field to given value.

### HasOwnerName

`func (o *OpportunityInfo) HasOwnerName() bool`

HasOwnerName returns a boolean if a field has been set.

### GetProbability

`func (o *OpportunityInfo) GetProbability() float32`

GetProbability returns the Probability field if non-nil, zero value otherwise.

### GetProbabilityOk

`func (o *OpportunityInfo) GetProbabilityOk() (*float32, bool)`

GetProbabilityOk returns a tuple with the Probability field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProbability

`func (o *OpportunityInfo) SetProbability(v float32)`

SetProbability sets Probability field to given value.

### HasProbability

`func (o *OpportunityInfo) HasProbability() bool`

HasProbability returns a boolean if a field has been set.

### GetStageName

`func (o *OpportunityInfo) GetStageName() string`

GetStageName returns the StageName field if non-nil, zero value otherwise.

### GetStageNameOk

`func (o *OpportunityInfo) GetStageNameOk() (*string, bool)`

GetStageNameOk returns a tuple with the StageName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStageName

`func (o *OpportunityInfo) SetStageName(v string)`

SetStageName sets StageName field to given value.

### HasStageName

`func (o *OpportunityInfo) HasStageName() bool`

HasStageName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


