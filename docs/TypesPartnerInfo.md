# TypesPartnerInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApprovedDate** | Pointer to [**TypesGcpCosellDate**](TypesGcpCosellDate.md) | The date when the Opportunity was approved. Deprecated: Use ApprovedTime instead. | [optional] 
**ApprovedTime** | Pointer to **string** | Date time when the Opportunity was approved | [optional] 
**ContractExpiryDate** | Pointer to [**TypesGcpCosellDate**](TypesGcpCosellDate.md) | The contract expiration date for the partner. | [optional] 
**Distributor** | Pointer to **string** | The distributor in the case of 2-tier deals. | [optional] 
**ExtensionsCount** | Pointer to **int32** | The number of rebate extensions. | [optional] 
**GcpProjectNumbers** | Pointer to **[]string** | GCP Project numbers associated with the partner. | [optional] 
**IncentiveEligibility** | Pointer to **bool** | Indicates whether the partner is eligible for incentives for this Opportunity. | [optional] 
**IncentiveType** | Pointer to **string** | The type of incentive if the Opportunity is eligible for an incentive. | [optional] 
**RebateExpirationDate** | Pointer to [**TypesGcpCosellDate**](TypesGcpCosellDate.md) | The rebate expiration date for the partner. | [optional] 
**SubBillingAccountId** | Pointer to **string** | The GCP billing subaccount ID. | [optional] 
**SubmitTime** | Pointer to **string** | Date time when the Opportunity was submitted | [optional] 
**SubmittedDate** | Pointer to [**TypesGcpCosellDate**](TypesGcpCosellDate.md) | The date when the Opportunity was last submitted. Deprecated: Use SubmitTime instead. | [optional] 

## Methods

### NewTypesPartnerInfo

`func NewTypesPartnerInfo() *TypesPartnerInfo`

NewTypesPartnerInfo instantiates a new TypesPartnerInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTypesPartnerInfoWithDefaults

`func NewTypesPartnerInfoWithDefaults() *TypesPartnerInfo`

NewTypesPartnerInfoWithDefaults instantiates a new TypesPartnerInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApprovedDate

`func (o *TypesPartnerInfo) GetApprovedDate() TypesGcpCosellDate`

GetApprovedDate returns the ApprovedDate field if non-nil, zero value otherwise.

### GetApprovedDateOk

`func (o *TypesPartnerInfo) GetApprovedDateOk() (*TypesGcpCosellDate, bool)`

GetApprovedDateOk returns a tuple with the ApprovedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApprovedDate

`func (o *TypesPartnerInfo) SetApprovedDate(v TypesGcpCosellDate)`

SetApprovedDate sets ApprovedDate field to given value.

### HasApprovedDate

`func (o *TypesPartnerInfo) HasApprovedDate() bool`

HasApprovedDate returns a boolean if a field has been set.

### GetApprovedTime

`func (o *TypesPartnerInfo) GetApprovedTime() string`

GetApprovedTime returns the ApprovedTime field if non-nil, zero value otherwise.

### GetApprovedTimeOk

`func (o *TypesPartnerInfo) GetApprovedTimeOk() (*string, bool)`

GetApprovedTimeOk returns a tuple with the ApprovedTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApprovedTime

`func (o *TypesPartnerInfo) SetApprovedTime(v string)`

SetApprovedTime sets ApprovedTime field to given value.

### HasApprovedTime

`func (o *TypesPartnerInfo) HasApprovedTime() bool`

HasApprovedTime returns a boolean if a field has been set.

### GetContractExpiryDate

`func (o *TypesPartnerInfo) GetContractExpiryDate() TypesGcpCosellDate`

GetContractExpiryDate returns the ContractExpiryDate field if non-nil, zero value otherwise.

### GetContractExpiryDateOk

`func (o *TypesPartnerInfo) GetContractExpiryDateOk() (*TypesGcpCosellDate, bool)`

GetContractExpiryDateOk returns a tuple with the ContractExpiryDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContractExpiryDate

`func (o *TypesPartnerInfo) SetContractExpiryDate(v TypesGcpCosellDate)`

SetContractExpiryDate sets ContractExpiryDate field to given value.

### HasContractExpiryDate

`func (o *TypesPartnerInfo) HasContractExpiryDate() bool`

HasContractExpiryDate returns a boolean if a field has been set.

### GetDistributor

`func (o *TypesPartnerInfo) GetDistributor() string`

GetDistributor returns the Distributor field if non-nil, zero value otherwise.

### GetDistributorOk

`func (o *TypesPartnerInfo) GetDistributorOk() (*string, bool)`

GetDistributorOk returns a tuple with the Distributor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDistributor

`func (o *TypesPartnerInfo) SetDistributor(v string)`

SetDistributor sets Distributor field to given value.

### HasDistributor

`func (o *TypesPartnerInfo) HasDistributor() bool`

HasDistributor returns a boolean if a field has been set.

### GetExtensionsCount

`func (o *TypesPartnerInfo) GetExtensionsCount() int32`

GetExtensionsCount returns the ExtensionsCount field if non-nil, zero value otherwise.

### GetExtensionsCountOk

`func (o *TypesPartnerInfo) GetExtensionsCountOk() (*int32, bool)`

GetExtensionsCountOk returns a tuple with the ExtensionsCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtensionsCount

`func (o *TypesPartnerInfo) SetExtensionsCount(v int32)`

SetExtensionsCount sets ExtensionsCount field to given value.

### HasExtensionsCount

`func (o *TypesPartnerInfo) HasExtensionsCount() bool`

HasExtensionsCount returns a boolean if a field has been set.

### GetGcpProjectNumbers

`func (o *TypesPartnerInfo) GetGcpProjectNumbers() []string`

GetGcpProjectNumbers returns the GcpProjectNumbers field if non-nil, zero value otherwise.

### GetGcpProjectNumbersOk

`func (o *TypesPartnerInfo) GetGcpProjectNumbersOk() (*[]string, bool)`

GetGcpProjectNumbersOk returns a tuple with the GcpProjectNumbers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpProjectNumbers

`func (o *TypesPartnerInfo) SetGcpProjectNumbers(v []string)`

SetGcpProjectNumbers sets GcpProjectNumbers field to given value.

### HasGcpProjectNumbers

`func (o *TypesPartnerInfo) HasGcpProjectNumbers() bool`

HasGcpProjectNumbers returns a boolean if a field has been set.

### GetIncentiveEligibility

`func (o *TypesPartnerInfo) GetIncentiveEligibility() bool`

GetIncentiveEligibility returns the IncentiveEligibility field if non-nil, zero value otherwise.

### GetIncentiveEligibilityOk

`func (o *TypesPartnerInfo) GetIncentiveEligibilityOk() (*bool, bool)`

GetIncentiveEligibilityOk returns a tuple with the IncentiveEligibility field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncentiveEligibility

`func (o *TypesPartnerInfo) SetIncentiveEligibility(v bool)`

SetIncentiveEligibility sets IncentiveEligibility field to given value.

### HasIncentiveEligibility

`func (o *TypesPartnerInfo) HasIncentiveEligibility() bool`

HasIncentiveEligibility returns a boolean if a field has been set.

### GetIncentiveType

`func (o *TypesPartnerInfo) GetIncentiveType() string`

GetIncentiveType returns the IncentiveType field if non-nil, zero value otherwise.

### GetIncentiveTypeOk

`func (o *TypesPartnerInfo) GetIncentiveTypeOk() (*string, bool)`

GetIncentiveTypeOk returns a tuple with the IncentiveType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncentiveType

`func (o *TypesPartnerInfo) SetIncentiveType(v string)`

SetIncentiveType sets IncentiveType field to given value.

### HasIncentiveType

`func (o *TypesPartnerInfo) HasIncentiveType() bool`

HasIncentiveType returns a boolean if a field has been set.

### GetRebateExpirationDate

`func (o *TypesPartnerInfo) GetRebateExpirationDate() TypesGcpCosellDate`

GetRebateExpirationDate returns the RebateExpirationDate field if non-nil, zero value otherwise.

### GetRebateExpirationDateOk

`func (o *TypesPartnerInfo) GetRebateExpirationDateOk() (*TypesGcpCosellDate, bool)`

GetRebateExpirationDateOk returns a tuple with the RebateExpirationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRebateExpirationDate

`func (o *TypesPartnerInfo) SetRebateExpirationDate(v TypesGcpCosellDate)`

SetRebateExpirationDate sets RebateExpirationDate field to given value.

### HasRebateExpirationDate

`func (o *TypesPartnerInfo) HasRebateExpirationDate() bool`

HasRebateExpirationDate returns a boolean if a field has been set.

### GetSubBillingAccountId

`func (o *TypesPartnerInfo) GetSubBillingAccountId() string`

GetSubBillingAccountId returns the SubBillingAccountId field if non-nil, zero value otherwise.

### GetSubBillingAccountIdOk

`func (o *TypesPartnerInfo) GetSubBillingAccountIdOk() (*string, bool)`

GetSubBillingAccountIdOk returns a tuple with the SubBillingAccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubBillingAccountId

`func (o *TypesPartnerInfo) SetSubBillingAccountId(v string)`

SetSubBillingAccountId sets SubBillingAccountId field to given value.

### HasSubBillingAccountId

`func (o *TypesPartnerInfo) HasSubBillingAccountId() bool`

HasSubBillingAccountId returns a boolean if a field has been set.

### GetSubmitTime

`func (o *TypesPartnerInfo) GetSubmitTime() string`

GetSubmitTime returns the SubmitTime field if non-nil, zero value otherwise.

### GetSubmitTimeOk

`func (o *TypesPartnerInfo) GetSubmitTimeOk() (*string, bool)`

GetSubmitTimeOk returns a tuple with the SubmitTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmitTime

`func (o *TypesPartnerInfo) SetSubmitTime(v string)`

SetSubmitTime sets SubmitTime field to given value.

### HasSubmitTime

`func (o *TypesPartnerInfo) HasSubmitTime() bool`

HasSubmitTime returns a boolean if a field has been set.

### GetSubmittedDate

`func (o *TypesPartnerInfo) GetSubmittedDate() TypesGcpCosellDate`

GetSubmittedDate returns the SubmittedDate field if non-nil, zero value otherwise.

### GetSubmittedDateOk

`func (o *TypesPartnerInfo) GetSubmittedDateOk() (*TypesGcpCosellDate, bool)`

GetSubmittedDateOk returns a tuple with the SubmittedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmittedDate

`func (o *TypesPartnerInfo) SetSubmittedDate(v TypesGcpCosellDate)`

SetSubmittedDate sets SubmittedDate field to given value.

### HasSubmittedDate

`func (o *TypesPartnerInfo) HasSubmittedDate() bool`

HasSubmittedDate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


