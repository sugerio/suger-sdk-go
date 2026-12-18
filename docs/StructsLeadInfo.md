# StructsLeadInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AceCustomerProject** | Pointer to [**GithubComSugerioMarketplaceServicePkgIntegrationAceTypesCustomerProjectsContext**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesCustomerProjectsContext.md) | AceCustomerProject is the CustomerProject context AWS attaches to the lead&#39;s engagement: the customer&#39;s project title, business problem and target date. Nil when AWS sent none. | [optional] 
**AceLeadContext** | Pointer to [**GithubComSugerioMarketplaceServicePkgIntegrationAceTypesLeadContext**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesLeadContext.md) |  | [optional] 
**AceLeadInvitation** | Pointer to [**GithubComSugerioMarketplaceServicePkgIntegrationAceTypesLeadInvitationPayload**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesLeadInvitationPayload.md) |  | [optional] 
**AceProspectList** | Pointer to [**TypesProspectList**](TypesProspectList.md) | AceProspectList is the AWS prospect list the lead came from, with that list&#39;s readiness level. A lead on several lists keeps the one with the highest readiness level. Nil when the lead is on no prospect list. | [optional] 
**AceProspectingResult** | Pointer to [**GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProspectingResult**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProspectingResult.md) | AceProspectingResult is the AWS enrichment context (marketplace/solution scores, enriched customer profile) attached to the engagement alongside the Lead context. Populated post-accept once AWS prospecting has run. | [optional] 
**LastEnrichmentTime** | Pointer to **string** | LastEnrichmentTime is when enrichment last reached A TERMINAL outcome — ENRICHED, NO_DATA or FAILED. Written by rds_db.UpdateCosellLeadEnrichmentState and read only by the 30-day re-enrichment gate on the manual Enrich endpoint. Nil means enrichment never finished for this lead, which is also what every row written before the field existed reads as.  Here rather than in a column because it has one writer, one reader, and is never a query predicate — the same reasoning that put AceProspectingResult here.  FAILED is included deliberately. If only the successful outcomes wrote it, a lead that keeps failing would never get a value, the gate could never engage, and every manual Enrich click would start another AWS prospecting task on an endpoint with no rate limit. | [optional] 

## Methods

### NewStructsLeadInfo

`func NewStructsLeadInfo() *StructsLeadInfo`

NewStructsLeadInfo instantiates a new StructsLeadInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStructsLeadInfoWithDefaults

`func NewStructsLeadInfoWithDefaults() *StructsLeadInfo`

NewStructsLeadInfoWithDefaults instantiates a new StructsLeadInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAceCustomerProject

`func (o *StructsLeadInfo) GetAceCustomerProject() GithubComSugerioMarketplaceServicePkgIntegrationAceTypesCustomerProjectsContext`

GetAceCustomerProject returns the AceCustomerProject field if non-nil, zero value otherwise.

### GetAceCustomerProjectOk

`func (o *StructsLeadInfo) GetAceCustomerProjectOk() (*GithubComSugerioMarketplaceServicePkgIntegrationAceTypesCustomerProjectsContext, bool)`

GetAceCustomerProjectOk returns a tuple with the AceCustomerProject field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAceCustomerProject

`func (o *StructsLeadInfo) SetAceCustomerProject(v GithubComSugerioMarketplaceServicePkgIntegrationAceTypesCustomerProjectsContext)`

SetAceCustomerProject sets AceCustomerProject field to given value.

### HasAceCustomerProject

`func (o *StructsLeadInfo) HasAceCustomerProject() bool`

HasAceCustomerProject returns a boolean if a field has been set.

### GetAceLeadContext

`func (o *StructsLeadInfo) GetAceLeadContext() GithubComSugerioMarketplaceServicePkgIntegrationAceTypesLeadContext`

GetAceLeadContext returns the AceLeadContext field if non-nil, zero value otherwise.

### GetAceLeadContextOk

`func (o *StructsLeadInfo) GetAceLeadContextOk() (*GithubComSugerioMarketplaceServicePkgIntegrationAceTypesLeadContext, bool)`

GetAceLeadContextOk returns a tuple with the AceLeadContext field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAceLeadContext

`func (o *StructsLeadInfo) SetAceLeadContext(v GithubComSugerioMarketplaceServicePkgIntegrationAceTypesLeadContext)`

SetAceLeadContext sets AceLeadContext field to given value.

### HasAceLeadContext

`func (o *StructsLeadInfo) HasAceLeadContext() bool`

HasAceLeadContext returns a boolean if a field has been set.

### GetAceLeadInvitation

`func (o *StructsLeadInfo) GetAceLeadInvitation() GithubComSugerioMarketplaceServicePkgIntegrationAceTypesLeadInvitationPayload`

GetAceLeadInvitation returns the AceLeadInvitation field if non-nil, zero value otherwise.

### GetAceLeadInvitationOk

`func (o *StructsLeadInfo) GetAceLeadInvitationOk() (*GithubComSugerioMarketplaceServicePkgIntegrationAceTypesLeadInvitationPayload, bool)`

GetAceLeadInvitationOk returns a tuple with the AceLeadInvitation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAceLeadInvitation

`func (o *StructsLeadInfo) SetAceLeadInvitation(v GithubComSugerioMarketplaceServicePkgIntegrationAceTypesLeadInvitationPayload)`

SetAceLeadInvitation sets AceLeadInvitation field to given value.

### HasAceLeadInvitation

`func (o *StructsLeadInfo) HasAceLeadInvitation() bool`

HasAceLeadInvitation returns a boolean if a field has been set.

### GetAceProspectList

`func (o *StructsLeadInfo) GetAceProspectList() TypesProspectList`

GetAceProspectList returns the AceProspectList field if non-nil, zero value otherwise.

### GetAceProspectListOk

`func (o *StructsLeadInfo) GetAceProspectListOk() (*TypesProspectList, bool)`

GetAceProspectListOk returns a tuple with the AceProspectList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAceProspectList

`func (o *StructsLeadInfo) SetAceProspectList(v TypesProspectList)`

SetAceProspectList sets AceProspectList field to given value.

### HasAceProspectList

`func (o *StructsLeadInfo) HasAceProspectList() bool`

HasAceProspectList returns a boolean if a field has been set.

### GetAceProspectingResult

`func (o *StructsLeadInfo) GetAceProspectingResult() GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProspectingResult`

GetAceProspectingResult returns the AceProspectingResult field if non-nil, zero value otherwise.

### GetAceProspectingResultOk

`func (o *StructsLeadInfo) GetAceProspectingResultOk() (*GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProspectingResult, bool)`

GetAceProspectingResultOk returns a tuple with the AceProspectingResult field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAceProspectingResult

`func (o *StructsLeadInfo) SetAceProspectingResult(v GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProspectingResult)`

SetAceProspectingResult sets AceProspectingResult field to given value.

### HasAceProspectingResult

`func (o *StructsLeadInfo) HasAceProspectingResult() bool`

HasAceProspectingResult returns a boolean if a field has been set.

### GetLastEnrichmentTime

`func (o *StructsLeadInfo) GetLastEnrichmentTime() string`

GetLastEnrichmentTime returns the LastEnrichmentTime field if non-nil, zero value otherwise.

### GetLastEnrichmentTimeOk

`func (o *StructsLeadInfo) GetLastEnrichmentTimeOk() (*string, bool)`

GetLastEnrichmentTimeOk returns a tuple with the LastEnrichmentTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastEnrichmentTime

`func (o *StructsLeadInfo) SetLastEnrichmentTime(v string)`

SetLastEnrichmentTime sets LastEnrichmentTime field to given value.

### HasLastEnrichmentTime

`func (o *StructsLeadInfo) HasLastEnrichmentTime() bool`

HasLastEnrichmentTime returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


