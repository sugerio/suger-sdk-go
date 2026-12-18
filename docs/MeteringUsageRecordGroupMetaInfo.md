# MeteringUsageRecordGroupMetaInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SkipValidation** | Pointer to **bool** | If it is true, the validation of the usage record group is skipped. | [optional] 
**BillableRecords** | Pointer to [**[]MeteringUsageRecord**](MeteringUsageRecord.md) | for usage metering API v2 | [optional] 
**ChargebeeCreditAmount** | Pointer to **float32** | The credit this record granted, as a Chargebee currency amount, added to the entitlement term&#39;s credit as-is. Set only on credit markers. | [optional] 
**ChargebeeCreditGranted** | Pointer to **bool** | Whether the credit in ChargebeeCreditAmount was actually granted on the entitlement term. The marker is written before the grant, so a record carrying an amount with this false is an interrupted grant that the next sync completes rather than leaving the buyer over-billed. | [optional] 
**ChargebeeCumulativeAmount** | Pointer to **float32** | The running total accounted for so far for the window, major units. Settlement lowers it to the net invoiced figure, so it is not what the live step diffs against. | [optional] 
**ChargebeeGrossAmount** | Pointer to **float32** | The gross Chargebee figure this record was built from, major units. The live counter is gross and never moves when a discount or a void lowers the cumulative, so the live step diffs against this to tell real new usage from an accounting adjustment. | [optional] 
**ChargebeeInvoiceID** | Pointer to **string** | The Chargebee invoice this record settled. Empty on records the hourly step wrote, which read the usage counter before any invoice existed. | [optional] 
**ChargebeeMeteredItemPriceID** | Pointer to **string** | The Chargebee metered addon item price the usage belongs to. | [optional] 
**ChargebeeSubscriptionID** | Pointer to **string** | The Chargebee subscription the usage belongs to. Set on records with source CHARGEBEE. | [optional] 
**ChargebeeUsageDateFrom** | Pointer to **int32** | The start of the Chargebee billing window as unix seconds, matched as an integer. | [optional] 
**ErpInvoiceID** | Pointer to **string** | ERP invoice ID for tracking usage against external ERP service. | [optional] 
**LagoAmount** | Pointer to **float32** | The lago amount (in dollars) of the customer. This field keeps the largest of the monthly amount. So it can only be updated when the invoice month increases. | [optional] 
**LagoSubscriptionID** | Pointer to **string** | The lago subscription ID of the customer. | [optional] 
**LagoUsageStartTime** | Pointer to **time.Time** | The lago usage start time of the customer usage. | [optional] 
**MetronomeContractIDs** | Pointer to **[]string** | The Metronome contracts whose usage this quantity record holds; several can go to one entitlement in one hour. | [optional] 
**MetronomeCustomerPlanID** | Pointer to **string** | The Metronome customer plan whose usage this quantity record holds. | [optional] 
**MetronomeDailyCostAmount** | Pointer to **float32** | The metronome daily cost amount (in dollars) of the customer. | [optional] 
**MetronomeInvoiceCreditBack** | Pointer to **bool** | Whether the metronome invoice has been credited back. | [optional] 
**MetronomeInvoiceCreditBackAmount** | Pointer to **float32** | The metronome invoice amount (in dollars) of the customer. | [optional] 
**MetronomeInvoiceID** | Pointer to **string** | The metronome invoice ID of the customer. | [optional] 
**MetronomeMonthlyInvoiceAmount** | Pointer to **float32** | The metronome monthly invoice amount (in dollars) of the customer. This field keeps the largest amount of the invoice month. So it can only be updated when the invoice month increases. | [optional] 
**MetronomeMonthlyInvoiceAmountAdjusted** | Pointer to **float32** | The metronome monthly invoice amount (in dollars) of the customer, which is adjusted by the seller. This field is populated only when the invoice amount is decreased by the seller via credit granting. | [optional] 
**OrbInvoiceCreditBack** | Pointer to **bool** | Whether the void orb invoice has been credited back. | [optional] 
**OrbInvoiceCreditBackAmount** | Pointer to **float32** | The credited-back amount (in dollars) for a voided orb invoice. | [optional] 
**OrbInvoiceID** | Pointer to **string** | The orb invoice ID of the customer. | [optional] 
**OrbSubscriptionIDs** | Pointer to **[]string** | The Orb subscriptions whose usage this record holds. Set on records with source ORB. | [optional] 
**OriginRecords** | Pointer to **map[string]float32** | The original records reported by the customer before conversion. If no dimension mapping is applied, this field is the same as the records field. | [optional] 
**ReportErrorMessage** | Pointer to **string** | The marketplace error from the hourly report that last failed for this group, or the reason Snowflake rejected its charge. Set when the group becomes REPORT_FAILED or REJECTED and cleared on the next status change. | [optional] 
**Source** | Pointer to [**UsageRecordGroupSource**](UsageRecordGroupSource.md) | The source of the usage record group. Can be from Suger API or other third party services, such as Metronome. | [optional] 
**StripeInvoiceID** | Pointer to **string** |  | [optional] 
**StripePeriodEndTime** | Pointer to **time.Time** | The stripe period end time of the summary or invoice. UTC time in format \&quot;YYYY-MM-DDTHH:MM:SSZ\&quot;. | [optional] 
**StripePeriodStartTime** | Pointer to **time.Time** | The stripe period start time of the summary or invoice. UTC time in format \&quot;YYYY-MM-DDTHH:MM:SSZ\&quot;. | [optional] 
**StripeSubscriptionItemID** | Pointer to **string** |  | [optional] 
**StripeUsageRecordSummaryID** | Pointer to **string** |  | [optional] 
**StripeUsageRecordSummaryTotalUsage** | Pointer to **int32** |  | [optional] 
**Timestamp** | Pointer to **time.Time** | The timestamp (UTC) of when the usage records were generated. Optional, if not provided, the current report timestamp will be used. | [optional] 
**UsageAllocations** | Pointer to [**map[string][]UsageAllocation**](array.md) | usage allocation information, dimension key -&gt; UsageAllocation array. Only supported for AWS marketplace usage metering at this moment. | [optional] 

## Methods

### NewMeteringUsageRecordGroupMetaInfo

`func NewMeteringUsageRecordGroupMetaInfo() *MeteringUsageRecordGroupMetaInfo`

NewMeteringUsageRecordGroupMetaInfo instantiates a new MeteringUsageRecordGroupMetaInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMeteringUsageRecordGroupMetaInfoWithDefaults

`func NewMeteringUsageRecordGroupMetaInfoWithDefaults() *MeteringUsageRecordGroupMetaInfo`

NewMeteringUsageRecordGroupMetaInfoWithDefaults instantiates a new MeteringUsageRecordGroupMetaInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSkipValidation

`func (o *MeteringUsageRecordGroupMetaInfo) GetSkipValidation() bool`

GetSkipValidation returns the SkipValidation field if non-nil, zero value otherwise.

### GetSkipValidationOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetSkipValidationOk() (*bool, bool)`

GetSkipValidationOk returns a tuple with the SkipValidation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipValidation

`func (o *MeteringUsageRecordGroupMetaInfo) SetSkipValidation(v bool)`

SetSkipValidation sets SkipValidation field to given value.

### HasSkipValidation

`func (o *MeteringUsageRecordGroupMetaInfo) HasSkipValidation() bool`

HasSkipValidation returns a boolean if a field has been set.

### GetBillableRecords

`func (o *MeteringUsageRecordGroupMetaInfo) GetBillableRecords() []MeteringUsageRecord`

GetBillableRecords returns the BillableRecords field if non-nil, zero value otherwise.

### GetBillableRecordsOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetBillableRecordsOk() (*[]MeteringUsageRecord, bool)`

GetBillableRecordsOk returns a tuple with the BillableRecords field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBillableRecords

`func (o *MeteringUsageRecordGroupMetaInfo) SetBillableRecords(v []MeteringUsageRecord)`

SetBillableRecords sets BillableRecords field to given value.

### HasBillableRecords

`func (o *MeteringUsageRecordGroupMetaInfo) HasBillableRecords() bool`

HasBillableRecords returns a boolean if a field has been set.

### GetChargebeeCreditAmount

`func (o *MeteringUsageRecordGroupMetaInfo) GetChargebeeCreditAmount() float32`

GetChargebeeCreditAmount returns the ChargebeeCreditAmount field if non-nil, zero value otherwise.

### GetChargebeeCreditAmountOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetChargebeeCreditAmountOk() (*float32, bool)`

GetChargebeeCreditAmountOk returns a tuple with the ChargebeeCreditAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargebeeCreditAmount

`func (o *MeteringUsageRecordGroupMetaInfo) SetChargebeeCreditAmount(v float32)`

SetChargebeeCreditAmount sets ChargebeeCreditAmount field to given value.

### HasChargebeeCreditAmount

`func (o *MeteringUsageRecordGroupMetaInfo) HasChargebeeCreditAmount() bool`

HasChargebeeCreditAmount returns a boolean if a field has been set.

### GetChargebeeCreditGranted

`func (o *MeteringUsageRecordGroupMetaInfo) GetChargebeeCreditGranted() bool`

GetChargebeeCreditGranted returns the ChargebeeCreditGranted field if non-nil, zero value otherwise.

### GetChargebeeCreditGrantedOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetChargebeeCreditGrantedOk() (*bool, bool)`

GetChargebeeCreditGrantedOk returns a tuple with the ChargebeeCreditGranted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargebeeCreditGranted

`func (o *MeteringUsageRecordGroupMetaInfo) SetChargebeeCreditGranted(v bool)`

SetChargebeeCreditGranted sets ChargebeeCreditGranted field to given value.

### HasChargebeeCreditGranted

`func (o *MeteringUsageRecordGroupMetaInfo) HasChargebeeCreditGranted() bool`

HasChargebeeCreditGranted returns a boolean if a field has been set.

### GetChargebeeCumulativeAmount

`func (o *MeteringUsageRecordGroupMetaInfo) GetChargebeeCumulativeAmount() float32`

GetChargebeeCumulativeAmount returns the ChargebeeCumulativeAmount field if non-nil, zero value otherwise.

### GetChargebeeCumulativeAmountOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetChargebeeCumulativeAmountOk() (*float32, bool)`

GetChargebeeCumulativeAmountOk returns a tuple with the ChargebeeCumulativeAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargebeeCumulativeAmount

`func (o *MeteringUsageRecordGroupMetaInfo) SetChargebeeCumulativeAmount(v float32)`

SetChargebeeCumulativeAmount sets ChargebeeCumulativeAmount field to given value.

### HasChargebeeCumulativeAmount

`func (o *MeteringUsageRecordGroupMetaInfo) HasChargebeeCumulativeAmount() bool`

HasChargebeeCumulativeAmount returns a boolean if a field has been set.

### GetChargebeeGrossAmount

`func (o *MeteringUsageRecordGroupMetaInfo) GetChargebeeGrossAmount() float32`

GetChargebeeGrossAmount returns the ChargebeeGrossAmount field if non-nil, zero value otherwise.

### GetChargebeeGrossAmountOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetChargebeeGrossAmountOk() (*float32, bool)`

GetChargebeeGrossAmountOk returns a tuple with the ChargebeeGrossAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargebeeGrossAmount

`func (o *MeteringUsageRecordGroupMetaInfo) SetChargebeeGrossAmount(v float32)`

SetChargebeeGrossAmount sets ChargebeeGrossAmount field to given value.

### HasChargebeeGrossAmount

`func (o *MeteringUsageRecordGroupMetaInfo) HasChargebeeGrossAmount() bool`

HasChargebeeGrossAmount returns a boolean if a field has been set.

### GetChargebeeInvoiceID

`func (o *MeteringUsageRecordGroupMetaInfo) GetChargebeeInvoiceID() string`

GetChargebeeInvoiceID returns the ChargebeeInvoiceID field if non-nil, zero value otherwise.

### GetChargebeeInvoiceIDOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetChargebeeInvoiceIDOk() (*string, bool)`

GetChargebeeInvoiceIDOk returns a tuple with the ChargebeeInvoiceID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargebeeInvoiceID

`func (o *MeteringUsageRecordGroupMetaInfo) SetChargebeeInvoiceID(v string)`

SetChargebeeInvoiceID sets ChargebeeInvoiceID field to given value.

### HasChargebeeInvoiceID

`func (o *MeteringUsageRecordGroupMetaInfo) HasChargebeeInvoiceID() bool`

HasChargebeeInvoiceID returns a boolean if a field has been set.

### GetChargebeeMeteredItemPriceID

`func (o *MeteringUsageRecordGroupMetaInfo) GetChargebeeMeteredItemPriceID() string`

GetChargebeeMeteredItemPriceID returns the ChargebeeMeteredItemPriceID field if non-nil, zero value otherwise.

### GetChargebeeMeteredItemPriceIDOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetChargebeeMeteredItemPriceIDOk() (*string, bool)`

GetChargebeeMeteredItemPriceIDOk returns a tuple with the ChargebeeMeteredItemPriceID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargebeeMeteredItemPriceID

`func (o *MeteringUsageRecordGroupMetaInfo) SetChargebeeMeteredItemPriceID(v string)`

SetChargebeeMeteredItemPriceID sets ChargebeeMeteredItemPriceID field to given value.

### HasChargebeeMeteredItemPriceID

`func (o *MeteringUsageRecordGroupMetaInfo) HasChargebeeMeteredItemPriceID() bool`

HasChargebeeMeteredItemPriceID returns a boolean if a field has been set.

### GetChargebeeSubscriptionID

`func (o *MeteringUsageRecordGroupMetaInfo) GetChargebeeSubscriptionID() string`

GetChargebeeSubscriptionID returns the ChargebeeSubscriptionID field if non-nil, zero value otherwise.

### GetChargebeeSubscriptionIDOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetChargebeeSubscriptionIDOk() (*string, bool)`

GetChargebeeSubscriptionIDOk returns a tuple with the ChargebeeSubscriptionID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargebeeSubscriptionID

`func (o *MeteringUsageRecordGroupMetaInfo) SetChargebeeSubscriptionID(v string)`

SetChargebeeSubscriptionID sets ChargebeeSubscriptionID field to given value.

### HasChargebeeSubscriptionID

`func (o *MeteringUsageRecordGroupMetaInfo) HasChargebeeSubscriptionID() bool`

HasChargebeeSubscriptionID returns a boolean if a field has been set.

### GetChargebeeUsageDateFrom

`func (o *MeteringUsageRecordGroupMetaInfo) GetChargebeeUsageDateFrom() int32`

GetChargebeeUsageDateFrom returns the ChargebeeUsageDateFrom field if non-nil, zero value otherwise.

### GetChargebeeUsageDateFromOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetChargebeeUsageDateFromOk() (*int32, bool)`

GetChargebeeUsageDateFromOk returns a tuple with the ChargebeeUsageDateFrom field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargebeeUsageDateFrom

`func (o *MeteringUsageRecordGroupMetaInfo) SetChargebeeUsageDateFrom(v int32)`

SetChargebeeUsageDateFrom sets ChargebeeUsageDateFrom field to given value.

### HasChargebeeUsageDateFrom

`func (o *MeteringUsageRecordGroupMetaInfo) HasChargebeeUsageDateFrom() bool`

HasChargebeeUsageDateFrom returns a boolean if a field has been set.

### GetErpInvoiceID

`func (o *MeteringUsageRecordGroupMetaInfo) GetErpInvoiceID() string`

GetErpInvoiceID returns the ErpInvoiceID field if non-nil, zero value otherwise.

### GetErpInvoiceIDOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetErpInvoiceIDOk() (*string, bool)`

GetErpInvoiceIDOk returns a tuple with the ErpInvoiceID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErpInvoiceID

`func (o *MeteringUsageRecordGroupMetaInfo) SetErpInvoiceID(v string)`

SetErpInvoiceID sets ErpInvoiceID field to given value.

### HasErpInvoiceID

`func (o *MeteringUsageRecordGroupMetaInfo) HasErpInvoiceID() bool`

HasErpInvoiceID returns a boolean if a field has been set.

### GetLagoAmount

`func (o *MeteringUsageRecordGroupMetaInfo) GetLagoAmount() float32`

GetLagoAmount returns the LagoAmount field if non-nil, zero value otherwise.

### GetLagoAmountOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetLagoAmountOk() (*float32, bool)`

GetLagoAmountOk returns a tuple with the LagoAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLagoAmount

`func (o *MeteringUsageRecordGroupMetaInfo) SetLagoAmount(v float32)`

SetLagoAmount sets LagoAmount field to given value.

### HasLagoAmount

`func (o *MeteringUsageRecordGroupMetaInfo) HasLagoAmount() bool`

HasLagoAmount returns a boolean if a field has been set.

### GetLagoSubscriptionID

`func (o *MeteringUsageRecordGroupMetaInfo) GetLagoSubscriptionID() string`

GetLagoSubscriptionID returns the LagoSubscriptionID field if non-nil, zero value otherwise.

### GetLagoSubscriptionIDOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetLagoSubscriptionIDOk() (*string, bool)`

GetLagoSubscriptionIDOk returns a tuple with the LagoSubscriptionID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLagoSubscriptionID

`func (o *MeteringUsageRecordGroupMetaInfo) SetLagoSubscriptionID(v string)`

SetLagoSubscriptionID sets LagoSubscriptionID field to given value.

### HasLagoSubscriptionID

`func (o *MeteringUsageRecordGroupMetaInfo) HasLagoSubscriptionID() bool`

HasLagoSubscriptionID returns a boolean if a field has been set.

### GetLagoUsageStartTime

`func (o *MeteringUsageRecordGroupMetaInfo) GetLagoUsageStartTime() time.Time`

GetLagoUsageStartTime returns the LagoUsageStartTime field if non-nil, zero value otherwise.

### GetLagoUsageStartTimeOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetLagoUsageStartTimeOk() (*time.Time, bool)`

GetLagoUsageStartTimeOk returns a tuple with the LagoUsageStartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLagoUsageStartTime

`func (o *MeteringUsageRecordGroupMetaInfo) SetLagoUsageStartTime(v time.Time)`

SetLagoUsageStartTime sets LagoUsageStartTime field to given value.

### HasLagoUsageStartTime

`func (o *MeteringUsageRecordGroupMetaInfo) HasLagoUsageStartTime() bool`

HasLagoUsageStartTime returns a boolean if a field has been set.

### GetMetronomeContractIDs

`func (o *MeteringUsageRecordGroupMetaInfo) GetMetronomeContractIDs() []string`

GetMetronomeContractIDs returns the MetronomeContractIDs field if non-nil, zero value otherwise.

### GetMetronomeContractIDsOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetMetronomeContractIDsOk() (*[]string, bool)`

GetMetronomeContractIDsOk returns a tuple with the MetronomeContractIDs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetronomeContractIDs

`func (o *MeteringUsageRecordGroupMetaInfo) SetMetronomeContractIDs(v []string)`

SetMetronomeContractIDs sets MetronomeContractIDs field to given value.

### HasMetronomeContractIDs

`func (o *MeteringUsageRecordGroupMetaInfo) HasMetronomeContractIDs() bool`

HasMetronomeContractIDs returns a boolean if a field has been set.

### GetMetronomeCustomerPlanID

`func (o *MeteringUsageRecordGroupMetaInfo) GetMetronomeCustomerPlanID() string`

GetMetronomeCustomerPlanID returns the MetronomeCustomerPlanID field if non-nil, zero value otherwise.

### GetMetronomeCustomerPlanIDOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetMetronomeCustomerPlanIDOk() (*string, bool)`

GetMetronomeCustomerPlanIDOk returns a tuple with the MetronomeCustomerPlanID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetronomeCustomerPlanID

`func (o *MeteringUsageRecordGroupMetaInfo) SetMetronomeCustomerPlanID(v string)`

SetMetronomeCustomerPlanID sets MetronomeCustomerPlanID field to given value.

### HasMetronomeCustomerPlanID

`func (o *MeteringUsageRecordGroupMetaInfo) HasMetronomeCustomerPlanID() bool`

HasMetronomeCustomerPlanID returns a boolean if a field has been set.

### GetMetronomeDailyCostAmount

`func (o *MeteringUsageRecordGroupMetaInfo) GetMetronomeDailyCostAmount() float32`

GetMetronomeDailyCostAmount returns the MetronomeDailyCostAmount field if non-nil, zero value otherwise.

### GetMetronomeDailyCostAmountOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetMetronomeDailyCostAmountOk() (*float32, bool)`

GetMetronomeDailyCostAmountOk returns a tuple with the MetronomeDailyCostAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetronomeDailyCostAmount

`func (o *MeteringUsageRecordGroupMetaInfo) SetMetronomeDailyCostAmount(v float32)`

SetMetronomeDailyCostAmount sets MetronomeDailyCostAmount field to given value.

### HasMetronomeDailyCostAmount

`func (o *MeteringUsageRecordGroupMetaInfo) HasMetronomeDailyCostAmount() bool`

HasMetronomeDailyCostAmount returns a boolean if a field has been set.

### GetMetronomeInvoiceCreditBack

`func (o *MeteringUsageRecordGroupMetaInfo) GetMetronomeInvoiceCreditBack() bool`

GetMetronomeInvoiceCreditBack returns the MetronomeInvoiceCreditBack field if non-nil, zero value otherwise.

### GetMetronomeInvoiceCreditBackOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetMetronomeInvoiceCreditBackOk() (*bool, bool)`

GetMetronomeInvoiceCreditBackOk returns a tuple with the MetronomeInvoiceCreditBack field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetronomeInvoiceCreditBack

`func (o *MeteringUsageRecordGroupMetaInfo) SetMetronomeInvoiceCreditBack(v bool)`

SetMetronomeInvoiceCreditBack sets MetronomeInvoiceCreditBack field to given value.

### HasMetronomeInvoiceCreditBack

`func (o *MeteringUsageRecordGroupMetaInfo) HasMetronomeInvoiceCreditBack() bool`

HasMetronomeInvoiceCreditBack returns a boolean if a field has been set.

### GetMetronomeInvoiceCreditBackAmount

`func (o *MeteringUsageRecordGroupMetaInfo) GetMetronomeInvoiceCreditBackAmount() float32`

GetMetronomeInvoiceCreditBackAmount returns the MetronomeInvoiceCreditBackAmount field if non-nil, zero value otherwise.

### GetMetronomeInvoiceCreditBackAmountOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetMetronomeInvoiceCreditBackAmountOk() (*float32, bool)`

GetMetronomeInvoiceCreditBackAmountOk returns a tuple with the MetronomeInvoiceCreditBackAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetronomeInvoiceCreditBackAmount

`func (o *MeteringUsageRecordGroupMetaInfo) SetMetronomeInvoiceCreditBackAmount(v float32)`

SetMetronomeInvoiceCreditBackAmount sets MetronomeInvoiceCreditBackAmount field to given value.

### HasMetronomeInvoiceCreditBackAmount

`func (o *MeteringUsageRecordGroupMetaInfo) HasMetronomeInvoiceCreditBackAmount() bool`

HasMetronomeInvoiceCreditBackAmount returns a boolean if a field has been set.

### GetMetronomeInvoiceID

`func (o *MeteringUsageRecordGroupMetaInfo) GetMetronomeInvoiceID() string`

GetMetronomeInvoiceID returns the MetronomeInvoiceID field if non-nil, zero value otherwise.

### GetMetronomeInvoiceIDOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetMetronomeInvoiceIDOk() (*string, bool)`

GetMetronomeInvoiceIDOk returns a tuple with the MetronomeInvoiceID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetronomeInvoiceID

`func (o *MeteringUsageRecordGroupMetaInfo) SetMetronomeInvoiceID(v string)`

SetMetronomeInvoiceID sets MetronomeInvoiceID field to given value.

### HasMetronomeInvoiceID

`func (o *MeteringUsageRecordGroupMetaInfo) HasMetronomeInvoiceID() bool`

HasMetronomeInvoiceID returns a boolean if a field has been set.

### GetMetronomeMonthlyInvoiceAmount

`func (o *MeteringUsageRecordGroupMetaInfo) GetMetronomeMonthlyInvoiceAmount() float32`

GetMetronomeMonthlyInvoiceAmount returns the MetronomeMonthlyInvoiceAmount field if non-nil, zero value otherwise.

### GetMetronomeMonthlyInvoiceAmountOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetMetronomeMonthlyInvoiceAmountOk() (*float32, bool)`

GetMetronomeMonthlyInvoiceAmountOk returns a tuple with the MetronomeMonthlyInvoiceAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetronomeMonthlyInvoiceAmount

`func (o *MeteringUsageRecordGroupMetaInfo) SetMetronomeMonthlyInvoiceAmount(v float32)`

SetMetronomeMonthlyInvoiceAmount sets MetronomeMonthlyInvoiceAmount field to given value.

### HasMetronomeMonthlyInvoiceAmount

`func (o *MeteringUsageRecordGroupMetaInfo) HasMetronomeMonthlyInvoiceAmount() bool`

HasMetronomeMonthlyInvoiceAmount returns a boolean if a field has been set.

### GetMetronomeMonthlyInvoiceAmountAdjusted

`func (o *MeteringUsageRecordGroupMetaInfo) GetMetronomeMonthlyInvoiceAmountAdjusted() float32`

GetMetronomeMonthlyInvoiceAmountAdjusted returns the MetronomeMonthlyInvoiceAmountAdjusted field if non-nil, zero value otherwise.

### GetMetronomeMonthlyInvoiceAmountAdjustedOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetMetronomeMonthlyInvoiceAmountAdjustedOk() (*float32, bool)`

GetMetronomeMonthlyInvoiceAmountAdjustedOk returns a tuple with the MetronomeMonthlyInvoiceAmountAdjusted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetronomeMonthlyInvoiceAmountAdjusted

`func (o *MeteringUsageRecordGroupMetaInfo) SetMetronomeMonthlyInvoiceAmountAdjusted(v float32)`

SetMetronomeMonthlyInvoiceAmountAdjusted sets MetronomeMonthlyInvoiceAmountAdjusted field to given value.

### HasMetronomeMonthlyInvoiceAmountAdjusted

`func (o *MeteringUsageRecordGroupMetaInfo) HasMetronomeMonthlyInvoiceAmountAdjusted() bool`

HasMetronomeMonthlyInvoiceAmountAdjusted returns a boolean if a field has been set.

### GetOrbInvoiceCreditBack

`func (o *MeteringUsageRecordGroupMetaInfo) GetOrbInvoiceCreditBack() bool`

GetOrbInvoiceCreditBack returns the OrbInvoiceCreditBack field if non-nil, zero value otherwise.

### GetOrbInvoiceCreditBackOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetOrbInvoiceCreditBackOk() (*bool, bool)`

GetOrbInvoiceCreditBackOk returns a tuple with the OrbInvoiceCreditBack field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrbInvoiceCreditBack

`func (o *MeteringUsageRecordGroupMetaInfo) SetOrbInvoiceCreditBack(v bool)`

SetOrbInvoiceCreditBack sets OrbInvoiceCreditBack field to given value.

### HasOrbInvoiceCreditBack

`func (o *MeteringUsageRecordGroupMetaInfo) HasOrbInvoiceCreditBack() bool`

HasOrbInvoiceCreditBack returns a boolean if a field has been set.

### GetOrbInvoiceCreditBackAmount

`func (o *MeteringUsageRecordGroupMetaInfo) GetOrbInvoiceCreditBackAmount() float32`

GetOrbInvoiceCreditBackAmount returns the OrbInvoiceCreditBackAmount field if non-nil, zero value otherwise.

### GetOrbInvoiceCreditBackAmountOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetOrbInvoiceCreditBackAmountOk() (*float32, bool)`

GetOrbInvoiceCreditBackAmountOk returns a tuple with the OrbInvoiceCreditBackAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrbInvoiceCreditBackAmount

`func (o *MeteringUsageRecordGroupMetaInfo) SetOrbInvoiceCreditBackAmount(v float32)`

SetOrbInvoiceCreditBackAmount sets OrbInvoiceCreditBackAmount field to given value.

### HasOrbInvoiceCreditBackAmount

`func (o *MeteringUsageRecordGroupMetaInfo) HasOrbInvoiceCreditBackAmount() bool`

HasOrbInvoiceCreditBackAmount returns a boolean if a field has been set.

### GetOrbInvoiceID

`func (o *MeteringUsageRecordGroupMetaInfo) GetOrbInvoiceID() string`

GetOrbInvoiceID returns the OrbInvoiceID field if non-nil, zero value otherwise.

### GetOrbInvoiceIDOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetOrbInvoiceIDOk() (*string, bool)`

GetOrbInvoiceIDOk returns a tuple with the OrbInvoiceID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrbInvoiceID

`func (o *MeteringUsageRecordGroupMetaInfo) SetOrbInvoiceID(v string)`

SetOrbInvoiceID sets OrbInvoiceID field to given value.

### HasOrbInvoiceID

`func (o *MeteringUsageRecordGroupMetaInfo) HasOrbInvoiceID() bool`

HasOrbInvoiceID returns a boolean if a field has been set.

### GetOrbSubscriptionIDs

`func (o *MeteringUsageRecordGroupMetaInfo) GetOrbSubscriptionIDs() []string`

GetOrbSubscriptionIDs returns the OrbSubscriptionIDs field if non-nil, zero value otherwise.

### GetOrbSubscriptionIDsOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetOrbSubscriptionIDsOk() (*[]string, bool)`

GetOrbSubscriptionIDsOk returns a tuple with the OrbSubscriptionIDs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrbSubscriptionIDs

`func (o *MeteringUsageRecordGroupMetaInfo) SetOrbSubscriptionIDs(v []string)`

SetOrbSubscriptionIDs sets OrbSubscriptionIDs field to given value.

### HasOrbSubscriptionIDs

`func (o *MeteringUsageRecordGroupMetaInfo) HasOrbSubscriptionIDs() bool`

HasOrbSubscriptionIDs returns a boolean if a field has been set.

### GetOriginRecords

`func (o *MeteringUsageRecordGroupMetaInfo) GetOriginRecords() map[string]float32`

GetOriginRecords returns the OriginRecords field if non-nil, zero value otherwise.

### GetOriginRecordsOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetOriginRecordsOk() (*map[string]float32, bool)`

GetOriginRecordsOk returns a tuple with the OriginRecords field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginRecords

`func (o *MeteringUsageRecordGroupMetaInfo) SetOriginRecords(v map[string]float32)`

SetOriginRecords sets OriginRecords field to given value.

### HasOriginRecords

`func (o *MeteringUsageRecordGroupMetaInfo) HasOriginRecords() bool`

HasOriginRecords returns a boolean if a field has been set.

### GetReportErrorMessage

`func (o *MeteringUsageRecordGroupMetaInfo) GetReportErrorMessage() string`

GetReportErrorMessage returns the ReportErrorMessage field if non-nil, zero value otherwise.

### GetReportErrorMessageOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetReportErrorMessageOk() (*string, bool)`

GetReportErrorMessageOk returns a tuple with the ReportErrorMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReportErrorMessage

`func (o *MeteringUsageRecordGroupMetaInfo) SetReportErrorMessage(v string)`

SetReportErrorMessage sets ReportErrorMessage field to given value.

### HasReportErrorMessage

`func (o *MeteringUsageRecordGroupMetaInfo) HasReportErrorMessage() bool`

HasReportErrorMessage returns a boolean if a field has been set.

### GetSource

`func (o *MeteringUsageRecordGroupMetaInfo) GetSource() UsageRecordGroupSource`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetSourceOk() (*UsageRecordGroupSource, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *MeteringUsageRecordGroupMetaInfo) SetSource(v UsageRecordGroupSource)`

SetSource sets Source field to given value.

### HasSource

`func (o *MeteringUsageRecordGroupMetaInfo) HasSource() bool`

HasSource returns a boolean if a field has been set.

### GetStripeInvoiceID

`func (o *MeteringUsageRecordGroupMetaInfo) GetStripeInvoiceID() string`

GetStripeInvoiceID returns the StripeInvoiceID field if non-nil, zero value otherwise.

### GetStripeInvoiceIDOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetStripeInvoiceIDOk() (*string, bool)`

GetStripeInvoiceIDOk returns a tuple with the StripeInvoiceID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStripeInvoiceID

`func (o *MeteringUsageRecordGroupMetaInfo) SetStripeInvoiceID(v string)`

SetStripeInvoiceID sets StripeInvoiceID field to given value.

### HasStripeInvoiceID

`func (o *MeteringUsageRecordGroupMetaInfo) HasStripeInvoiceID() bool`

HasStripeInvoiceID returns a boolean if a field has been set.

### GetStripePeriodEndTime

`func (o *MeteringUsageRecordGroupMetaInfo) GetStripePeriodEndTime() time.Time`

GetStripePeriodEndTime returns the StripePeriodEndTime field if non-nil, zero value otherwise.

### GetStripePeriodEndTimeOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetStripePeriodEndTimeOk() (*time.Time, bool)`

GetStripePeriodEndTimeOk returns a tuple with the StripePeriodEndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStripePeriodEndTime

`func (o *MeteringUsageRecordGroupMetaInfo) SetStripePeriodEndTime(v time.Time)`

SetStripePeriodEndTime sets StripePeriodEndTime field to given value.

### HasStripePeriodEndTime

`func (o *MeteringUsageRecordGroupMetaInfo) HasStripePeriodEndTime() bool`

HasStripePeriodEndTime returns a boolean if a field has been set.

### GetStripePeriodStartTime

`func (o *MeteringUsageRecordGroupMetaInfo) GetStripePeriodStartTime() time.Time`

GetStripePeriodStartTime returns the StripePeriodStartTime field if non-nil, zero value otherwise.

### GetStripePeriodStartTimeOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetStripePeriodStartTimeOk() (*time.Time, bool)`

GetStripePeriodStartTimeOk returns a tuple with the StripePeriodStartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStripePeriodStartTime

`func (o *MeteringUsageRecordGroupMetaInfo) SetStripePeriodStartTime(v time.Time)`

SetStripePeriodStartTime sets StripePeriodStartTime field to given value.

### HasStripePeriodStartTime

`func (o *MeteringUsageRecordGroupMetaInfo) HasStripePeriodStartTime() bool`

HasStripePeriodStartTime returns a boolean if a field has been set.

### GetStripeSubscriptionItemID

`func (o *MeteringUsageRecordGroupMetaInfo) GetStripeSubscriptionItemID() string`

GetStripeSubscriptionItemID returns the StripeSubscriptionItemID field if non-nil, zero value otherwise.

### GetStripeSubscriptionItemIDOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetStripeSubscriptionItemIDOk() (*string, bool)`

GetStripeSubscriptionItemIDOk returns a tuple with the StripeSubscriptionItemID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStripeSubscriptionItemID

`func (o *MeteringUsageRecordGroupMetaInfo) SetStripeSubscriptionItemID(v string)`

SetStripeSubscriptionItemID sets StripeSubscriptionItemID field to given value.

### HasStripeSubscriptionItemID

`func (o *MeteringUsageRecordGroupMetaInfo) HasStripeSubscriptionItemID() bool`

HasStripeSubscriptionItemID returns a boolean if a field has been set.

### GetStripeUsageRecordSummaryID

`func (o *MeteringUsageRecordGroupMetaInfo) GetStripeUsageRecordSummaryID() string`

GetStripeUsageRecordSummaryID returns the StripeUsageRecordSummaryID field if non-nil, zero value otherwise.

### GetStripeUsageRecordSummaryIDOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetStripeUsageRecordSummaryIDOk() (*string, bool)`

GetStripeUsageRecordSummaryIDOk returns a tuple with the StripeUsageRecordSummaryID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStripeUsageRecordSummaryID

`func (o *MeteringUsageRecordGroupMetaInfo) SetStripeUsageRecordSummaryID(v string)`

SetStripeUsageRecordSummaryID sets StripeUsageRecordSummaryID field to given value.

### HasStripeUsageRecordSummaryID

`func (o *MeteringUsageRecordGroupMetaInfo) HasStripeUsageRecordSummaryID() bool`

HasStripeUsageRecordSummaryID returns a boolean if a field has been set.

### GetStripeUsageRecordSummaryTotalUsage

`func (o *MeteringUsageRecordGroupMetaInfo) GetStripeUsageRecordSummaryTotalUsage() int32`

GetStripeUsageRecordSummaryTotalUsage returns the StripeUsageRecordSummaryTotalUsage field if non-nil, zero value otherwise.

### GetStripeUsageRecordSummaryTotalUsageOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetStripeUsageRecordSummaryTotalUsageOk() (*int32, bool)`

GetStripeUsageRecordSummaryTotalUsageOk returns a tuple with the StripeUsageRecordSummaryTotalUsage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStripeUsageRecordSummaryTotalUsage

`func (o *MeteringUsageRecordGroupMetaInfo) SetStripeUsageRecordSummaryTotalUsage(v int32)`

SetStripeUsageRecordSummaryTotalUsage sets StripeUsageRecordSummaryTotalUsage field to given value.

### HasStripeUsageRecordSummaryTotalUsage

`func (o *MeteringUsageRecordGroupMetaInfo) HasStripeUsageRecordSummaryTotalUsage() bool`

HasStripeUsageRecordSummaryTotalUsage returns a boolean if a field has been set.

### GetTimestamp

`func (o *MeteringUsageRecordGroupMetaInfo) GetTimestamp() time.Time`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetTimestampOk() (*time.Time, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *MeteringUsageRecordGroupMetaInfo) SetTimestamp(v time.Time)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *MeteringUsageRecordGroupMetaInfo) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.

### GetUsageAllocations

`func (o *MeteringUsageRecordGroupMetaInfo) GetUsageAllocations() map[string][]UsageAllocation`

GetUsageAllocations returns the UsageAllocations field if non-nil, zero value otherwise.

### GetUsageAllocationsOk

`func (o *MeteringUsageRecordGroupMetaInfo) GetUsageAllocationsOk() (*map[string][]UsageAllocation, bool)`

GetUsageAllocationsOk returns a tuple with the UsageAllocations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageAllocations

`func (o *MeteringUsageRecordGroupMetaInfo) SetUsageAllocations(v map[string][]UsageAllocation)`

SetUsageAllocations sets UsageAllocations field to given value.

### HasUsageAllocations

`func (o *MeteringUsageRecordGroupMetaInfo) HasUsageAllocations() bool`

HasUsageAllocations returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


