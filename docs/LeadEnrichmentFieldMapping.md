# LeadEnrichmentFieldMapping

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BusinessProblem** | Pointer to [**EnrichmentInputSource**](EnrichmentInputSource.md) |  | [optional] 
**BusinessTitle** | Pointer to [**EnrichmentInputSource**](EnrichmentInputSource.md) | BusinessTitle is AWS-required, not optional.  MEASURED, not assumed (2026-09-10, Sandbox catalog, vendored partnercentralselling v1.21.1): CreateEngagement with a Lead context omitting Contact.BusinessTitle is rejected as a missing required field, and so are Interactions, Interactions[].Contact, FirstName, LastName and Email. These are AWS&#39;s own Smithy @required traits — the SDK validator refuses the call before a request is sent, so this is not catalog-dependent.  The design document and the reference mockup both mark Business Title OPTIONAL. They are wrong; do not \&quot;fix\&quot; this back to match them. Making it optional would let a mapping pass save-time validation and then fail at AWS, which is the exact failure the required flag prevents. | [optional] 
**City** | Pointer to [**EnrichmentInputSource**](EnrichmentInputSource.md) | --- optional --- | [optional] 
**CompanyName** | Pointer to [**EnrichmentInputSource**](EnrichmentInputSource.md) | --- required by Suger before any AWS call --- | [optional] 
**CountryCode** | Pointer to [**EnrichmentInputSource**](EnrichmentInputSource.md) |  | [optional] 
**Email** | Pointer to [**EnrichmentInputSource**](EnrichmentInputSource.md) |  | [optional] 
**FirstName** | Pointer to [**EnrichmentInputSource**](EnrichmentInputSource.md) |  | [optional] 
**Industry** | Pointer to [**EnrichmentInputSource**](EnrichmentInputSource.md) |  | [optional] 
**LastName** | Pointer to [**EnrichmentInputSource**](EnrichmentInputSource.md) |  | [optional] 
**Phone** | Pointer to [**EnrichmentInputSource**](EnrichmentInputSource.md) |  | [optional] 
**PostalCode** | Pointer to [**EnrichmentInputSource**](EnrichmentInputSource.md) |  | [optional] 
**StateOrRegion** | Pointer to [**EnrichmentInputSource**](EnrichmentInputSource.md) | StateOrRegion is AWS-required when the country is US. Enforceable at save time only when the country is a CONSTANT; when it comes from a field the per-record value is unknown until submission, and the per-record MISSING_STATE_FOR_US rejection owns that case. | [optional] 
**UseCase** | Pointer to [**EnrichmentInputSource**](EnrichmentInputSource.md) |  | [optional] 
**WebsiteUrl** | Pointer to [**EnrichmentInputSource**](EnrichmentInputSource.md) | WebsiteURL is required by SUGER, not by AWS. Measured the same way as BusinessTitle below: AWS accepts a lead with no WebsiteUrl. Suger needs it because the Account website supplies the domain the derived contact&#39;s email is matched against, which is the guard that keeps the transmitted person an employee of the target company. Operator-facing copy must say so — telling someone \&quot;AWS requires a website\&quot; sends them to AWS with a question AWS will contradict. | [optional] 

## Methods

### NewLeadEnrichmentFieldMapping

`func NewLeadEnrichmentFieldMapping() *LeadEnrichmentFieldMapping`

NewLeadEnrichmentFieldMapping instantiates a new LeadEnrichmentFieldMapping object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLeadEnrichmentFieldMappingWithDefaults

`func NewLeadEnrichmentFieldMappingWithDefaults() *LeadEnrichmentFieldMapping`

NewLeadEnrichmentFieldMappingWithDefaults instantiates a new LeadEnrichmentFieldMapping object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBusinessProblem

`func (o *LeadEnrichmentFieldMapping) GetBusinessProblem() EnrichmentInputSource`

GetBusinessProblem returns the BusinessProblem field if non-nil, zero value otherwise.

### GetBusinessProblemOk

`func (o *LeadEnrichmentFieldMapping) GetBusinessProblemOk() (*EnrichmentInputSource, bool)`

GetBusinessProblemOk returns a tuple with the BusinessProblem field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBusinessProblem

`func (o *LeadEnrichmentFieldMapping) SetBusinessProblem(v EnrichmentInputSource)`

SetBusinessProblem sets BusinessProblem field to given value.

### HasBusinessProblem

`func (o *LeadEnrichmentFieldMapping) HasBusinessProblem() bool`

HasBusinessProblem returns a boolean if a field has been set.

### GetBusinessTitle

`func (o *LeadEnrichmentFieldMapping) GetBusinessTitle() EnrichmentInputSource`

GetBusinessTitle returns the BusinessTitle field if non-nil, zero value otherwise.

### GetBusinessTitleOk

`func (o *LeadEnrichmentFieldMapping) GetBusinessTitleOk() (*EnrichmentInputSource, bool)`

GetBusinessTitleOk returns a tuple with the BusinessTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBusinessTitle

`func (o *LeadEnrichmentFieldMapping) SetBusinessTitle(v EnrichmentInputSource)`

SetBusinessTitle sets BusinessTitle field to given value.

### HasBusinessTitle

`func (o *LeadEnrichmentFieldMapping) HasBusinessTitle() bool`

HasBusinessTitle returns a boolean if a field has been set.

### GetCity

`func (o *LeadEnrichmentFieldMapping) GetCity() EnrichmentInputSource`

GetCity returns the City field if non-nil, zero value otherwise.

### GetCityOk

`func (o *LeadEnrichmentFieldMapping) GetCityOk() (*EnrichmentInputSource, bool)`

GetCityOk returns a tuple with the City field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCity

`func (o *LeadEnrichmentFieldMapping) SetCity(v EnrichmentInputSource)`

SetCity sets City field to given value.

### HasCity

`func (o *LeadEnrichmentFieldMapping) HasCity() bool`

HasCity returns a boolean if a field has been set.

### GetCompanyName

`func (o *LeadEnrichmentFieldMapping) GetCompanyName() EnrichmentInputSource`

GetCompanyName returns the CompanyName field if non-nil, zero value otherwise.

### GetCompanyNameOk

`func (o *LeadEnrichmentFieldMapping) GetCompanyNameOk() (*EnrichmentInputSource, bool)`

GetCompanyNameOk returns a tuple with the CompanyName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanyName

`func (o *LeadEnrichmentFieldMapping) SetCompanyName(v EnrichmentInputSource)`

SetCompanyName sets CompanyName field to given value.

### HasCompanyName

`func (o *LeadEnrichmentFieldMapping) HasCompanyName() bool`

HasCompanyName returns a boolean if a field has been set.

### GetCountryCode

`func (o *LeadEnrichmentFieldMapping) GetCountryCode() EnrichmentInputSource`

GetCountryCode returns the CountryCode field if non-nil, zero value otherwise.

### GetCountryCodeOk

`func (o *LeadEnrichmentFieldMapping) GetCountryCodeOk() (*EnrichmentInputSource, bool)`

GetCountryCodeOk returns a tuple with the CountryCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountryCode

`func (o *LeadEnrichmentFieldMapping) SetCountryCode(v EnrichmentInputSource)`

SetCountryCode sets CountryCode field to given value.

### HasCountryCode

`func (o *LeadEnrichmentFieldMapping) HasCountryCode() bool`

HasCountryCode returns a boolean if a field has been set.

### GetEmail

`func (o *LeadEnrichmentFieldMapping) GetEmail() EnrichmentInputSource`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *LeadEnrichmentFieldMapping) GetEmailOk() (*EnrichmentInputSource, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *LeadEnrichmentFieldMapping) SetEmail(v EnrichmentInputSource)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *LeadEnrichmentFieldMapping) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetFirstName

`func (o *LeadEnrichmentFieldMapping) GetFirstName() EnrichmentInputSource`

GetFirstName returns the FirstName field if non-nil, zero value otherwise.

### GetFirstNameOk

`func (o *LeadEnrichmentFieldMapping) GetFirstNameOk() (*EnrichmentInputSource, bool)`

GetFirstNameOk returns a tuple with the FirstName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstName

`func (o *LeadEnrichmentFieldMapping) SetFirstName(v EnrichmentInputSource)`

SetFirstName sets FirstName field to given value.

### HasFirstName

`func (o *LeadEnrichmentFieldMapping) HasFirstName() bool`

HasFirstName returns a boolean if a field has been set.

### GetIndustry

`func (o *LeadEnrichmentFieldMapping) GetIndustry() EnrichmentInputSource`

GetIndustry returns the Industry field if non-nil, zero value otherwise.

### GetIndustryOk

`func (o *LeadEnrichmentFieldMapping) GetIndustryOk() (*EnrichmentInputSource, bool)`

GetIndustryOk returns a tuple with the Industry field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndustry

`func (o *LeadEnrichmentFieldMapping) SetIndustry(v EnrichmentInputSource)`

SetIndustry sets Industry field to given value.

### HasIndustry

`func (o *LeadEnrichmentFieldMapping) HasIndustry() bool`

HasIndustry returns a boolean if a field has been set.

### GetLastName

`func (o *LeadEnrichmentFieldMapping) GetLastName() EnrichmentInputSource`

GetLastName returns the LastName field if non-nil, zero value otherwise.

### GetLastNameOk

`func (o *LeadEnrichmentFieldMapping) GetLastNameOk() (*EnrichmentInputSource, bool)`

GetLastNameOk returns a tuple with the LastName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastName

`func (o *LeadEnrichmentFieldMapping) SetLastName(v EnrichmentInputSource)`

SetLastName sets LastName field to given value.

### HasLastName

`func (o *LeadEnrichmentFieldMapping) HasLastName() bool`

HasLastName returns a boolean if a field has been set.

### GetPhone

`func (o *LeadEnrichmentFieldMapping) GetPhone() EnrichmentInputSource`

GetPhone returns the Phone field if non-nil, zero value otherwise.

### GetPhoneOk

`func (o *LeadEnrichmentFieldMapping) GetPhoneOk() (*EnrichmentInputSource, bool)`

GetPhoneOk returns a tuple with the Phone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhone

`func (o *LeadEnrichmentFieldMapping) SetPhone(v EnrichmentInputSource)`

SetPhone sets Phone field to given value.

### HasPhone

`func (o *LeadEnrichmentFieldMapping) HasPhone() bool`

HasPhone returns a boolean if a field has been set.

### GetPostalCode

`func (o *LeadEnrichmentFieldMapping) GetPostalCode() EnrichmentInputSource`

GetPostalCode returns the PostalCode field if non-nil, zero value otherwise.

### GetPostalCodeOk

`func (o *LeadEnrichmentFieldMapping) GetPostalCodeOk() (*EnrichmentInputSource, bool)`

GetPostalCodeOk returns a tuple with the PostalCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPostalCode

`func (o *LeadEnrichmentFieldMapping) SetPostalCode(v EnrichmentInputSource)`

SetPostalCode sets PostalCode field to given value.

### HasPostalCode

`func (o *LeadEnrichmentFieldMapping) HasPostalCode() bool`

HasPostalCode returns a boolean if a field has been set.

### GetStateOrRegion

`func (o *LeadEnrichmentFieldMapping) GetStateOrRegion() EnrichmentInputSource`

GetStateOrRegion returns the StateOrRegion field if non-nil, zero value otherwise.

### GetStateOrRegionOk

`func (o *LeadEnrichmentFieldMapping) GetStateOrRegionOk() (*EnrichmentInputSource, bool)`

GetStateOrRegionOk returns a tuple with the StateOrRegion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStateOrRegion

`func (o *LeadEnrichmentFieldMapping) SetStateOrRegion(v EnrichmentInputSource)`

SetStateOrRegion sets StateOrRegion field to given value.

### HasStateOrRegion

`func (o *LeadEnrichmentFieldMapping) HasStateOrRegion() bool`

HasStateOrRegion returns a boolean if a field has been set.

### GetUseCase

`func (o *LeadEnrichmentFieldMapping) GetUseCase() EnrichmentInputSource`

GetUseCase returns the UseCase field if non-nil, zero value otherwise.

### GetUseCaseOk

`func (o *LeadEnrichmentFieldMapping) GetUseCaseOk() (*EnrichmentInputSource, bool)`

GetUseCaseOk returns a tuple with the UseCase field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseCase

`func (o *LeadEnrichmentFieldMapping) SetUseCase(v EnrichmentInputSource)`

SetUseCase sets UseCase field to given value.

### HasUseCase

`func (o *LeadEnrichmentFieldMapping) HasUseCase() bool`

HasUseCase returns a boolean if a field has been set.

### GetWebsiteUrl

`func (o *LeadEnrichmentFieldMapping) GetWebsiteUrl() EnrichmentInputSource`

GetWebsiteUrl returns the WebsiteUrl field if non-nil, zero value otherwise.

### GetWebsiteUrlOk

`func (o *LeadEnrichmentFieldMapping) GetWebsiteUrlOk() (*EnrichmentInputSource, bool)`

GetWebsiteUrlOk returns a tuple with the WebsiteUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebsiteUrl

`func (o *LeadEnrichmentFieldMapping) SetWebsiteUrl(v EnrichmentInputSource)`

SetWebsiteUrl sets WebsiteUrl field to given value.

### HasWebsiteUrl

`func (o *LeadEnrichmentFieldMapping) HasWebsiteUrl() bool`

HasWebsiteUrl returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


