# RevenueRecordInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AwsListingFeeTaxAmount** | Pointer to **float32** | AwsListingFeeTaxAmount is the net VAT AWS charges the seller on its listing fee. It is stored separately from ChannelFeeAmount and added only when a tax-inclusive marketplace charge is needed. | [optional] 
**AwsNetPaymentTerm** | Pointer to [**NullableAwsMarketplaceNetPaymentTerm**](AwsMarketplaceNetPaymentTerm.md) | AwsNetPaymentTerm is the buyer term for purchase records and the maximum for resale authorizations. Downstream offers store only their buyer term; revenue stores only the accepted buyer term, while the linked authorization retains its maximum. | [optional] 
**AwsOriginalInvoiceAmount** | Pointer to **NullableFloat32** | AWS original seller invoice including seller tax, before credits; nil means unavailable. | [optional] 
**AwsRevenueRecords** | Pointer to [**[]LibBillingAwsBillingEvent**](LibBillingAwsBillingEvent.md) | For raw revenue records in AWS Marketplace | [optional] 
**AzureRevenueRecords** | Pointer to [**[]LibBillingAzureCmaRevenue**](LibBillingAzureCmaRevenue.md) | For raw revenue records in Azure Marketplace | [optional] 
**BankTraceId** | Pointer to **string** | The bank trace ID of the revenue record if applicable | [optional] 
**BillingModel** | Pointer to [**RevenueBillingModel**](RevenueBillingModel.md) | The billing model of the revenue record if applicable The value is one of the following: - SubscriptionBased: The revenue record is from a subscription or recurring commitment. - UsageBased: The revenue record is from a usage-based metering. | [optional] 
**CancellationEffectiveDate** | Pointer to **string** | CancellationEffectiveDate is the date a subscription was actually terminated (ISO 8601 date or date-time string). Used by the analytics waterfall churn rule (F30) to distinguish records that were active at a measurement date but later canceled — those still count toward starting ARR and contribute to churn. Empty string means no explicit cancellation date; downstream code falls back to recognition_trigger_date when payment_status&#x3D;CANCELED. | [optional] 
**Channel** | Pointer to [**RevenueChannel**](RevenueChannel.md) | The channel of revenue record. | [optional] 
**ChargebeeInvoiceId** | Pointer to **string** | The Chargebee invoice ID for this revenue record if synced to Chargebee | [optional] 
**ChargebeePaymentTransactionId** | Pointer to **string** | The Chargebee payment transaction ID for this revenue record if a payment was recorded in Chargebee | [optional] 
**ChargebeeRefundTransactionId** | Pointer to **string** | The Chargebee refund transaction ID for this revenue record if a refund was recorded in Chargebee | [optional] 
**CreateNotificationDigestId** | Pointer to **string** | Stable audited identity for the CREATE digest batch. It survives activity retries so a successful enqueue followed by an acknowledgement failure is deduplicated on replay. | [optional] 
**CreateNotificationDigestPending** | Pointer to **bool** | Whether this record still needs to be included in the human-channel CREATE digest after its invoice projection has completed successfully. | [optional] 
**CreateNotificationPending** | Pointer to **bool** | Whether the per-record CREATE notification still needs to be delivered. Persisting this with the revenue row makes notification delivery retryable after a partially-completed sync. | [optional] 
**CreditAmount** | Pointer to **float32** | The credit amount used in the revenue record. | [optional] 
**CrmDealName** | Pointer to **string** | Human-readable CRM deal/opportunity name for unbilled queue display. | [optional] 
**CrmOpportunityId** | Pointer to **string** | Native CRM opportunity/deal identifier used for idempotent booking upsert and later cancellation/invoice matching. | [optional] 
**CrmPartner** | Pointer to **string** | CRM source that produced a booking-stage revenue record. V1 CRM inbound stores booking facts here because billing.revenue_record remains the canonical lifecycle record and no separate CRM booking table exists. | [optional] 
**CrmStage** | Pointer to **string** | Native CRM stage at the time Suger last polled the deal. | [optional] 
**DealNotInvoicedAlertedAt** | Pointer to **string** | DealNotInvoicedAlertedAt is the RFC3339 timestamp of the last fired DEAL_NOT_INVOICED alert for this record (D07 durable dedup). Prevents the alert from re-firing daily for the same long-unbilled deal — the alert fires once, then suppressed until manually cleared. | [optional] 
**DisbursementBillingEventId** | Pointer to **string** | The disbursement ID of the revenue record if applicable | [optional] 
**DisbursementNotificationSent** | Pointer to **bool** | Whether the disbursement notification has been sent to the seller/ISV. | [optional] 
**DisbursementReferenceNumber** | Pointer to **string** | The disbursement reference number generated by AWS upon creating each disbursement request. It can be used to correlate seller bank-provided deposit notifications and reports to invoices in AWS Marketplace reports. | [optional] 
**DismissReason** | Pointer to **string** | DismissReason is the free-text reason recorded on manual dismiss (D03). | [optional] 
**DismissedBy** | Pointer to **string** | DismissedBy is the user ID that performed the manual dismiss (D03 audit). | [optional] 
**DismissedFromQueueAt** | Pointer to **string** | DismissedFromQueueAt is the RFC3339 timestamp at which a CRM booking record was manually removed from the unbilled queue (D03). Only valid for direct/Stripe deals with no linked marketplace offer in ACCEPTED state; the dismiss handler rejects marketplace-accepted deals because those can only exit via auto-removal on entitlement provisioning (F27). | [optional] 
**EarningId** | Pointer to **string** | The earning ID of the revenue record if applicable | [optional] 
**GcpAbandonedAmount** | Pointer to **float32** |  | [optional] 
**GcpFeeBase** | Pointer to **float32** |  | [optional] 
**GcpFeeSource** | Pointer to **string** |  | [optional] 
**GcpPayouts** | Pointer to [**[]StructsGcpRevenuePayout**](StructsGcpRevenuePayout.md) |  | [optional] 
**GcpReleasedAmount** | Pointer to **float32** |  | [optional] 
**GcpRevenueRecords** | Pointer to [**[]LibBillingGcpChargeUsage**](LibBillingGcpChargeUsage.md) | For raw revenue records in GCP Marketplace | [optional] 
**GcpWithheldAmount** | Pointer to **float32** | GCP payout adjustments are separate from the marketplace fee and do not create new invoices. | [optional] 
**IdSource** | Pointer to **string** | Source of the revenue record ID. | [optional] 
**InvoiceId** | Pointer to **string** | The invoice ID of the revenue record if applicable | [optional] 
**PaymentId** | Pointer to **string** | The payment  ID of the revenue record if applicable | [optional] 
**PrepayCreditAmount** | Pointer to **float32** | The prepay credit amount drawn down on this revenue record. Applicable only to GCP Marketplace. Sourced from the \&quot;Prepay Credits\&quot; column of the GCP Charges and Usage V2 report. | [optional] 
**QueueAutoRemovedAt** | Pointer to **string** | QueueAutoRemovedAt is the RFC3339 timestamp at which the unbilled queue reconciliation removed a marketplace CRM booking because its linked offer was provisioned into an active entitlement (F27 auto-removal). Distinct from DismissedFromQueueAt so the audit trail differentiates manual finance action from automatic system reconciliation. | [optional] 
**RelatedEntitlementIDs** | Pointer to **[]string** | RelatedEntitlementIDs is populated on aggregated invoice projections when one provider invoice contains revenue relationships for multiple contracts. | [optional] 
**ResellerId** | Pointer to **string** | The reseller ID of the revenue record if applicable | [optional] 
**ResellerName** | Pointer to **string** | The reseller name of the revenue record if application | [optional] 
**Resource** | Pointer to **string** | Resource name for the revenue record. Applicable only to GCP Marketplace. | [optional] 
**StripeAmountPaid** | Pointer to **float32** |  | [optional] 
**StripeAmountRemaining** | Pointer to **float32** | Stripe&#39;s authoritative remaining invoice balance; nil identifies historical snapshots without this evidence. | [optional] 
**Tax** | Pointer to [**RevenueRecordTaxReceipt**](RevenueRecordTaxReceipt.md) | Tax is the receipt the tax audit stamps onto info-&gt;&#39;tax&#39; after a successful provider write-back (PE-11062 T134). It is a RECEIPT only — tax matching stays list-transactions-driven and never reads it.  The AI service owns writing it, out of band; no provider mapper here ever populates this field. TWO revenue-record upsert paths in pkg/rds_db/billing_revenue_record.go can otherwise overwrite it, and each preserves it a DIFFERENT, deliberate way — do not \&quot;simplify\&quot; one to match the other:   - CreateOrUpdateBillingRevenueRecord needs no Go-side carry: it routes     through the UpdateRevenueRecordInfo query, whose own UPDATE preserves     the whole info-&gt;&#39;tax&#39; subtree atomically (PE-11062 T140/D28) — a     Go-side read-modify-write here WOULD reintroduce a race (a read that     goes stale before this transaction&#39;s later write).   - CreateOrUpdateBillingRevenueRecordWithProjection writes a raw     &#x60;info &#x3D; EXCLUDED.info&#x60; upsert with no such SQL-side preservation, so it     DOES carry &#x60;persistedInfo.Tax&#x60; forward in Go — safely, because it reads     the existing row under &#x60;SELECT ... FOR UPDATE&#x60; in the same transaction,     which closes the race the other path avoids by not reading at all     (PE-11062 review-pr Round 3 — this path was missed when T140/D28 landed     and silently wiped the receipt on the next ordinary revenue sync).  The JSON tags below are snake_case, unlike the rest of this struct. That is deliberate and load-bearing: the AI service writes those exact keys (services/ai/src/tax/store.ts), so renaming them silently orphans every receipt already in the column. | [optional] 
**UsagePeriodEndDate** | Pointer to **time.Time** | The end of the usage period covered by this revenue record, if applicable. | [optional] 
**UsagePeriodStartDate** | Pointer to **time.Time** | The start of the usage period covered by this revenue record, if applicable. | [optional] 

## Methods

### NewRevenueRecordInfo

`func NewRevenueRecordInfo() *RevenueRecordInfo`

NewRevenueRecordInfo instantiates a new RevenueRecordInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRevenueRecordInfoWithDefaults

`func NewRevenueRecordInfoWithDefaults() *RevenueRecordInfo`

NewRevenueRecordInfoWithDefaults instantiates a new RevenueRecordInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAwsListingFeeTaxAmount

`func (o *RevenueRecordInfo) GetAwsListingFeeTaxAmount() float32`

GetAwsListingFeeTaxAmount returns the AwsListingFeeTaxAmount field if non-nil, zero value otherwise.

### GetAwsListingFeeTaxAmountOk

`func (o *RevenueRecordInfo) GetAwsListingFeeTaxAmountOk() (*float32, bool)`

GetAwsListingFeeTaxAmountOk returns a tuple with the AwsListingFeeTaxAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsListingFeeTaxAmount

`func (o *RevenueRecordInfo) SetAwsListingFeeTaxAmount(v float32)`

SetAwsListingFeeTaxAmount sets AwsListingFeeTaxAmount field to given value.

### HasAwsListingFeeTaxAmount

`func (o *RevenueRecordInfo) HasAwsListingFeeTaxAmount() bool`

HasAwsListingFeeTaxAmount returns a boolean if a field has been set.

### GetAwsNetPaymentTerm

`func (o *RevenueRecordInfo) GetAwsNetPaymentTerm() AwsMarketplaceNetPaymentTerm`

GetAwsNetPaymentTerm returns the AwsNetPaymentTerm field if non-nil, zero value otherwise.

### GetAwsNetPaymentTermOk

`func (o *RevenueRecordInfo) GetAwsNetPaymentTermOk() (*AwsMarketplaceNetPaymentTerm, bool)`

GetAwsNetPaymentTermOk returns a tuple with the AwsNetPaymentTerm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsNetPaymentTerm

`func (o *RevenueRecordInfo) SetAwsNetPaymentTerm(v AwsMarketplaceNetPaymentTerm)`

SetAwsNetPaymentTerm sets AwsNetPaymentTerm field to given value.

### HasAwsNetPaymentTerm

`func (o *RevenueRecordInfo) HasAwsNetPaymentTerm() bool`

HasAwsNetPaymentTerm returns a boolean if a field has been set.

### SetAwsNetPaymentTermNil

`func (o *RevenueRecordInfo) SetAwsNetPaymentTermNil(b bool)`

 SetAwsNetPaymentTermNil sets the value for AwsNetPaymentTerm to be an explicit nil

### UnsetAwsNetPaymentTerm
`func (o *RevenueRecordInfo) UnsetAwsNetPaymentTerm()`

UnsetAwsNetPaymentTerm ensures that no value is present for AwsNetPaymentTerm, not even an explicit nil
### GetAwsOriginalInvoiceAmount

`func (o *RevenueRecordInfo) GetAwsOriginalInvoiceAmount() float32`

GetAwsOriginalInvoiceAmount returns the AwsOriginalInvoiceAmount field if non-nil, zero value otherwise.

### GetAwsOriginalInvoiceAmountOk

`func (o *RevenueRecordInfo) GetAwsOriginalInvoiceAmountOk() (*float32, bool)`

GetAwsOriginalInvoiceAmountOk returns a tuple with the AwsOriginalInvoiceAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsOriginalInvoiceAmount

`func (o *RevenueRecordInfo) SetAwsOriginalInvoiceAmount(v float32)`

SetAwsOriginalInvoiceAmount sets AwsOriginalInvoiceAmount field to given value.

### HasAwsOriginalInvoiceAmount

`func (o *RevenueRecordInfo) HasAwsOriginalInvoiceAmount() bool`

HasAwsOriginalInvoiceAmount returns a boolean if a field has been set.

### SetAwsOriginalInvoiceAmountNil

`func (o *RevenueRecordInfo) SetAwsOriginalInvoiceAmountNil(b bool)`

 SetAwsOriginalInvoiceAmountNil sets the value for AwsOriginalInvoiceAmount to be an explicit nil

### UnsetAwsOriginalInvoiceAmount
`func (o *RevenueRecordInfo) UnsetAwsOriginalInvoiceAmount()`

UnsetAwsOriginalInvoiceAmount ensures that no value is present for AwsOriginalInvoiceAmount, not even an explicit nil
### GetAwsRevenueRecords

`func (o *RevenueRecordInfo) GetAwsRevenueRecords() []LibBillingAwsBillingEvent`

GetAwsRevenueRecords returns the AwsRevenueRecords field if non-nil, zero value otherwise.

### GetAwsRevenueRecordsOk

`func (o *RevenueRecordInfo) GetAwsRevenueRecordsOk() (*[]LibBillingAwsBillingEvent, bool)`

GetAwsRevenueRecordsOk returns a tuple with the AwsRevenueRecords field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsRevenueRecords

`func (o *RevenueRecordInfo) SetAwsRevenueRecords(v []LibBillingAwsBillingEvent)`

SetAwsRevenueRecords sets AwsRevenueRecords field to given value.

### HasAwsRevenueRecords

`func (o *RevenueRecordInfo) HasAwsRevenueRecords() bool`

HasAwsRevenueRecords returns a boolean if a field has been set.

### GetAzureRevenueRecords

`func (o *RevenueRecordInfo) GetAzureRevenueRecords() []LibBillingAzureCmaRevenue`

GetAzureRevenueRecords returns the AzureRevenueRecords field if non-nil, zero value otherwise.

### GetAzureRevenueRecordsOk

`func (o *RevenueRecordInfo) GetAzureRevenueRecordsOk() (*[]LibBillingAzureCmaRevenue, bool)`

GetAzureRevenueRecordsOk returns a tuple with the AzureRevenueRecords field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAzureRevenueRecords

`func (o *RevenueRecordInfo) SetAzureRevenueRecords(v []LibBillingAzureCmaRevenue)`

SetAzureRevenueRecords sets AzureRevenueRecords field to given value.

### HasAzureRevenueRecords

`func (o *RevenueRecordInfo) HasAzureRevenueRecords() bool`

HasAzureRevenueRecords returns a boolean if a field has been set.

### GetBankTraceId

`func (o *RevenueRecordInfo) GetBankTraceId() string`

GetBankTraceId returns the BankTraceId field if non-nil, zero value otherwise.

### GetBankTraceIdOk

`func (o *RevenueRecordInfo) GetBankTraceIdOk() (*string, bool)`

GetBankTraceIdOk returns a tuple with the BankTraceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBankTraceId

`func (o *RevenueRecordInfo) SetBankTraceId(v string)`

SetBankTraceId sets BankTraceId field to given value.

### HasBankTraceId

`func (o *RevenueRecordInfo) HasBankTraceId() bool`

HasBankTraceId returns a boolean if a field has been set.

### GetBillingModel

`func (o *RevenueRecordInfo) GetBillingModel() RevenueBillingModel`

GetBillingModel returns the BillingModel field if non-nil, zero value otherwise.

### GetBillingModelOk

`func (o *RevenueRecordInfo) GetBillingModelOk() (*RevenueBillingModel, bool)`

GetBillingModelOk returns a tuple with the BillingModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBillingModel

`func (o *RevenueRecordInfo) SetBillingModel(v RevenueBillingModel)`

SetBillingModel sets BillingModel field to given value.

### HasBillingModel

`func (o *RevenueRecordInfo) HasBillingModel() bool`

HasBillingModel returns a boolean if a field has been set.

### GetCancellationEffectiveDate

`func (o *RevenueRecordInfo) GetCancellationEffectiveDate() string`

GetCancellationEffectiveDate returns the CancellationEffectiveDate field if non-nil, zero value otherwise.

### GetCancellationEffectiveDateOk

`func (o *RevenueRecordInfo) GetCancellationEffectiveDateOk() (*string, bool)`

GetCancellationEffectiveDateOk returns a tuple with the CancellationEffectiveDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCancellationEffectiveDate

`func (o *RevenueRecordInfo) SetCancellationEffectiveDate(v string)`

SetCancellationEffectiveDate sets CancellationEffectiveDate field to given value.

### HasCancellationEffectiveDate

`func (o *RevenueRecordInfo) HasCancellationEffectiveDate() bool`

HasCancellationEffectiveDate returns a boolean if a field has been set.

### GetChannel

`func (o *RevenueRecordInfo) GetChannel() RevenueChannel`

GetChannel returns the Channel field if non-nil, zero value otherwise.

### GetChannelOk

`func (o *RevenueRecordInfo) GetChannelOk() (*RevenueChannel, bool)`

GetChannelOk returns a tuple with the Channel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannel

`func (o *RevenueRecordInfo) SetChannel(v RevenueChannel)`

SetChannel sets Channel field to given value.

### HasChannel

`func (o *RevenueRecordInfo) HasChannel() bool`

HasChannel returns a boolean if a field has been set.

### GetChargebeeInvoiceId

`func (o *RevenueRecordInfo) GetChargebeeInvoiceId() string`

GetChargebeeInvoiceId returns the ChargebeeInvoiceId field if non-nil, zero value otherwise.

### GetChargebeeInvoiceIdOk

`func (o *RevenueRecordInfo) GetChargebeeInvoiceIdOk() (*string, bool)`

GetChargebeeInvoiceIdOk returns a tuple with the ChargebeeInvoiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargebeeInvoiceId

`func (o *RevenueRecordInfo) SetChargebeeInvoiceId(v string)`

SetChargebeeInvoiceId sets ChargebeeInvoiceId field to given value.

### HasChargebeeInvoiceId

`func (o *RevenueRecordInfo) HasChargebeeInvoiceId() bool`

HasChargebeeInvoiceId returns a boolean if a field has been set.

### GetChargebeePaymentTransactionId

`func (o *RevenueRecordInfo) GetChargebeePaymentTransactionId() string`

GetChargebeePaymentTransactionId returns the ChargebeePaymentTransactionId field if non-nil, zero value otherwise.

### GetChargebeePaymentTransactionIdOk

`func (o *RevenueRecordInfo) GetChargebeePaymentTransactionIdOk() (*string, bool)`

GetChargebeePaymentTransactionIdOk returns a tuple with the ChargebeePaymentTransactionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargebeePaymentTransactionId

`func (o *RevenueRecordInfo) SetChargebeePaymentTransactionId(v string)`

SetChargebeePaymentTransactionId sets ChargebeePaymentTransactionId field to given value.

### HasChargebeePaymentTransactionId

`func (o *RevenueRecordInfo) HasChargebeePaymentTransactionId() bool`

HasChargebeePaymentTransactionId returns a boolean if a field has been set.

### GetChargebeeRefundTransactionId

`func (o *RevenueRecordInfo) GetChargebeeRefundTransactionId() string`

GetChargebeeRefundTransactionId returns the ChargebeeRefundTransactionId field if non-nil, zero value otherwise.

### GetChargebeeRefundTransactionIdOk

`func (o *RevenueRecordInfo) GetChargebeeRefundTransactionIdOk() (*string, bool)`

GetChargebeeRefundTransactionIdOk returns a tuple with the ChargebeeRefundTransactionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargebeeRefundTransactionId

`func (o *RevenueRecordInfo) SetChargebeeRefundTransactionId(v string)`

SetChargebeeRefundTransactionId sets ChargebeeRefundTransactionId field to given value.

### HasChargebeeRefundTransactionId

`func (o *RevenueRecordInfo) HasChargebeeRefundTransactionId() bool`

HasChargebeeRefundTransactionId returns a boolean if a field has been set.

### GetCreateNotificationDigestId

`func (o *RevenueRecordInfo) GetCreateNotificationDigestId() string`

GetCreateNotificationDigestId returns the CreateNotificationDigestId field if non-nil, zero value otherwise.

### GetCreateNotificationDigestIdOk

`func (o *RevenueRecordInfo) GetCreateNotificationDigestIdOk() (*string, bool)`

GetCreateNotificationDigestIdOk returns a tuple with the CreateNotificationDigestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreateNotificationDigestId

`func (o *RevenueRecordInfo) SetCreateNotificationDigestId(v string)`

SetCreateNotificationDigestId sets CreateNotificationDigestId field to given value.

### HasCreateNotificationDigestId

`func (o *RevenueRecordInfo) HasCreateNotificationDigestId() bool`

HasCreateNotificationDigestId returns a boolean if a field has been set.

### GetCreateNotificationDigestPending

`func (o *RevenueRecordInfo) GetCreateNotificationDigestPending() bool`

GetCreateNotificationDigestPending returns the CreateNotificationDigestPending field if non-nil, zero value otherwise.

### GetCreateNotificationDigestPendingOk

`func (o *RevenueRecordInfo) GetCreateNotificationDigestPendingOk() (*bool, bool)`

GetCreateNotificationDigestPendingOk returns a tuple with the CreateNotificationDigestPending field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreateNotificationDigestPending

`func (o *RevenueRecordInfo) SetCreateNotificationDigestPending(v bool)`

SetCreateNotificationDigestPending sets CreateNotificationDigestPending field to given value.

### HasCreateNotificationDigestPending

`func (o *RevenueRecordInfo) HasCreateNotificationDigestPending() bool`

HasCreateNotificationDigestPending returns a boolean if a field has been set.

### GetCreateNotificationPending

`func (o *RevenueRecordInfo) GetCreateNotificationPending() bool`

GetCreateNotificationPending returns the CreateNotificationPending field if non-nil, zero value otherwise.

### GetCreateNotificationPendingOk

`func (o *RevenueRecordInfo) GetCreateNotificationPendingOk() (*bool, bool)`

GetCreateNotificationPendingOk returns a tuple with the CreateNotificationPending field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreateNotificationPending

`func (o *RevenueRecordInfo) SetCreateNotificationPending(v bool)`

SetCreateNotificationPending sets CreateNotificationPending field to given value.

### HasCreateNotificationPending

`func (o *RevenueRecordInfo) HasCreateNotificationPending() bool`

HasCreateNotificationPending returns a boolean if a field has been set.

### GetCreditAmount

`func (o *RevenueRecordInfo) GetCreditAmount() float32`

GetCreditAmount returns the CreditAmount field if non-nil, zero value otherwise.

### GetCreditAmountOk

`func (o *RevenueRecordInfo) GetCreditAmountOk() (*float32, bool)`

GetCreditAmountOk returns a tuple with the CreditAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreditAmount

`func (o *RevenueRecordInfo) SetCreditAmount(v float32)`

SetCreditAmount sets CreditAmount field to given value.

### HasCreditAmount

`func (o *RevenueRecordInfo) HasCreditAmount() bool`

HasCreditAmount returns a boolean if a field has been set.

### GetCrmDealName

`func (o *RevenueRecordInfo) GetCrmDealName() string`

GetCrmDealName returns the CrmDealName field if non-nil, zero value otherwise.

### GetCrmDealNameOk

`func (o *RevenueRecordInfo) GetCrmDealNameOk() (*string, bool)`

GetCrmDealNameOk returns a tuple with the CrmDealName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrmDealName

`func (o *RevenueRecordInfo) SetCrmDealName(v string)`

SetCrmDealName sets CrmDealName field to given value.

### HasCrmDealName

`func (o *RevenueRecordInfo) HasCrmDealName() bool`

HasCrmDealName returns a boolean if a field has been set.

### GetCrmOpportunityId

`func (o *RevenueRecordInfo) GetCrmOpportunityId() string`

GetCrmOpportunityId returns the CrmOpportunityId field if non-nil, zero value otherwise.

### GetCrmOpportunityIdOk

`func (o *RevenueRecordInfo) GetCrmOpportunityIdOk() (*string, bool)`

GetCrmOpportunityIdOk returns a tuple with the CrmOpportunityId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrmOpportunityId

`func (o *RevenueRecordInfo) SetCrmOpportunityId(v string)`

SetCrmOpportunityId sets CrmOpportunityId field to given value.

### HasCrmOpportunityId

`func (o *RevenueRecordInfo) HasCrmOpportunityId() bool`

HasCrmOpportunityId returns a boolean if a field has been set.

### GetCrmPartner

`func (o *RevenueRecordInfo) GetCrmPartner() string`

GetCrmPartner returns the CrmPartner field if non-nil, zero value otherwise.

### GetCrmPartnerOk

`func (o *RevenueRecordInfo) GetCrmPartnerOk() (*string, bool)`

GetCrmPartnerOk returns a tuple with the CrmPartner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrmPartner

`func (o *RevenueRecordInfo) SetCrmPartner(v string)`

SetCrmPartner sets CrmPartner field to given value.

### HasCrmPartner

`func (o *RevenueRecordInfo) HasCrmPartner() bool`

HasCrmPartner returns a boolean if a field has been set.

### GetCrmStage

`func (o *RevenueRecordInfo) GetCrmStage() string`

GetCrmStage returns the CrmStage field if non-nil, zero value otherwise.

### GetCrmStageOk

`func (o *RevenueRecordInfo) GetCrmStageOk() (*string, bool)`

GetCrmStageOk returns a tuple with the CrmStage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrmStage

`func (o *RevenueRecordInfo) SetCrmStage(v string)`

SetCrmStage sets CrmStage field to given value.

### HasCrmStage

`func (o *RevenueRecordInfo) HasCrmStage() bool`

HasCrmStage returns a boolean if a field has been set.

### GetDealNotInvoicedAlertedAt

`func (o *RevenueRecordInfo) GetDealNotInvoicedAlertedAt() string`

GetDealNotInvoicedAlertedAt returns the DealNotInvoicedAlertedAt field if non-nil, zero value otherwise.

### GetDealNotInvoicedAlertedAtOk

`func (o *RevenueRecordInfo) GetDealNotInvoicedAlertedAtOk() (*string, bool)`

GetDealNotInvoicedAlertedAtOk returns a tuple with the DealNotInvoicedAlertedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDealNotInvoicedAlertedAt

`func (o *RevenueRecordInfo) SetDealNotInvoicedAlertedAt(v string)`

SetDealNotInvoicedAlertedAt sets DealNotInvoicedAlertedAt field to given value.

### HasDealNotInvoicedAlertedAt

`func (o *RevenueRecordInfo) HasDealNotInvoicedAlertedAt() bool`

HasDealNotInvoicedAlertedAt returns a boolean if a field has been set.

### GetDisbursementBillingEventId

`func (o *RevenueRecordInfo) GetDisbursementBillingEventId() string`

GetDisbursementBillingEventId returns the DisbursementBillingEventId field if non-nil, zero value otherwise.

### GetDisbursementBillingEventIdOk

`func (o *RevenueRecordInfo) GetDisbursementBillingEventIdOk() (*string, bool)`

GetDisbursementBillingEventIdOk returns a tuple with the DisbursementBillingEventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisbursementBillingEventId

`func (o *RevenueRecordInfo) SetDisbursementBillingEventId(v string)`

SetDisbursementBillingEventId sets DisbursementBillingEventId field to given value.

### HasDisbursementBillingEventId

`func (o *RevenueRecordInfo) HasDisbursementBillingEventId() bool`

HasDisbursementBillingEventId returns a boolean if a field has been set.

### GetDisbursementNotificationSent

`func (o *RevenueRecordInfo) GetDisbursementNotificationSent() bool`

GetDisbursementNotificationSent returns the DisbursementNotificationSent field if non-nil, zero value otherwise.

### GetDisbursementNotificationSentOk

`func (o *RevenueRecordInfo) GetDisbursementNotificationSentOk() (*bool, bool)`

GetDisbursementNotificationSentOk returns a tuple with the DisbursementNotificationSent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisbursementNotificationSent

`func (o *RevenueRecordInfo) SetDisbursementNotificationSent(v bool)`

SetDisbursementNotificationSent sets DisbursementNotificationSent field to given value.

### HasDisbursementNotificationSent

`func (o *RevenueRecordInfo) HasDisbursementNotificationSent() bool`

HasDisbursementNotificationSent returns a boolean if a field has been set.

### GetDisbursementReferenceNumber

`func (o *RevenueRecordInfo) GetDisbursementReferenceNumber() string`

GetDisbursementReferenceNumber returns the DisbursementReferenceNumber field if non-nil, zero value otherwise.

### GetDisbursementReferenceNumberOk

`func (o *RevenueRecordInfo) GetDisbursementReferenceNumberOk() (*string, bool)`

GetDisbursementReferenceNumberOk returns a tuple with the DisbursementReferenceNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisbursementReferenceNumber

`func (o *RevenueRecordInfo) SetDisbursementReferenceNumber(v string)`

SetDisbursementReferenceNumber sets DisbursementReferenceNumber field to given value.

### HasDisbursementReferenceNumber

`func (o *RevenueRecordInfo) HasDisbursementReferenceNumber() bool`

HasDisbursementReferenceNumber returns a boolean if a field has been set.

### GetDismissReason

`func (o *RevenueRecordInfo) GetDismissReason() string`

GetDismissReason returns the DismissReason field if non-nil, zero value otherwise.

### GetDismissReasonOk

`func (o *RevenueRecordInfo) GetDismissReasonOk() (*string, bool)`

GetDismissReasonOk returns a tuple with the DismissReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDismissReason

`func (o *RevenueRecordInfo) SetDismissReason(v string)`

SetDismissReason sets DismissReason field to given value.

### HasDismissReason

`func (o *RevenueRecordInfo) HasDismissReason() bool`

HasDismissReason returns a boolean if a field has been set.

### GetDismissedBy

`func (o *RevenueRecordInfo) GetDismissedBy() string`

GetDismissedBy returns the DismissedBy field if non-nil, zero value otherwise.

### GetDismissedByOk

`func (o *RevenueRecordInfo) GetDismissedByOk() (*string, bool)`

GetDismissedByOk returns a tuple with the DismissedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDismissedBy

`func (o *RevenueRecordInfo) SetDismissedBy(v string)`

SetDismissedBy sets DismissedBy field to given value.

### HasDismissedBy

`func (o *RevenueRecordInfo) HasDismissedBy() bool`

HasDismissedBy returns a boolean if a field has been set.

### GetDismissedFromQueueAt

`func (o *RevenueRecordInfo) GetDismissedFromQueueAt() string`

GetDismissedFromQueueAt returns the DismissedFromQueueAt field if non-nil, zero value otherwise.

### GetDismissedFromQueueAtOk

`func (o *RevenueRecordInfo) GetDismissedFromQueueAtOk() (*string, bool)`

GetDismissedFromQueueAtOk returns a tuple with the DismissedFromQueueAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDismissedFromQueueAt

`func (o *RevenueRecordInfo) SetDismissedFromQueueAt(v string)`

SetDismissedFromQueueAt sets DismissedFromQueueAt field to given value.

### HasDismissedFromQueueAt

`func (o *RevenueRecordInfo) HasDismissedFromQueueAt() bool`

HasDismissedFromQueueAt returns a boolean if a field has been set.

### GetEarningId

`func (o *RevenueRecordInfo) GetEarningId() string`

GetEarningId returns the EarningId field if non-nil, zero value otherwise.

### GetEarningIdOk

`func (o *RevenueRecordInfo) GetEarningIdOk() (*string, bool)`

GetEarningIdOk returns a tuple with the EarningId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEarningId

`func (o *RevenueRecordInfo) SetEarningId(v string)`

SetEarningId sets EarningId field to given value.

### HasEarningId

`func (o *RevenueRecordInfo) HasEarningId() bool`

HasEarningId returns a boolean if a field has been set.

### GetGcpAbandonedAmount

`func (o *RevenueRecordInfo) GetGcpAbandonedAmount() float32`

GetGcpAbandonedAmount returns the GcpAbandonedAmount field if non-nil, zero value otherwise.

### GetGcpAbandonedAmountOk

`func (o *RevenueRecordInfo) GetGcpAbandonedAmountOk() (*float32, bool)`

GetGcpAbandonedAmountOk returns a tuple with the GcpAbandonedAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpAbandonedAmount

`func (o *RevenueRecordInfo) SetGcpAbandonedAmount(v float32)`

SetGcpAbandonedAmount sets GcpAbandonedAmount field to given value.

### HasGcpAbandonedAmount

`func (o *RevenueRecordInfo) HasGcpAbandonedAmount() bool`

HasGcpAbandonedAmount returns a boolean if a field has been set.

### GetGcpFeeBase

`func (o *RevenueRecordInfo) GetGcpFeeBase() float32`

GetGcpFeeBase returns the GcpFeeBase field if non-nil, zero value otherwise.

### GetGcpFeeBaseOk

`func (o *RevenueRecordInfo) GetGcpFeeBaseOk() (*float32, bool)`

GetGcpFeeBaseOk returns a tuple with the GcpFeeBase field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpFeeBase

`func (o *RevenueRecordInfo) SetGcpFeeBase(v float32)`

SetGcpFeeBase sets GcpFeeBase field to given value.

### HasGcpFeeBase

`func (o *RevenueRecordInfo) HasGcpFeeBase() bool`

HasGcpFeeBase returns a boolean if a field has been set.

### GetGcpFeeSource

`func (o *RevenueRecordInfo) GetGcpFeeSource() string`

GetGcpFeeSource returns the GcpFeeSource field if non-nil, zero value otherwise.

### GetGcpFeeSourceOk

`func (o *RevenueRecordInfo) GetGcpFeeSourceOk() (*string, bool)`

GetGcpFeeSourceOk returns a tuple with the GcpFeeSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpFeeSource

`func (o *RevenueRecordInfo) SetGcpFeeSource(v string)`

SetGcpFeeSource sets GcpFeeSource field to given value.

### HasGcpFeeSource

`func (o *RevenueRecordInfo) HasGcpFeeSource() bool`

HasGcpFeeSource returns a boolean if a field has been set.

### GetGcpPayouts

`func (o *RevenueRecordInfo) GetGcpPayouts() []StructsGcpRevenuePayout`

GetGcpPayouts returns the GcpPayouts field if non-nil, zero value otherwise.

### GetGcpPayoutsOk

`func (o *RevenueRecordInfo) GetGcpPayoutsOk() (*[]StructsGcpRevenuePayout, bool)`

GetGcpPayoutsOk returns a tuple with the GcpPayouts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpPayouts

`func (o *RevenueRecordInfo) SetGcpPayouts(v []StructsGcpRevenuePayout)`

SetGcpPayouts sets GcpPayouts field to given value.

### HasGcpPayouts

`func (o *RevenueRecordInfo) HasGcpPayouts() bool`

HasGcpPayouts returns a boolean if a field has been set.

### GetGcpReleasedAmount

`func (o *RevenueRecordInfo) GetGcpReleasedAmount() float32`

GetGcpReleasedAmount returns the GcpReleasedAmount field if non-nil, zero value otherwise.

### GetGcpReleasedAmountOk

`func (o *RevenueRecordInfo) GetGcpReleasedAmountOk() (*float32, bool)`

GetGcpReleasedAmountOk returns a tuple with the GcpReleasedAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpReleasedAmount

`func (o *RevenueRecordInfo) SetGcpReleasedAmount(v float32)`

SetGcpReleasedAmount sets GcpReleasedAmount field to given value.

### HasGcpReleasedAmount

`func (o *RevenueRecordInfo) HasGcpReleasedAmount() bool`

HasGcpReleasedAmount returns a boolean if a field has been set.

### GetGcpRevenueRecords

`func (o *RevenueRecordInfo) GetGcpRevenueRecords() []LibBillingGcpChargeUsage`

GetGcpRevenueRecords returns the GcpRevenueRecords field if non-nil, zero value otherwise.

### GetGcpRevenueRecordsOk

`func (o *RevenueRecordInfo) GetGcpRevenueRecordsOk() (*[]LibBillingGcpChargeUsage, bool)`

GetGcpRevenueRecordsOk returns a tuple with the GcpRevenueRecords field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpRevenueRecords

`func (o *RevenueRecordInfo) SetGcpRevenueRecords(v []LibBillingGcpChargeUsage)`

SetGcpRevenueRecords sets GcpRevenueRecords field to given value.

### HasGcpRevenueRecords

`func (o *RevenueRecordInfo) HasGcpRevenueRecords() bool`

HasGcpRevenueRecords returns a boolean if a field has been set.

### GetGcpWithheldAmount

`func (o *RevenueRecordInfo) GetGcpWithheldAmount() float32`

GetGcpWithheldAmount returns the GcpWithheldAmount field if non-nil, zero value otherwise.

### GetGcpWithheldAmountOk

`func (o *RevenueRecordInfo) GetGcpWithheldAmountOk() (*float32, bool)`

GetGcpWithheldAmountOk returns a tuple with the GcpWithheldAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpWithheldAmount

`func (o *RevenueRecordInfo) SetGcpWithheldAmount(v float32)`

SetGcpWithheldAmount sets GcpWithheldAmount field to given value.

### HasGcpWithheldAmount

`func (o *RevenueRecordInfo) HasGcpWithheldAmount() bool`

HasGcpWithheldAmount returns a boolean if a field has been set.

### GetIdSource

`func (o *RevenueRecordInfo) GetIdSource() string`

GetIdSource returns the IdSource field if non-nil, zero value otherwise.

### GetIdSourceOk

`func (o *RevenueRecordInfo) GetIdSourceOk() (*string, bool)`

GetIdSourceOk returns a tuple with the IdSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdSource

`func (o *RevenueRecordInfo) SetIdSource(v string)`

SetIdSource sets IdSource field to given value.

### HasIdSource

`func (o *RevenueRecordInfo) HasIdSource() bool`

HasIdSource returns a boolean if a field has been set.

### GetInvoiceId

`func (o *RevenueRecordInfo) GetInvoiceId() string`

GetInvoiceId returns the InvoiceId field if non-nil, zero value otherwise.

### GetInvoiceIdOk

`func (o *RevenueRecordInfo) GetInvoiceIdOk() (*string, bool)`

GetInvoiceIdOk returns a tuple with the InvoiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvoiceId

`func (o *RevenueRecordInfo) SetInvoiceId(v string)`

SetInvoiceId sets InvoiceId field to given value.

### HasInvoiceId

`func (o *RevenueRecordInfo) HasInvoiceId() bool`

HasInvoiceId returns a boolean if a field has been set.

### GetPaymentId

`func (o *RevenueRecordInfo) GetPaymentId() string`

GetPaymentId returns the PaymentId field if non-nil, zero value otherwise.

### GetPaymentIdOk

`func (o *RevenueRecordInfo) GetPaymentIdOk() (*string, bool)`

GetPaymentIdOk returns a tuple with the PaymentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentId

`func (o *RevenueRecordInfo) SetPaymentId(v string)`

SetPaymentId sets PaymentId field to given value.

### HasPaymentId

`func (o *RevenueRecordInfo) HasPaymentId() bool`

HasPaymentId returns a boolean if a field has been set.

### GetPrepayCreditAmount

`func (o *RevenueRecordInfo) GetPrepayCreditAmount() float32`

GetPrepayCreditAmount returns the PrepayCreditAmount field if non-nil, zero value otherwise.

### GetPrepayCreditAmountOk

`func (o *RevenueRecordInfo) GetPrepayCreditAmountOk() (*float32, bool)`

GetPrepayCreditAmountOk returns a tuple with the PrepayCreditAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrepayCreditAmount

`func (o *RevenueRecordInfo) SetPrepayCreditAmount(v float32)`

SetPrepayCreditAmount sets PrepayCreditAmount field to given value.

### HasPrepayCreditAmount

`func (o *RevenueRecordInfo) HasPrepayCreditAmount() bool`

HasPrepayCreditAmount returns a boolean if a field has been set.

### GetQueueAutoRemovedAt

`func (o *RevenueRecordInfo) GetQueueAutoRemovedAt() string`

GetQueueAutoRemovedAt returns the QueueAutoRemovedAt field if non-nil, zero value otherwise.

### GetQueueAutoRemovedAtOk

`func (o *RevenueRecordInfo) GetQueueAutoRemovedAtOk() (*string, bool)`

GetQueueAutoRemovedAtOk returns a tuple with the QueueAutoRemovedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueueAutoRemovedAt

`func (o *RevenueRecordInfo) SetQueueAutoRemovedAt(v string)`

SetQueueAutoRemovedAt sets QueueAutoRemovedAt field to given value.

### HasQueueAutoRemovedAt

`func (o *RevenueRecordInfo) HasQueueAutoRemovedAt() bool`

HasQueueAutoRemovedAt returns a boolean if a field has been set.

### GetRelatedEntitlementIDs

`func (o *RevenueRecordInfo) GetRelatedEntitlementIDs() []string`

GetRelatedEntitlementIDs returns the RelatedEntitlementIDs field if non-nil, zero value otherwise.

### GetRelatedEntitlementIDsOk

`func (o *RevenueRecordInfo) GetRelatedEntitlementIDsOk() (*[]string, bool)`

GetRelatedEntitlementIDsOk returns a tuple with the RelatedEntitlementIDs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelatedEntitlementIDs

`func (o *RevenueRecordInfo) SetRelatedEntitlementIDs(v []string)`

SetRelatedEntitlementIDs sets RelatedEntitlementIDs field to given value.

### HasRelatedEntitlementIDs

`func (o *RevenueRecordInfo) HasRelatedEntitlementIDs() bool`

HasRelatedEntitlementIDs returns a boolean if a field has been set.

### GetResellerId

`func (o *RevenueRecordInfo) GetResellerId() string`

GetResellerId returns the ResellerId field if non-nil, zero value otherwise.

### GetResellerIdOk

`func (o *RevenueRecordInfo) GetResellerIdOk() (*string, bool)`

GetResellerIdOk returns a tuple with the ResellerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResellerId

`func (o *RevenueRecordInfo) SetResellerId(v string)`

SetResellerId sets ResellerId field to given value.

### HasResellerId

`func (o *RevenueRecordInfo) HasResellerId() bool`

HasResellerId returns a boolean if a field has been set.

### GetResellerName

`func (o *RevenueRecordInfo) GetResellerName() string`

GetResellerName returns the ResellerName field if non-nil, zero value otherwise.

### GetResellerNameOk

`func (o *RevenueRecordInfo) GetResellerNameOk() (*string, bool)`

GetResellerNameOk returns a tuple with the ResellerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResellerName

`func (o *RevenueRecordInfo) SetResellerName(v string)`

SetResellerName sets ResellerName field to given value.

### HasResellerName

`func (o *RevenueRecordInfo) HasResellerName() bool`

HasResellerName returns a boolean if a field has been set.

### GetResource

`func (o *RevenueRecordInfo) GetResource() string`

GetResource returns the Resource field if non-nil, zero value otherwise.

### GetResourceOk

`func (o *RevenueRecordInfo) GetResourceOk() (*string, bool)`

GetResourceOk returns a tuple with the Resource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResource

`func (o *RevenueRecordInfo) SetResource(v string)`

SetResource sets Resource field to given value.

### HasResource

`func (o *RevenueRecordInfo) HasResource() bool`

HasResource returns a boolean if a field has been set.

### GetStripeAmountPaid

`func (o *RevenueRecordInfo) GetStripeAmountPaid() float32`

GetStripeAmountPaid returns the StripeAmountPaid field if non-nil, zero value otherwise.

### GetStripeAmountPaidOk

`func (o *RevenueRecordInfo) GetStripeAmountPaidOk() (*float32, bool)`

GetStripeAmountPaidOk returns a tuple with the StripeAmountPaid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStripeAmountPaid

`func (o *RevenueRecordInfo) SetStripeAmountPaid(v float32)`

SetStripeAmountPaid sets StripeAmountPaid field to given value.

### HasStripeAmountPaid

`func (o *RevenueRecordInfo) HasStripeAmountPaid() bool`

HasStripeAmountPaid returns a boolean if a field has been set.

### GetStripeAmountRemaining

`func (o *RevenueRecordInfo) GetStripeAmountRemaining() float32`

GetStripeAmountRemaining returns the StripeAmountRemaining field if non-nil, zero value otherwise.

### GetStripeAmountRemainingOk

`func (o *RevenueRecordInfo) GetStripeAmountRemainingOk() (*float32, bool)`

GetStripeAmountRemainingOk returns a tuple with the StripeAmountRemaining field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStripeAmountRemaining

`func (o *RevenueRecordInfo) SetStripeAmountRemaining(v float32)`

SetStripeAmountRemaining sets StripeAmountRemaining field to given value.

### HasStripeAmountRemaining

`func (o *RevenueRecordInfo) HasStripeAmountRemaining() bool`

HasStripeAmountRemaining returns a boolean if a field has been set.

### GetTax

`func (o *RevenueRecordInfo) GetTax() RevenueRecordTaxReceipt`

GetTax returns the Tax field if non-nil, zero value otherwise.

### GetTaxOk

`func (o *RevenueRecordInfo) GetTaxOk() (*RevenueRecordTaxReceipt, bool)`

GetTaxOk returns a tuple with the Tax field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTax

`func (o *RevenueRecordInfo) SetTax(v RevenueRecordTaxReceipt)`

SetTax sets Tax field to given value.

### HasTax

`func (o *RevenueRecordInfo) HasTax() bool`

HasTax returns a boolean if a field has been set.

### GetUsagePeriodEndDate

`func (o *RevenueRecordInfo) GetUsagePeriodEndDate() time.Time`

GetUsagePeriodEndDate returns the UsagePeriodEndDate field if non-nil, zero value otherwise.

### GetUsagePeriodEndDateOk

`func (o *RevenueRecordInfo) GetUsagePeriodEndDateOk() (*time.Time, bool)`

GetUsagePeriodEndDateOk returns a tuple with the UsagePeriodEndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsagePeriodEndDate

`func (o *RevenueRecordInfo) SetUsagePeriodEndDate(v time.Time)`

SetUsagePeriodEndDate sets UsagePeriodEndDate field to given value.

### HasUsagePeriodEndDate

`func (o *RevenueRecordInfo) HasUsagePeriodEndDate() bool`

HasUsagePeriodEndDate returns a boolean if a field has been set.

### GetUsagePeriodStartDate

`func (o *RevenueRecordInfo) GetUsagePeriodStartDate() time.Time`

GetUsagePeriodStartDate returns the UsagePeriodStartDate field if non-nil, zero value otherwise.

### GetUsagePeriodStartDateOk

`func (o *RevenueRecordInfo) GetUsagePeriodStartDateOk() (*time.Time, bool)`

GetUsagePeriodStartDateOk returns a tuple with the UsagePeriodStartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsagePeriodStartDate

`func (o *RevenueRecordInfo) SetUsagePeriodStartDate(v time.Time)`

SetUsagePeriodStartDate sets UsagePeriodStartDate field to given value.

### HasUsagePeriodStartDate

`func (o *RevenueRecordInfo) HasUsagePeriodStartDate() bool`

HasUsagePeriodStartDate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


