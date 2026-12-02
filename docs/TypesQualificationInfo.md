# TypesQualificationInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Authority** | Pointer to **string** | Required. Authority. Cannot be edited after the Opportunity is Approved. | [optional] 
**Budget** | Pointer to **string** | Required. Budget. Cannot be edited after the Opportunity is Approved. | [optional] 
**CampaignCode** | Pointer to **string** | Optional. Valid campaign name for the selected customer&#39;s region and products | [optional] 
**ContractLengthMonths** | Pointer to **int32** | Required. Contract terms in months. | [optional] 
**DealNumber** | Pointer to **string** | Output only. System generated unique deal identifier. | [optional] 
**DealSize** | Pointer to [**TypesGCPMoney**](TypesGCPMoney.md) | Required. Target budget/estimated cost. Cannot be edited after the Opportunity is Approved. | [optional] 
**DecisionPhase** | Pointer to **string** | Required. Decision Phase. | [optional] 
**EstimatedCloseDate** | Pointer to [**TypesGcpCosellDate**](TypesGcpCosellDate.md) | Required. Target deal close date in UTC. Cannot be edited after the Opportunity is Approved. | [optional] 
**LegalLanguageAccepted** | Pointer to **bool** | Required. Is the legal_language accepted? Needs to be true for the Opportunity to be created. | [optional] 
**MsspDeal** | Pointer to **bool** | Optional. Flag to highlight if the partner will also act as MSSP (Managed Security Service Provided). | [optional] 
**Need** | Pointer to **string** | Required. Need. Cannot be edited after the Opportunity is Approved. | [optional] 
**OperationType** | Pointer to **string** | Required. Transaction Operation type for which the Opportunity is being created. | [optional] 
**PublicSector** | Pointer to **bool** | Optional. Is the customer is a public sector organization and requires competing offers from multiple vendors. Can be edited after the Opportunity is approved. Default: false. | [optional] 
**Quantity** | Pointer to **int32** | Optional. Number of seats or licenses. Default: 1. Can&#39;t be edited after the Opportunity is Accepted. | [optional] 
**Timeline** | Pointer to **string** | Required. Timeline. Cannot be edited after the Opportunity is Approved. | [optional] 

## Methods

### NewTypesQualificationInfo

`func NewTypesQualificationInfo() *TypesQualificationInfo`

NewTypesQualificationInfo instantiates a new TypesQualificationInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTypesQualificationInfoWithDefaults

`func NewTypesQualificationInfoWithDefaults() *TypesQualificationInfo`

NewTypesQualificationInfoWithDefaults instantiates a new TypesQualificationInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthority

`func (o *TypesQualificationInfo) GetAuthority() string`

GetAuthority returns the Authority field if non-nil, zero value otherwise.

### GetAuthorityOk

`func (o *TypesQualificationInfo) GetAuthorityOk() (*string, bool)`

GetAuthorityOk returns a tuple with the Authority field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthority

`func (o *TypesQualificationInfo) SetAuthority(v string)`

SetAuthority sets Authority field to given value.

### HasAuthority

`func (o *TypesQualificationInfo) HasAuthority() bool`

HasAuthority returns a boolean if a field has been set.

### GetBudget

`func (o *TypesQualificationInfo) GetBudget() string`

GetBudget returns the Budget field if non-nil, zero value otherwise.

### GetBudgetOk

`func (o *TypesQualificationInfo) GetBudgetOk() (*string, bool)`

GetBudgetOk returns a tuple with the Budget field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBudget

`func (o *TypesQualificationInfo) SetBudget(v string)`

SetBudget sets Budget field to given value.

### HasBudget

`func (o *TypesQualificationInfo) HasBudget() bool`

HasBudget returns a boolean if a field has been set.

### GetCampaignCode

`func (o *TypesQualificationInfo) GetCampaignCode() string`

GetCampaignCode returns the CampaignCode field if non-nil, zero value otherwise.

### GetCampaignCodeOk

`func (o *TypesQualificationInfo) GetCampaignCodeOk() (*string, bool)`

GetCampaignCodeOk returns a tuple with the CampaignCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCampaignCode

`func (o *TypesQualificationInfo) SetCampaignCode(v string)`

SetCampaignCode sets CampaignCode field to given value.

### HasCampaignCode

`func (o *TypesQualificationInfo) HasCampaignCode() bool`

HasCampaignCode returns a boolean if a field has been set.

### GetContractLengthMonths

`func (o *TypesQualificationInfo) GetContractLengthMonths() int32`

GetContractLengthMonths returns the ContractLengthMonths field if non-nil, zero value otherwise.

### GetContractLengthMonthsOk

`func (o *TypesQualificationInfo) GetContractLengthMonthsOk() (*int32, bool)`

GetContractLengthMonthsOk returns a tuple with the ContractLengthMonths field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContractLengthMonths

`func (o *TypesQualificationInfo) SetContractLengthMonths(v int32)`

SetContractLengthMonths sets ContractLengthMonths field to given value.

### HasContractLengthMonths

`func (o *TypesQualificationInfo) HasContractLengthMonths() bool`

HasContractLengthMonths returns a boolean if a field has been set.

### GetDealNumber

`func (o *TypesQualificationInfo) GetDealNumber() string`

GetDealNumber returns the DealNumber field if non-nil, zero value otherwise.

### GetDealNumberOk

`func (o *TypesQualificationInfo) GetDealNumberOk() (*string, bool)`

GetDealNumberOk returns a tuple with the DealNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDealNumber

`func (o *TypesQualificationInfo) SetDealNumber(v string)`

SetDealNumber sets DealNumber field to given value.

### HasDealNumber

`func (o *TypesQualificationInfo) HasDealNumber() bool`

HasDealNumber returns a boolean if a field has been set.

### GetDealSize

`func (o *TypesQualificationInfo) GetDealSize() TypesGCPMoney`

GetDealSize returns the DealSize field if non-nil, zero value otherwise.

### GetDealSizeOk

`func (o *TypesQualificationInfo) GetDealSizeOk() (*TypesGCPMoney, bool)`

GetDealSizeOk returns a tuple with the DealSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDealSize

`func (o *TypesQualificationInfo) SetDealSize(v TypesGCPMoney)`

SetDealSize sets DealSize field to given value.

### HasDealSize

`func (o *TypesQualificationInfo) HasDealSize() bool`

HasDealSize returns a boolean if a field has been set.

### GetDecisionPhase

`func (o *TypesQualificationInfo) GetDecisionPhase() string`

GetDecisionPhase returns the DecisionPhase field if non-nil, zero value otherwise.

### GetDecisionPhaseOk

`func (o *TypesQualificationInfo) GetDecisionPhaseOk() (*string, bool)`

GetDecisionPhaseOk returns a tuple with the DecisionPhase field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDecisionPhase

`func (o *TypesQualificationInfo) SetDecisionPhase(v string)`

SetDecisionPhase sets DecisionPhase field to given value.

### HasDecisionPhase

`func (o *TypesQualificationInfo) HasDecisionPhase() bool`

HasDecisionPhase returns a boolean if a field has been set.

### GetEstimatedCloseDate

`func (o *TypesQualificationInfo) GetEstimatedCloseDate() TypesGcpCosellDate`

GetEstimatedCloseDate returns the EstimatedCloseDate field if non-nil, zero value otherwise.

### GetEstimatedCloseDateOk

`func (o *TypesQualificationInfo) GetEstimatedCloseDateOk() (*TypesGcpCosellDate, bool)`

GetEstimatedCloseDateOk returns a tuple with the EstimatedCloseDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimatedCloseDate

`func (o *TypesQualificationInfo) SetEstimatedCloseDate(v TypesGcpCosellDate)`

SetEstimatedCloseDate sets EstimatedCloseDate field to given value.

### HasEstimatedCloseDate

`func (o *TypesQualificationInfo) HasEstimatedCloseDate() bool`

HasEstimatedCloseDate returns a boolean if a field has been set.

### GetLegalLanguageAccepted

`func (o *TypesQualificationInfo) GetLegalLanguageAccepted() bool`

GetLegalLanguageAccepted returns the LegalLanguageAccepted field if non-nil, zero value otherwise.

### GetLegalLanguageAcceptedOk

`func (o *TypesQualificationInfo) GetLegalLanguageAcceptedOk() (*bool, bool)`

GetLegalLanguageAcceptedOk returns a tuple with the LegalLanguageAccepted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLegalLanguageAccepted

`func (o *TypesQualificationInfo) SetLegalLanguageAccepted(v bool)`

SetLegalLanguageAccepted sets LegalLanguageAccepted field to given value.

### HasLegalLanguageAccepted

`func (o *TypesQualificationInfo) HasLegalLanguageAccepted() bool`

HasLegalLanguageAccepted returns a boolean if a field has been set.

### GetMsspDeal

`func (o *TypesQualificationInfo) GetMsspDeal() bool`

GetMsspDeal returns the MsspDeal field if non-nil, zero value otherwise.

### GetMsspDealOk

`func (o *TypesQualificationInfo) GetMsspDealOk() (*bool, bool)`

GetMsspDealOk returns a tuple with the MsspDeal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMsspDeal

`func (o *TypesQualificationInfo) SetMsspDeal(v bool)`

SetMsspDeal sets MsspDeal field to given value.

### HasMsspDeal

`func (o *TypesQualificationInfo) HasMsspDeal() bool`

HasMsspDeal returns a boolean if a field has been set.

### GetNeed

`func (o *TypesQualificationInfo) GetNeed() string`

GetNeed returns the Need field if non-nil, zero value otherwise.

### GetNeedOk

`func (o *TypesQualificationInfo) GetNeedOk() (*string, bool)`

GetNeedOk returns a tuple with the Need field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNeed

`func (o *TypesQualificationInfo) SetNeed(v string)`

SetNeed sets Need field to given value.

### HasNeed

`func (o *TypesQualificationInfo) HasNeed() bool`

HasNeed returns a boolean if a field has been set.

### GetOperationType

`func (o *TypesQualificationInfo) GetOperationType() string`

GetOperationType returns the OperationType field if non-nil, zero value otherwise.

### GetOperationTypeOk

`func (o *TypesQualificationInfo) GetOperationTypeOk() (*string, bool)`

GetOperationTypeOk returns a tuple with the OperationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperationType

`func (o *TypesQualificationInfo) SetOperationType(v string)`

SetOperationType sets OperationType field to given value.

### HasOperationType

`func (o *TypesQualificationInfo) HasOperationType() bool`

HasOperationType returns a boolean if a field has been set.

### GetPublicSector

`func (o *TypesQualificationInfo) GetPublicSector() bool`

GetPublicSector returns the PublicSector field if non-nil, zero value otherwise.

### GetPublicSectorOk

`func (o *TypesQualificationInfo) GetPublicSectorOk() (*bool, bool)`

GetPublicSectorOk returns a tuple with the PublicSector field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicSector

`func (o *TypesQualificationInfo) SetPublicSector(v bool)`

SetPublicSector sets PublicSector field to given value.

### HasPublicSector

`func (o *TypesQualificationInfo) HasPublicSector() bool`

HasPublicSector returns a boolean if a field has been set.

### GetQuantity

`func (o *TypesQualificationInfo) GetQuantity() int32`

GetQuantity returns the Quantity field if non-nil, zero value otherwise.

### GetQuantityOk

`func (o *TypesQualificationInfo) GetQuantityOk() (*int32, bool)`

GetQuantityOk returns a tuple with the Quantity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuantity

`func (o *TypesQualificationInfo) SetQuantity(v int32)`

SetQuantity sets Quantity field to given value.

### HasQuantity

`func (o *TypesQualificationInfo) HasQuantity() bool`

HasQuantity returns a boolean if a field has been set.

### GetTimeline

`func (o *TypesQualificationInfo) GetTimeline() string`

GetTimeline returns the Timeline field if non-nil, zero value otherwise.

### GetTimelineOk

`func (o *TypesQualificationInfo) GetTimelineOk() (*string, bool)`

GetTimelineOk returns a tuple with the Timeline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeline

`func (o *TypesQualificationInfo) SetTimeline(v string)`

SetTimeline sets Timeline field to given value.

### HasTimeline

`func (o *TypesQualificationInfo) HasTimeline() bool`

HasTimeline returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


