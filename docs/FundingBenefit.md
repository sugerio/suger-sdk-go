# FundingBenefit

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AllocatedAmount** | Pointer to **string** | AllocatedAmount is the total AWS set aside. Nil when the kind does not carry it. | [optional] 
**AllocationId** | Pointer to **string** | AllocationID is the AWS benefit allocation id (&#x60;ben-alloc-...&#x60;). | [optional] 
**Arn** | Pointer to **string** | Arn is the allocation&#39;s ARN, the form a funding application&#39;s AssociatedResources names the wallet it draws on in. | [optional] 
**BenefitId** | Pointer to **string** | BenefitID is the AWS benefit this allocation draws on (&#x60;ben-...&#x60;). | [optional] 
**Catalog** | Pointer to **string** | Catalog is the AWS catalog the allocation lives in — \&quot;AWS\&quot; in production, \&quot;Sandbox\&quot; in test. | [optional] 
**Currency** | Pointer to **string** | Currency is the currency of every amount above. | [optional] 
**DisbursedAmount** | Pointer to **string** | DisbursedAmount is cash already paid out. Disbursement only. | [optional] 
**ExpiresAt** | Pointer to **time.Time** | ExpiresAt is when it stops being drawable. An expired allocation still appears here, with its remaining amount, because \&quot;why can we not use this\&quot; is a question worth answering. | [optional] 
**FulfillmentType** | Pointer to **string** | FulfillmentType says which amounts below are populated: &#x60;consumable&#x60; carries all three, &#x60;credit&#x60; carries allocated and issued, and &#x60;disbursement&#x60; carries disbursed. Access-type allocations — non-monetary benefits with no balance — are not returned, as in the console wallet. The wallet shows only the consumable kind, because its donut needs all three; this API returns each wallet whatever its monetary kind and names which it is. Per-application drawdowns — cash claims and credit issued against a funding application — draw on a wallet already listed and are not returned. | [optional] 
**FundingApplicationId** | Pointer to **string** | FundingApplicationID is the Suger row this allocation was read from. | [optional] 
**IssuedAmount** | Pointer to **string** | IssuedAmount is the value of credit codes issued. Credit only. | [optional] 
**Name** | Pointer to **string** | Name is AWS&#39;s own name for the allocation. | [optional] 
**Program** | Pointer to **string** | Program is the funding program this benefit belongs to — MDF, POC, MAP, ISVWMP, \&quot;MPOPP:Grow\&quot;, \&quot;MPOPP:Activate\&quot;, \&quot;PIF:SCA GenAI POC\&quot; or \&quot;PIF:SCA GenAI MDF\&quot;. Empty when the benefit id is not one Suger recognises for the allocation&#39;s catalog, which is why BenefitID is returned alongside it rather than replaced by it. | [optional] 
**RemainingAmount** | Pointer to **string** | RemainingAmount is what is left to draw — the figure \&quot;how much funding do we have left\&quot; asks for. Consumable only. | [optional] 
**StartsAt** | Pointer to **time.Time** | StartsAt is when the allocation becomes drawable. | [optional] 
**Status** | Pointer to **string** | Status is the allocation&#39;s AWS status; only an active one can be drawn against. | [optional] 
**StatusReason** | Pointer to **string** | StatusReason explains a non-active status when AWS gave one. | [optional] 
**UtilizedAmount** | Pointer to **string** | UtilizedAmount is how much has been drawn. Consumable only. | [optional] 

## Methods

### NewFundingBenefit

`func NewFundingBenefit() *FundingBenefit`

NewFundingBenefit instantiates a new FundingBenefit object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFundingBenefitWithDefaults

`func NewFundingBenefitWithDefaults() *FundingBenefit`

NewFundingBenefitWithDefaults instantiates a new FundingBenefit object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAllocatedAmount

`func (o *FundingBenefit) GetAllocatedAmount() string`

GetAllocatedAmount returns the AllocatedAmount field if non-nil, zero value otherwise.

### GetAllocatedAmountOk

`func (o *FundingBenefit) GetAllocatedAmountOk() (*string, bool)`

GetAllocatedAmountOk returns a tuple with the AllocatedAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllocatedAmount

`func (o *FundingBenefit) SetAllocatedAmount(v string)`

SetAllocatedAmount sets AllocatedAmount field to given value.

### HasAllocatedAmount

`func (o *FundingBenefit) HasAllocatedAmount() bool`

HasAllocatedAmount returns a boolean if a field has been set.

### GetAllocationId

`func (o *FundingBenefit) GetAllocationId() string`

GetAllocationId returns the AllocationId field if non-nil, zero value otherwise.

### GetAllocationIdOk

`func (o *FundingBenefit) GetAllocationIdOk() (*string, bool)`

GetAllocationIdOk returns a tuple with the AllocationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllocationId

`func (o *FundingBenefit) SetAllocationId(v string)`

SetAllocationId sets AllocationId field to given value.

### HasAllocationId

`func (o *FundingBenefit) HasAllocationId() bool`

HasAllocationId returns a boolean if a field has been set.

### GetArn

`func (o *FundingBenefit) GetArn() string`

GetArn returns the Arn field if non-nil, zero value otherwise.

### GetArnOk

`func (o *FundingBenefit) GetArnOk() (*string, bool)`

GetArnOk returns a tuple with the Arn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArn

`func (o *FundingBenefit) SetArn(v string)`

SetArn sets Arn field to given value.

### HasArn

`func (o *FundingBenefit) HasArn() bool`

HasArn returns a boolean if a field has been set.

### GetBenefitId

`func (o *FundingBenefit) GetBenefitId() string`

GetBenefitId returns the BenefitId field if non-nil, zero value otherwise.

### GetBenefitIdOk

`func (o *FundingBenefit) GetBenefitIdOk() (*string, bool)`

GetBenefitIdOk returns a tuple with the BenefitId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBenefitId

`func (o *FundingBenefit) SetBenefitId(v string)`

SetBenefitId sets BenefitId field to given value.

### HasBenefitId

`func (o *FundingBenefit) HasBenefitId() bool`

HasBenefitId returns a boolean if a field has been set.

### GetCatalog

`func (o *FundingBenefit) GetCatalog() string`

GetCatalog returns the Catalog field if non-nil, zero value otherwise.

### GetCatalogOk

`func (o *FundingBenefit) GetCatalogOk() (*string, bool)`

GetCatalogOk returns a tuple with the Catalog field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCatalog

`func (o *FundingBenefit) SetCatalog(v string)`

SetCatalog sets Catalog field to given value.

### HasCatalog

`func (o *FundingBenefit) HasCatalog() bool`

HasCatalog returns a boolean if a field has been set.

### GetCurrency

`func (o *FundingBenefit) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *FundingBenefit) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *FundingBenefit) SetCurrency(v string)`

SetCurrency sets Currency field to given value.

### HasCurrency

`func (o *FundingBenefit) HasCurrency() bool`

HasCurrency returns a boolean if a field has been set.

### GetDisbursedAmount

`func (o *FundingBenefit) GetDisbursedAmount() string`

GetDisbursedAmount returns the DisbursedAmount field if non-nil, zero value otherwise.

### GetDisbursedAmountOk

`func (o *FundingBenefit) GetDisbursedAmountOk() (*string, bool)`

GetDisbursedAmountOk returns a tuple with the DisbursedAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisbursedAmount

`func (o *FundingBenefit) SetDisbursedAmount(v string)`

SetDisbursedAmount sets DisbursedAmount field to given value.

### HasDisbursedAmount

`func (o *FundingBenefit) HasDisbursedAmount() bool`

HasDisbursedAmount returns a boolean if a field has been set.

### GetExpiresAt

`func (o *FundingBenefit) GetExpiresAt() time.Time`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *FundingBenefit) GetExpiresAtOk() (*time.Time, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *FundingBenefit) SetExpiresAt(v time.Time)`

SetExpiresAt sets ExpiresAt field to given value.

### HasExpiresAt

`func (o *FundingBenefit) HasExpiresAt() bool`

HasExpiresAt returns a boolean if a field has been set.

### GetFulfillmentType

`func (o *FundingBenefit) GetFulfillmentType() string`

GetFulfillmentType returns the FulfillmentType field if non-nil, zero value otherwise.

### GetFulfillmentTypeOk

`func (o *FundingBenefit) GetFulfillmentTypeOk() (*string, bool)`

GetFulfillmentTypeOk returns a tuple with the FulfillmentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFulfillmentType

`func (o *FundingBenefit) SetFulfillmentType(v string)`

SetFulfillmentType sets FulfillmentType field to given value.

### HasFulfillmentType

`func (o *FundingBenefit) HasFulfillmentType() bool`

HasFulfillmentType returns a boolean if a field has been set.

### GetFundingApplicationId

`func (o *FundingBenefit) GetFundingApplicationId() string`

GetFundingApplicationId returns the FundingApplicationId field if non-nil, zero value otherwise.

### GetFundingApplicationIdOk

`func (o *FundingBenefit) GetFundingApplicationIdOk() (*string, bool)`

GetFundingApplicationIdOk returns a tuple with the FundingApplicationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFundingApplicationId

`func (o *FundingBenefit) SetFundingApplicationId(v string)`

SetFundingApplicationId sets FundingApplicationId field to given value.

### HasFundingApplicationId

`func (o *FundingBenefit) HasFundingApplicationId() bool`

HasFundingApplicationId returns a boolean if a field has been set.

### GetIssuedAmount

`func (o *FundingBenefit) GetIssuedAmount() string`

GetIssuedAmount returns the IssuedAmount field if non-nil, zero value otherwise.

### GetIssuedAmountOk

`func (o *FundingBenefit) GetIssuedAmountOk() (*string, bool)`

GetIssuedAmountOk returns a tuple with the IssuedAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIssuedAmount

`func (o *FundingBenefit) SetIssuedAmount(v string)`

SetIssuedAmount sets IssuedAmount field to given value.

### HasIssuedAmount

`func (o *FundingBenefit) HasIssuedAmount() bool`

HasIssuedAmount returns a boolean if a field has been set.

### GetName

`func (o *FundingBenefit) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *FundingBenefit) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *FundingBenefit) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *FundingBenefit) HasName() bool`

HasName returns a boolean if a field has been set.

### GetProgram

`func (o *FundingBenefit) GetProgram() string`

GetProgram returns the Program field if non-nil, zero value otherwise.

### GetProgramOk

`func (o *FundingBenefit) GetProgramOk() (*string, bool)`

GetProgramOk returns a tuple with the Program field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProgram

`func (o *FundingBenefit) SetProgram(v string)`

SetProgram sets Program field to given value.

### HasProgram

`func (o *FundingBenefit) HasProgram() bool`

HasProgram returns a boolean if a field has been set.

### GetRemainingAmount

`func (o *FundingBenefit) GetRemainingAmount() string`

GetRemainingAmount returns the RemainingAmount field if non-nil, zero value otherwise.

### GetRemainingAmountOk

`func (o *FundingBenefit) GetRemainingAmountOk() (*string, bool)`

GetRemainingAmountOk returns a tuple with the RemainingAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemainingAmount

`func (o *FundingBenefit) SetRemainingAmount(v string)`

SetRemainingAmount sets RemainingAmount field to given value.

### HasRemainingAmount

`func (o *FundingBenefit) HasRemainingAmount() bool`

HasRemainingAmount returns a boolean if a field has been set.

### GetStartsAt

`func (o *FundingBenefit) GetStartsAt() time.Time`

GetStartsAt returns the StartsAt field if non-nil, zero value otherwise.

### GetStartsAtOk

`func (o *FundingBenefit) GetStartsAtOk() (*time.Time, bool)`

GetStartsAtOk returns a tuple with the StartsAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartsAt

`func (o *FundingBenefit) SetStartsAt(v time.Time)`

SetStartsAt sets StartsAt field to given value.

### HasStartsAt

`func (o *FundingBenefit) HasStartsAt() bool`

HasStartsAt returns a boolean if a field has been set.

### GetStatus

`func (o *FundingBenefit) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *FundingBenefit) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *FundingBenefit) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *FundingBenefit) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetStatusReason

`func (o *FundingBenefit) GetStatusReason() string`

GetStatusReason returns the StatusReason field if non-nil, zero value otherwise.

### GetStatusReasonOk

`func (o *FundingBenefit) GetStatusReasonOk() (*string, bool)`

GetStatusReasonOk returns a tuple with the StatusReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusReason

`func (o *FundingBenefit) SetStatusReason(v string)`

SetStatusReason sets StatusReason field to given value.

### HasStatusReason

`func (o *FundingBenefit) HasStatusReason() bool`

HasStatusReason returns a boolean if a field has been set.

### GetUtilizedAmount

`func (o *FundingBenefit) GetUtilizedAmount() string`

GetUtilizedAmount returns the UtilizedAmount field if non-nil, zero value otherwise.

### GetUtilizedAmountOk

`func (o *FundingBenefit) GetUtilizedAmountOk() (*string, bool)`

GetUtilizedAmountOk returns a tuple with the UtilizedAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUtilizedAmount

`func (o *FundingBenefit) SetUtilizedAmount(v string)`

SetUtilizedAmount sets UtilizedAmount field to given value.

### HasUtilizedAmount

`func (o *FundingBenefit) HasUtilizedAmount() bool`

HasUtilizedAmount returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


