# WorkloadMetaInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AceApnCrmUniqueIdentifier** | Pointer to **string** | The linked ACE ApnCrmUniqueIdentifier of the private offer if available. | [optional] 
**ApprovalInfo** | Pointer to [**ApprovalInfo**](ApprovalInfo.md) | The approval information for the offer, tracking submission, approval/decline status and decision dates. | [optional] 
**AwsCppoAcknowledgments** | Pointer to **[]map[string]interface{}** | The acknowledgments the seller gave for an AWS CPPO_OUT, one per country whose program asks for them; each item is that country&#39;s variant. Fours requires the BR entry with both acknowledgments true to create an AWS Brazil 2P Distributor authorization. A draft can be saved without them. AWS has no fields for these acknowledgments. Fours keeps them in metaInfo and does not send them to AWS. For example, [{\&quot;country\&quot;: \&quot;BR\&quot;, \&quot;sellerTermsAccepted\&quot;: true, \&quot;withholdingTaxAcknowledged\&quot;: true}]. | [optional] 
**AwsRenewalAdjustedUplift** | Pointer to [**AwsRenewalAdjustedUplift**](AwsRenewalAdjustedUplift.md) | Applicable for AWS Marketplace pre-authorized renewals (PAR). Records the seller&#39;s finalized in-range uplift for the next renewal, set when an adjust-uplift succeeds. Stored on MetaInfo (not Info) so it survives every sync — sync rebuilds Info from the agreement/offer but leaves MetaInfo intact. AdjustedBy records who applied it (audit); the UI surfaces only the percentage. | [optional] 
**AwsSaasProductDimensions** | Pointer to [**[]AwsProductDimension**](AwsProductDimension.md) | The AWS SaaS product dimensions. Applicable for AWS SaaS products only. This is used to save price info when creating AWS SaaS product. | [optional] 
**AzureBillingAccountID** | Pointer to **string** | The Azure billing account ID of the buyer for this entitlement. It is populated when syncing Azure private offers or subscriptions. | [optional] 
**AzureOriginalOfferIDForUpgrade** | Pointer to **string** | Original offer ID for Azure Upgrade | [optional] 
**BackfillLinks** | Pointer to **map[string]string** | BackfillLinks holds the links the Salesforce offer sync has yet to write, already resolved: keyed by the lookup field on Suger__Offer__c, valued by the 18-character record ID that belongs in it, e.g. {\&quot;Suger__Invoice__c\&quot;: \&quot;a0Y...\&quot;}. The sync writes each field the value beside it and resolves no setting of its own, so a later settings change cannot re-target an offer that is already linked. Once Salesforce accepts the record the sync removes the entry: the field is Salesforce&#39;s from then on, so an edit made there is not reverted.  Server-owned: the offer bulk link adds entries and the offer sync removes them. The three lookups that already have a slot above (Suger__Opportunity__c, Suger__QuoteLookup__c, Suger__Account__c) are never mirrored here, so every destination field has exactly one source. Offers created from Salesforce never need an entry: the Salesforce app writes their lookup directly. | [optional] 
**BaseAgreementId** | Pointer to **string** | Applicable for AWS Marketplace only, when the IsAgreementBasedOffer is true. | [optional] 
**BaseEntitlementExternalId** | Pointer to **string** | The externalId of the entitlement this offer amends (the ID the marketplace assigns, not the Suger entitlement ID): an AWS agreement based offer, an Azure upgrade offer or a GCP replacement offer. A private offer field mapping can set it so the Salesforce app skips the entitlement picker. | [optional] 
**BulkLinkSyncedAt** | Pointer to **time.Time** | BulkLinkSyncedAt is transient and never stored. The bulk-link sync sets it only on the copy of MetaInfo it writes into Suger__Offer__c.Suger__Offer_Meta_Info__c. Setting the Opportunity there makes the Salesforce app send that copy back through the metaInfo PATCH; the marker lets Suger recognise the echo, apply only the opportunity from it, and skip the notification and re-sync a user&#39;s edit would get. Every Suger writer drops it. | [optional] 
**BuyerCommitQuantities** | Pointer to **map[string]int32** | Buyer-supplied per-commit quantities used when accepting a ConfigurableUpfront AWS offer. Keyed by commit dimension key. Only set on offers where at least one commit allows buyer quantity configuration. Consumed by the chromedp accept flow to fill AWS&#39;s Unit configuration inputs before clicking Accept. Offer-scoped: it stays on the offer as the accept-time record and is stripped from entitlement transfer by CleanForTransfer. | [optional] 
**BuyerIds** | Pointer to **[]string** | The Suger buyer IDs of the private offer if available. | [optional] 
**ChargebeeSubscriptionID** | Pointer to **string** | The Chargebee subscription ID of the private offer if available. | [optional] 
**Contacts** | Pointer to [**[]Contact**](Contact.md) | The contacts of the offer to notify if any updates. | [optional] 
**CosellReferralId** | Pointer to **string** | The ID of the Suger co-sell referral this offer is linked to, set when the offer is linked to a co-sell (channel deal registration). | [optional] 
**CppoInOfferId** | Pointer to **string** | The Suger CPPO_IN offer ID. | [optional] 
**CppoOfferId** | Pointer to **string** | The Suger CPPO offer ID. Reseller to end buyer | [optional] 
**CppoOutOfferId** | Pointer to **string** | The Suger CPPO_OUT offer ID. ISV to reseller | [optional] 
**CreateRetryAttempts** | Pointer to **int32** | CreateRetryAttempts counts the delayed create retries scheduled for this offer after its immediate retries were exhausted with a retryable failure. Set by the server, at most 5; when the last one also fails, the offer is marked CREATE_FAILED. Currently written only for GCP offers. | [optional] 
**CreatedByEmail** | Pointer to **string** | The email address of the user who created the offer. This field is immutable after creation. Especially useful for offers created from Salesforce/HubSpot integrations where the creator may not have a Suger account yet. | [optional] 
**CreatedBySource** | Pointer to [**CreatedBySource**](CreatedBySource.md) | The source system that created the offer (CONSOLE, SALESFORCE, HUBSPOT, API). This field is immutable after creation, auto-detected from the authentication context. | [optional] 
**CustomMetaInfo** | Pointer to **map[string]string** | The custom meta info of the offer can be updated by seller via API or console. | [optional] 
**Discount** | Pointer to **NullableFloat32** | Discount is the private offer&#39;s uniform discount percentage relative to the product&#39;s public/list price, in 0-100 (e.g. 20 means the negotiated per-dimension rate is 20% off list), matching the Azure / GCP / DiscountGroup convention. AWS-only: unlike Azure percentage / GCP offers, AWS stores only absolute rates, so Suger persists this percentage so a later product list-price change can be re-applied to the private offer as listRate*(1-Discount/100). Set by the caller in the create-offer or updateMetaInfo request (or a backfill script); nil when unset (offer is skipped by discount propagation). A future per-dimension discount map can be added alongside this field, falling back to it. | [optional] 
**Dynamics365OpportunityId** | Pointer to **string** | Microsoft Dynamics 365 opportunity GUID (lowercased, no braces) linked to this offer. Persisted into workload_offer.meta_info JSONB; filtered by the dynamics365OpportunityId query parameter on the offer/entitlement list endpoints. Additive to SalesforceOpportunityId / HubspotDealId — an offer may carry any combination of the three. | [optional] 
**EnableTestUsageMetering** | Pointer to **bool** | If enabled, Suger will test metering the usage for this entitlement hourly. | [optional] 
**EntitlementCancellationSchedule** | Pointer to [**CancellationSchedule**](CancellationSchedule.md) | The cancellation schedule for the entitlement, or nil if it has none. | [optional] 
**ErrorMessages** | Pointer to **[]string** | The error messages when the offer is invalid or offer related tasks failed. This is the raw error messages from the offer related tasks. | [optional] 
**GcpBillingAccountID** | Pointer to **string** | The GCP billing account ID of the buyer for this entitlement. It is populated when syncing GCP Marketplace entitlements. | [optional] 
**HubspotDealId** | Pointer to **string** | Hubsport deal ID of the private offer if available. | [optional] 
**InternalNote** | Pointer to **string** | The Internal note of the private offer. It is only visible to the seller/ISV, not visible to the buyer. Up to MaxInternalNoteLength characters. | [optional] 
**IsAgreementBasedOffer** | Pointer to **bool** | Applicable for AWS Marketplace only, If this offer is agreement based offer. | [optional] 
**IsAzureUpgradeOffer** | Pointer to **bool** | If this offer is an Azure upgrade offer. | [optional] 
**IsGrossRevenueFullSync** | Pointer to **bool** | Whether the gross revenue is fully synced for the entitlement. | [optional] 
**IsRenewalOffer** | Pointer to **bool** | Applicable for AWS Marketplace only. If this offer is renewal offer of existing agreement. The existing agreement can be within or outside AWS Marketplace. AWS may audit and verify your offer is a renewal. If AWS is unable to verify your offer, then AWS may revoke the offer and entitlements from your customer. Ignored for an agreement-based offer (isAgreementBasedOffer with a baseAgreementId): it never sends a renewal declaration to AWS, because the offer already names the agreement it replaces. | [optional] 
**IsReplacementOffer** | Pointer to **bool** | If this offer is a GCP replacement offer. Applicable for GCP Marketplace replacement offer only. | [optional] 
**LastModifiedBy** | Pointer to [**LastModifiedBy**](LastModifiedBy.md) | The user who last modified the product/offer/buyer/contact. | [optional] 
**NextCreateRetryAt** | Pointer to **time.Time** | NextCreateRetryAt is when the next delayed create retry is due. It is set only while the offer is PENDING_CREATE with a retry scheduled, and is what distinguishes \&quot;still retrying\&quot; from a fresh submit; it is cleared once the offer is created, gives up, or the retry is abandoned. Best-effort: a retry that stops unexpectedly can leave it stale. | [optional] 
**Notifications** | Pointer to [**[]NotificationEvent**](NotificationEvent.md) | The notifications of the offer if any updates. In most cases, it is to notify contacts/buyers when the offer is pending acceptance. | [optional] 
**OfferAcceptDate** | Pointer to **time.Time** | The date when the offer is accepted by the buyer. Only available when the private offer has been accepted. | [optional] 
**OfferCreationSuccessDate** | Pointer to **time.Time** | The datetime when the offer was successfully created on the partner&#39;s marketplace (AWS, Azure, GCP, etc). | [optional] 
**OrbAppliedCreditLedgerEntries** | Pointer to **map[string]float32** | Map of Orb credit ledger entry ID -&gt; applied dollar amount, used to dedup usage-driven credit decrements already mirrored into the entitlement term credit (Orb credit netting). Written via targeted jsonb_set on the orbAppliedCreditLedgerEntries.{entryId} sub-key only — never full meta_info replace (cross-service JSONB rule). UpdateEntitlementMetaInfo retains it from the current row for the same reason: losing a key re-applies that decrement and double-credits the buyer, silently under-reporting usage to the cloud marketplace. | [optional] 
**OriginalEulaInfo** | Pointer to [**OriginalEulaInfo**](OriginalEulaInfo.md) | Original EULA info of the offer. It is used to store the original EULA info of the offer. used for clone offer. | [optional] 
**OverrideDuplicateActiveOfferSameProduct** | Pointer to **bool** | OverrideDuplicateActiveOfferSameProduct signals that the seller has been warned about an existing active offer on the same (billing account, product) pair and wants to proceed with a second concurrent offer anyway. Suger&#39;s pre-flight guardrail (checkExistingActiveOffers in partner/gcp) rejects a second same-product offer by default because GCP&#39;s default Procurement API path rejects it with PRIVATE_OFFER_MUST_AMEND_EXISTING_OFFER at publish time. GCP&#39;s April 2025 \&quot;multiple concurrent orders\&quot; announcement made the second offer legitimate for some SaaS products (business-unit-specific subscriptions), so the seller must be able to override the guardrail after confirming the intent. Applicable for GCP Marketplace private offer only. | [optional] 
**PrettifiedErrorMessages** | Pointer to **[]string** | The prettified ErrorMessages. Using AI to make it more readable and understandable. The prettified error messages will be used for the offer related UI display. | [optional] 
**RenewalOfferType** | Pointer to [**AwsRenewalOfferType**](AwsRenewalOfferType.md) | Applicable for AWS Marketplace only, required when the IsRenewalOffer is true. Ignored for an agreement-based offer, like IsRenewalOffer. | [optional] 
**ReplacedOfferEndTime** | Pointer to **time.Time** | The end time of the replaced offer. Applicable for GCP Marketplace replacement offer only. | [optional] 
**ReplacedOfferPaymentRecurrence** | Pointer to **string** | The payment recurrence of the replaced (base) offer, captured when the replacement draft is saved. The draft edit page rebuilds the allowed payment-recurrence options from it, since that page navigates without an entitlement and cannot re-derive the base cadence. Applicable for GCP Marketplace replacement offer only. | [optional] 
**ReplacedOfferResourceName** | Pointer to **string** | The resource name of the GCP Marketplace offer that this offer is replacing. In format of \&quot;projects/{gcpProjectNumber}/services/{productServiceName}/privateOffers/{privateOfferId}\&quot; Applicable for GCP Marketplace replacement offer only. | [optional] 
**ReplacedResellerPrivateOfferPlan** | Pointer to **string** | The resource name of the GCP marketplace reseller private offer plan that this offer is replacing. In format of \&quot;resellerPrivateOfferPlans/{resellerOfferPrivatePlanId}\&quot; | [optional] 
**ReplacedStandardOfferResourceName** | Pointer to **string** | The resource name of the GCP Marketplace standard (list-price) offer that this private offer is replacing. In format of \&quot;projects/{project}/[locations/global/]services/{productServiceName}/standardOffers/{standardOfferId}\&quot; Kept separate from ReplacedOfferResourceName, which is private-offer-only. | [optional] 
**ResellerIds** | Pointer to **[]string** | The reseller IDs (in the identity.buyer table) associated with this offer. Only applicable for CPPO_OUT &amp; CPPO offers. | [optional] 
**SalesforceAccountId** | Pointer to **string** | The Salesforce account ID directly linked to the private offer if available. Lets a user associate an offer with a Salesforce Account without going through an opportunity. Surfaced alongside opportunity-linked offers in the Salesforce app&#39;s account insights panel (AccountController.getActiveAndAcceptedOffersForAccount). | [optional] 
**SalesforceEntitlementURL** | Pointer to **string** | The Salesforce entitlement URL | [optional] 
**SalesforceOpportunityId** | Pointer to **string** | The Salesforce opportunity ID of the private offer if available. | [optional] 
**SalesforceQuoteId** | Pointer to **string** | The Salesforce Quote ID of the private offer if available. | [optional] 
**SourceOfferCancelAfterPublishAt** | Pointer to **time.Time** | SourceOfferCancelAfterPublishAt is the time the source-offer cancellation was last attempted. | [optional] 
**SourceOfferCancelAfterPublishError** | Pointer to **string** | SourceOfferCancelAfterPublishError is the error/skip reason recorded when the source-offer cancellation did not succeed. Internal audit field. | [optional] 
**SourceOfferCancelAfterPublishStatus** | Pointer to **string** | SourceOfferCancelAfterPublishStatus tracks the outcome of the source-offer cancellation triggered after this offer reached PENDING_ACCEPTANCE: \&quot;\&quot; (not attempted), \&quot;PENDING\&quot;, \&quot;SENT\&quot;, \&quot;SKIPPED\&quot; or \&quot;FAILED\&quot;. Internal audit field; not shown to buyers. | [optional] 
**SourceOfferIdToCancelAfterPublish** | Pointer to **string** | SourceOfferIdToCancelAfterPublish is the Suger offer ID of the source GCP private offer that should be cancelled once this (cloned) offer reaches PENDING_ACCEPTANCE. Set by the console clone flow; consumed by the GCP create-response sync. Applicable for GCP Marketplace clone-and-cancel offers only. | [optional] 
**SupersededByOffers** | Pointer to [**[]OfferReference**](OfferReference.md) | The ACCEPTED Azure offers whose upgradedFrom points at this offer, newest first: the amendments that replaced it. Azure&#39;s upgradedFrom is held only by the amendment, so the Azure offer sync copies it here and an offer page can show \&quot;Superseded By\&quot; without searching every offer. Server-owned: only the sync writes it, through a write scoped to this key, and the metaInfo PATCH keeps the stored value. | [optional] 
**TestUsageMeteringEndTime** | Pointer to **time.Time** | The test usage metering end time. It is used for test usage metering only. Required if EnableTestUsageMetering is true. | [optional] 
**UpdateMessage** | Pointer to **string** | The message to notify when the offer is updated. | [optional] 
**WarningMessages** | Pointer to **[]string** | Warning messages for non-blocking issues that were auto-fixed. For example, deal type auto-fix when Native Renewal eligibility criteria are not met. | [optional] 

## Methods

### NewWorkloadMetaInfo

`func NewWorkloadMetaInfo() *WorkloadMetaInfo`

NewWorkloadMetaInfo instantiates a new WorkloadMetaInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWorkloadMetaInfoWithDefaults

`func NewWorkloadMetaInfoWithDefaults() *WorkloadMetaInfo`

NewWorkloadMetaInfoWithDefaults instantiates a new WorkloadMetaInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAceApnCrmUniqueIdentifier

`func (o *WorkloadMetaInfo) GetAceApnCrmUniqueIdentifier() string`

GetAceApnCrmUniqueIdentifier returns the AceApnCrmUniqueIdentifier field if non-nil, zero value otherwise.

### GetAceApnCrmUniqueIdentifierOk

`func (o *WorkloadMetaInfo) GetAceApnCrmUniqueIdentifierOk() (*string, bool)`

GetAceApnCrmUniqueIdentifierOk returns a tuple with the AceApnCrmUniqueIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAceApnCrmUniqueIdentifier

`func (o *WorkloadMetaInfo) SetAceApnCrmUniqueIdentifier(v string)`

SetAceApnCrmUniqueIdentifier sets AceApnCrmUniqueIdentifier field to given value.

### HasAceApnCrmUniqueIdentifier

`func (o *WorkloadMetaInfo) HasAceApnCrmUniqueIdentifier() bool`

HasAceApnCrmUniqueIdentifier returns a boolean if a field has been set.

### GetApprovalInfo

`func (o *WorkloadMetaInfo) GetApprovalInfo() ApprovalInfo`

GetApprovalInfo returns the ApprovalInfo field if non-nil, zero value otherwise.

### GetApprovalInfoOk

`func (o *WorkloadMetaInfo) GetApprovalInfoOk() (*ApprovalInfo, bool)`

GetApprovalInfoOk returns a tuple with the ApprovalInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApprovalInfo

`func (o *WorkloadMetaInfo) SetApprovalInfo(v ApprovalInfo)`

SetApprovalInfo sets ApprovalInfo field to given value.

### HasApprovalInfo

`func (o *WorkloadMetaInfo) HasApprovalInfo() bool`

HasApprovalInfo returns a boolean if a field has been set.

### GetAwsCppoAcknowledgments

`func (o *WorkloadMetaInfo) GetAwsCppoAcknowledgments() []map[string]interface{}`

GetAwsCppoAcknowledgments returns the AwsCppoAcknowledgments field if non-nil, zero value otherwise.

### GetAwsCppoAcknowledgmentsOk

`func (o *WorkloadMetaInfo) GetAwsCppoAcknowledgmentsOk() (*[]map[string]interface{}, bool)`

GetAwsCppoAcknowledgmentsOk returns a tuple with the AwsCppoAcknowledgments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsCppoAcknowledgments

`func (o *WorkloadMetaInfo) SetAwsCppoAcknowledgments(v []map[string]interface{})`

SetAwsCppoAcknowledgments sets AwsCppoAcknowledgments field to given value.

### HasAwsCppoAcknowledgments

`func (o *WorkloadMetaInfo) HasAwsCppoAcknowledgments() bool`

HasAwsCppoAcknowledgments returns a boolean if a field has been set.

### GetAwsRenewalAdjustedUplift

`func (o *WorkloadMetaInfo) GetAwsRenewalAdjustedUplift() AwsRenewalAdjustedUplift`

GetAwsRenewalAdjustedUplift returns the AwsRenewalAdjustedUplift field if non-nil, zero value otherwise.

### GetAwsRenewalAdjustedUpliftOk

`func (o *WorkloadMetaInfo) GetAwsRenewalAdjustedUpliftOk() (*AwsRenewalAdjustedUplift, bool)`

GetAwsRenewalAdjustedUpliftOk returns a tuple with the AwsRenewalAdjustedUplift field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsRenewalAdjustedUplift

`func (o *WorkloadMetaInfo) SetAwsRenewalAdjustedUplift(v AwsRenewalAdjustedUplift)`

SetAwsRenewalAdjustedUplift sets AwsRenewalAdjustedUplift field to given value.

### HasAwsRenewalAdjustedUplift

`func (o *WorkloadMetaInfo) HasAwsRenewalAdjustedUplift() bool`

HasAwsRenewalAdjustedUplift returns a boolean if a field has been set.

### GetAwsSaasProductDimensions

`func (o *WorkloadMetaInfo) GetAwsSaasProductDimensions() []AwsProductDimension`

GetAwsSaasProductDimensions returns the AwsSaasProductDimensions field if non-nil, zero value otherwise.

### GetAwsSaasProductDimensionsOk

`func (o *WorkloadMetaInfo) GetAwsSaasProductDimensionsOk() (*[]AwsProductDimension, bool)`

GetAwsSaasProductDimensionsOk returns a tuple with the AwsSaasProductDimensions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsSaasProductDimensions

`func (o *WorkloadMetaInfo) SetAwsSaasProductDimensions(v []AwsProductDimension)`

SetAwsSaasProductDimensions sets AwsSaasProductDimensions field to given value.

### HasAwsSaasProductDimensions

`func (o *WorkloadMetaInfo) HasAwsSaasProductDimensions() bool`

HasAwsSaasProductDimensions returns a boolean if a field has been set.

### GetAzureBillingAccountID

`func (o *WorkloadMetaInfo) GetAzureBillingAccountID() string`

GetAzureBillingAccountID returns the AzureBillingAccountID field if non-nil, zero value otherwise.

### GetAzureBillingAccountIDOk

`func (o *WorkloadMetaInfo) GetAzureBillingAccountIDOk() (*string, bool)`

GetAzureBillingAccountIDOk returns a tuple with the AzureBillingAccountID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAzureBillingAccountID

`func (o *WorkloadMetaInfo) SetAzureBillingAccountID(v string)`

SetAzureBillingAccountID sets AzureBillingAccountID field to given value.

### HasAzureBillingAccountID

`func (o *WorkloadMetaInfo) HasAzureBillingAccountID() bool`

HasAzureBillingAccountID returns a boolean if a field has been set.

### GetAzureOriginalOfferIDForUpgrade

`func (o *WorkloadMetaInfo) GetAzureOriginalOfferIDForUpgrade() string`

GetAzureOriginalOfferIDForUpgrade returns the AzureOriginalOfferIDForUpgrade field if non-nil, zero value otherwise.

### GetAzureOriginalOfferIDForUpgradeOk

`func (o *WorkloadMetaInfo) GetAzureOriginalOfferIDForUpgradeOk() (*string, bool)`

GetAzureOriginalOfferIDForUpgradeOk returns a tuple with the AzureOriginalOfferIDForUpgrade field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAzureOriginalOfferIDForUpgrade

`func (o *WorkloadMetaInfo) SetAzureOriginalOfferIDForUpgrade(v string)`

SetAzureOriginalOfferIDForUpgrade sets AzureOriginalOfferIDForUpgrade field to given value.

### HasAzureOriginalOfferIDForUpgrade

`func (o *WorkloadMetaInfo) HasAzureOriginalOfferIDForUpgrade() bool`

HasAzureOriginalOfferIDForUpgrade returns a boolean if a field has been set.

### GetBackfillLinks

`func (o *WorkloadMetaInfo) GetBackfillLinks() map[string]string`

GetBackfillLinks returns the BackfillLinks field if non-nil, zero value otherwise.

### GetBackfillLinksOk

`func (o *WorkloadMetaInfo) GetBackfillLinksOk() (*map[string]string, bool)`

GetBackfillLinksOk returns a tuple with the BackfillLinks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackfillLinks

`func (o *WorkloadMetaInfo) SetBackfillLinks(v map[string]string)`

SetBackfillLinks sets BackfillLinks field to given value.

### HasBackfillLinks

`func (o *WorkloadMetaInfo) HasBackfillLinks() bool`

HasBackfillLinks returns a boolean if a field has been set.

### GetBaseAgreementId

`func (o *WorkloadMetaInfo) GetBaseAgreementId() string`

GetBaseAgreementId returns the BaseAgreementId field if non-nil, zero value otherwise.

### GetBaseAgreementIdOk

`func (o *WorkloadMetaInfo) GetBaseAgreementIdOk() (*string, bool)`

GetBaseAgreementIdOk returns a tuple with the BaseAgreementId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBaseAgreementId

`func (o *WorkloadMetaInfo) SetBaseAgreementId(v string)`

SetBaseAgreementId sets BaseAgreementId field to given value.

### HasBaseAgreementId

`func (o *WorkloadMetaInfo) HasBaseAgreementId() bool`

HasBaseAgreementId returns a boolean if a field has been set.

### GetBaseEntitlementExternalId

`func (o *WorkloadMetaInfo) GetBaseEntitlementExternalId() string`

GetBaseEntitlementExternalId returns the BaseEntitlementExternalId field if non-nil, zero value otherwise.

### GetBaseEntitlementExternalIdOk

`func (o *WorkloadMetaInfo) GetBaseEntitlementExternalIdOk() (*string, bool)`

GetBaseEntitlementExternalIdOk returns a tuple with the BaseEntitlementExternalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBaseEntitlementExternalId

`func (o *WorkloadMetaInfo) SetBaseEntitlementExternalId(v string)`

SetBaseEntitlementExternalId sets BaseEntitlementExternalId field to given value.

### HasBaseEntitlementExternalId

`func (o *WorkloadMetaInfo) HasBaseEntitlementExternalId() bool`

HasBaseEntitlementExternalId returns a boolean if a field has been set.

### GetBulkLinkSyncedAt

`func (o *WorkloadMetaInfo) GetBulkLinkSyncedAt() time.Time`

GetBulkLinkSyncedAt returns the BulkLinkSyncedAt field if non-nil, zero value otherwise.

### GetBulkLinkSyncedAtOk

`func (o *WorkloadMetaInfo) GetBulkLinkSyncedAtOk() (*time.Time, bool)`

GetBulkLinkSyncedAtOk returns a tuple with the BulkLinkSyncedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBulkLinkSyncedAt

`func (o *WorkloadMetaInfo) SetBulkLinkSyncedAt(v time.Time)`

SetBulkLinkSyncedAt sets BulkLinkSyncedAt field to given value.

### HasBulkLinkSyncedAt

`func (o *WorkloadMetaInfo) HasBulkLinkSyncedAt() bool`

HasBulkLinkSyncedAt returns a boolean if a field has been set.

### GetBuyerCommitQuantities

`func (o *WorkloadMetaInfo) GetBuyerCommitQuantities() map[string]int32`

GetBuyerCommitQuantities returns the BuyerCommitQuantities field if non-nil, zero value otherwise.

### GetBuyerCommitQuantitiesOk

`func (o *WorkloadMetaInfo) GetBuyerCommitQuantitiesOk() (*map[string]int32, bool)`

GetBuyerCommitQuantitiesOk returns a tuple with the BuyerCommitQuantities field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuyerCommitQuantities

`func (o *WorkloadMetaInfo) SetBuyerCommitQuantities(v map[string]int32)`

SetBuyerCommitQuantities sets BuyerCommitQuantities field to given value.

### HasBuyerCommitQuantities

`func (o *WorkloadMetaInfo) HasBuyerCommitQuantities() bool`

HasBuyerCommitQuantities returns a boolean if a field has been set.

### GetBuyerIds

`func (o *WorkloadMetaInfo) GetBuyerIds() []string`

GetBuyerIds returns the BuyerIds field if non-nil, zero value otherwise.

### GetBuyerIdsOk

`func (o *WorkloadMetaInfo) GetBuyerIdsOk() (*[]string, bool)`

GetBuyerIdsOk returns a tuple with the BuyerIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuyerIds

`func (o *WorkloadMetaInfo) SetBuyerIds(v []string)`

SetBuyerIds sets BuyerIds field to given value.

### HasBuyerIds

`func (o *WorkloadMetaInfo) HasBuyerIds() bool`

HasBuyerIds returns a boolean if a field has been set.

### GetChargebeeSubscriptionID

`func (o *WorkloadMetaInfo) GetChargebeeSubscriptionID() string`

GetChargebeeSubscriptionID returns the ChargebeeSubscriptionID field if non-nil, zero value otherwise.

### GetChargebeeSubscriptionIDOk

`func (o *WorkloadMetaInfo) GetChargebeeSubscriptionIDOk() (*string, bool)`

GetChargebeeSubscriptionIDOk returns a tuple with the ChargebeeSubscriptionID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargebeeSubscriptionID

`func (o *WorkloadMetaInfo) SetChargebeeSubscriptionID(v string)`

SetChargebeeSubscriptionID sets ChargebeeSubscriptionID field to given value.

### HasChargebeeSubscriptionID

`func (o *WorkloadMetaInfo) HasChargebeeSubscriptionID() bool`

HasChargebeeSubscriptionID returns a boolean if a field has been set.

### GetContacts

`func (o *WorkloadMetaInfo) GetContacts() []Contact`

GetContacts returns the Contacts field if non-nil, zero value otherwise.

### GetContactsOk

`func (o *WorkloadMetaInfo) GetContactsOk() (*[]Contact, bool)`

GetContactsOk returns a tuple with the Contacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContacts

`func (o *WorkloadMetaInfo) SetContacts(v []Contact)`

SetContacts sets Contacts field to given value.

### HasContacts

`func (o *WorkloadMetaInfo) HasContacts() bool`

HasContacts returns a boolean if a field has been set.

### GetCosellReferralId

`func (o *WorkloadMetaInfo) GetCosellReferralId() string`

GetCosellReferralId returns the CosellReferralId field if non-nil, zero value otherwise.

### GetCosellReferralIdOk

`func (o *WorkloadMetaInfo) GetCosellReferralIdOk() (*string, bool)`

GetCosellReferralIdOk returns a tuple with the CosellReferralId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCosellReferralId

`func (o *WorkloadMetaInfo) SetCosellReferralId(v string)`

SetCosellReferralId sets CosellReferralId field to given value.

### HasCosellReferralId

`func (o *WorkloadMetaInfo) HasCosellReferralId() bool`

HasCosellReferralId returns a boolean if a field has been set.

### GetCppoInOfferId

`func (o *WorkloadMetaInfo) GetCppoInOfferId() string`

GetCppoInOfferId returns the CppoInOfferId field if non-nil, zero value otherwise.

### GetCppoInOfferIdOk

`func (o *WorkloadMetaInfo) GetCppoInOfferIdOk() (*string, bool)`

GetCppoInOfferIdOk returns a tuple with the CppoInOfferId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCppoInOfferId

`func (o *WorkloadMetaInfo) SetCppoInOfferId(v string)`

SetCppoInOfferId sets CppoInOfferId field to given value.

### HasCppoInOfferId

`func (o *WorkloadMetaInfo) HasCppoInOfferId() bool`

HasCppoInOfferId returns a boolean if a field has been set.

### GetCppoOfferId

`func (o *WorkloadMetaInfo) GetCppoOfferId() string`

GetCppoOfferId returns the CppoOfferId field if non-nil, zero value otherwise.

### GetCppoOfferIdOk

`func (o *WorkloadMetaInfo) GetCppoOfferIdOk() (*string, bool)`

GetCppoOfferIdOk returns a tuple with the CppoOfferId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCppoOfferId

`func (o *WorkloadMetaInfo) SetCppoOfferId(v string)`

SetCppoOfferId sets CppoOfferId field to given value.

### HasCppoOfferId

`func (o *WorkloadMetaInfo) HasCppoOfferId() bool`

HasCppoOfferId returns a boolean if a field has been set.

### GetCppoOutOfferId

`func (o *WorkloadMetaInfo) GetCppoOutOfferId() string`

GetCppoOutOfferId returns the CppoOutOfferId field if non-nil, zero value otherwise.

### GetCppoOutOfferIdOk

`func (o *WorkloadMetaInfo) GetCppoOutOfferIdOk() (*string, bool)`

GetCppoOutOfferIdOk returns a tuple with the CppoOutOfferId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCppoOutOfferId

`func (o *WorkloadMetaInfo) SetCppoOutOfferId(v string)`

SetCppoOutOfferId sets CppoOutOfferId field to given value.

### HasCppoOutOfferId

`func (o *WorkloadMetaInfo) HasCppoOutOfferId() bool`

HasCppoOutOfferId returns a boolean if a field has been set.

### GetCreateRetryAttempts

`func (o *WorkloadMetaInfo) GetCreateRetryAttempts() int32`

GetCreateRetryAttempts returns the CreateRetryAttempts field if non-nil, zero value otherwise.

### GetCreateRetryAttemptsOk

`func (o *WorkloadMetaInfo) GetCreateRetryAttemptsOk() (*int32, bool)`

GetCreateRetryAttemptsOk returns a tuple with the CreateRetryAttempts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreateRetryAttempts

`func (o *WorkloadMetaInfo) SetCreateRetryAttempts(v int32)`

SetCreateRetryAttempts sets CreateRetryAttempts field to given value.

### HasCreateRetryAttempts

`func (o *WorkloadMetaInfo) HasCreateRetryAttempts() bool`

HasCreateRetryAttempts returns a boolean if a field has been set.

### GetCreatedByEmail

`func (o *WorkloadMetaInfo) GetCreatedByEmail() string`

GetCreatedByEmail returns the CreatedByEmail field if non-nil, zero value otherwise.

### GetCreatedByEmailOk

`func (o *WorkloadMetaInfo) GetCreatedByEmailOk() (*string, bool)`

GetCreatedByEmailOk returns a tuple with the CreatedByEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedByEmail

`func (o *WorkloadMetaInfo) SetCreatedByEmail(v string)`

SetCreatedByEmail sets CreatedByEmail field to given value.

### HasCreatedByEmail

`func (o *WorkloadMetaInfo) HasCreatedByEmail() bool`

HasCreatedByEmail returns a boolean if a field has been set.

### GetCreatedBySource

`func (o *WorkloadMetaInfo) GetCreatedBySource() CreatedBySource`

GetCreatedBySource returns the CreatedBySource field if non-nil, zero value otherwise.

### GetCreatedBySourceOk

`func (o *WorkloadMetaInfo) GetCreatedBySourceOk() (*CreatedBySource, bool)`

GetCreatedBySourceOk returns a tuple with the CreatedBySource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBySource

`func (o *WorkloadMetaInfo) SetCreatedBySource(v CreatedBySource)`

SetCreatedBySource sets CreatedBySource field to given value.

### HasCreatedBySource

`func (o *WorkloadMetaInfo) HasCreatedBySource() bool`

HasCreatedBySource returns a boolean if a field has been set.

### GetCustomMetaInfo

`func (o *WorkloadMetaInfo) GetCustomMetaInfo() map[string]string`

GetCustomMetaInfo returns the CustomMetaInfo field if non-nil, zero value otherwise.

### GetCustomMetaInfoOk

`func (o *WorkloadMetaInfo) GetCustomMetaInfoOk() (*map[string]string, bool)`

GetCustomMetaInfoOk returns a tuple with the CustomMetaInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomMetaInfo

`func (o *WorkloadMetaInfo) SetCustomMetaInfo(v map[string]string)`

SetCustomMetaInfo sets CustomMetaInfo field to given value.

### HasCustomMetaInfo

`func (o *WorkloadMetaInfo) HasCustomMetaInfo() bool`

HasCustomMetaInfo returns a boolean if a field has been set.

### GetDiscount

`func (o *WorkloadMetaInfo) GetDiscount() float32`

GetDiscount returns the Discount field if non-nil, zero value otherwise.

### GetDiscountOk

`func (o *WorkloadMetaInfo) GetDiscountOk() (*float32, bool)`

GetDiscountOk returns a tuple with the Discount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiscount

`func (o *WorkloadMetaInfo) SetDiscount(v float32)`

SetDiscount sets Discount field to given value.

### HasDiscount

`func (o *WorkloadMetaInfo) HasDiscount() bool`

HasDiscount returns a boolean if a field has been set.

### SetDiscountNil

`func (o *WorkloadMetaInfo) SetDiscountNil(b bool)`

 SetDiscountNil sets the value for Discount to be an explicit nil

### UnsetDiscount
`func (o *WorkloadMetaInfo) UnsetDiscount()`

UnsetDiscount ensures that no value is present for Discount, not even an explicit nil
### GetDynamics365OpportunityId

`func (o *WorkloadMetaInfo) GetDynamics365OpportunityId() string`

GetDynamics365OpportunityId returns the Dynamics365OpportunityId field if non-nil, zero value otherwise.

### GetDynamics365OpportunityIdOk

`func (o *WorkloadMetaInfo) GetDynamics365OpportunityIdOk() (*string, bool)`

GetDynamics365OpportunityIdOk returns a tuple with the Dynamics365OpportunityId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDynamics365OpportunityId

`func (o *WorkloadMetaInfo) SetDynamics365OpportunityId(v string)`

SetDynamics365OpportunityId sets Dynamics365OpportunityId field to given value.

### HasDynamics365OpportunityId

`func (o *WorkloadMetaInfo) HasDynamics365OpportunityId() bool`

HasDynamics365OpportunityId returns a boolean if a field has been set.

### GetEnableTestUsageMetering

`func (o *WorkloadMetaInfo) GetEnableTestUsageMetering() bool`

GetEnableTestUsageMetering returns the EnableTestUsageMetering field if non-nil, zero value otherwise.

### GetEnableTestUsageMeteringOk

`func (o *WorkloadMetaInfo) GetEnableTestUsageMeteringOk() (*bool, bool)`

GetEnableTestUsageMeteringOk returns a tuple with the EnableTestUsageMetering field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableTestUsageMetering

`func (o *WorkloadMetaInfo) SetEnableTestUsageMetering(v bool)`

SetEnableTestUsageMetering sets EnableTestUsageMetering field to given value.

### HasEnableTestUsageMetering

`func (o *WorkloadMetaInfo) HasEnableTestUsageMetering() bool`

HasEnableTestUsageMetering returns a boolean if a field has been set.

### GetEntitlementCancellationSchedule

`func (o *WorkloadMetaInfo) GetEntitlementCancellationSchedule() CancellationSchedule`

GetEntitlementCancellationSchedule returns the EntitlementCancellationSchedule field if non-nil, zero value otherwise.

### GetEntitlementCancellationScheduleOk

`func (o *WorkloadMetaInfo) GetEntitlementCancellationScheduleOk() (*CancellationSchedule, bool)`

GetEntitlementCancellationScheduleOk returns a tuple with the EntitlementCancellationSchedule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntitlementCancellationSchedule

`func (o *WorkloadMetaInfo) SetEntitlementCancellationSchedule(v CancellationSchedule)`

SetEntitlementCancellationSchedule sets EntitlementCancellationSchedule field to given value.

### HasEntitlementCancellationSchedule

`func (o *WorkloadMetaInfo) HasEntitlementCancellationSchedule() bool`

HasEntitlementCancellationSchedule returns a boolean if a field has been set.

### GetErrorMessages

`func (o *WorkloadMetaInfo) GetErrorMessages() []string`

GetErrorMessages returns the ErrorMessages field if non-nil, zero value otherwise.

### GetErrorMessagesOk

`func (o *WorkloadMetaInfo) GetErrorMessagesOk() (*[]string, bool)`

GetErrorMessagesOk returns a tuple with the ErrorMessages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorMessages

`func (o *WorkloadMetaInfo) SetErrorMessages(v []string)`

SetErrorMessages sets ErrorMessages field to given value.

### HasErrorMessages

`func (o *WorkloadMetaInfo) HasErrorMessages() bool`

HasErrorMessages returns a boolean if a field has been set.

### GetGcpBillingAccountID

`func (o *WorkloadMetaInfo) GetGcpBillingAccountID() string`

GetGcpBillingAccountID returns the GcpBillingAccountID field if non-nil, zero value otherwise.

### GetGcpBillingAccountIDOk

`func (o *WorkloadMetaInfo) GetGcpBillingAccountIDOk() (*string, bool)`

GetGcpBillingAccountIDOk returns a tuple with the GcpBillingAccountID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpBillingAccountID

`func (o *WorkloadMetaInfo) SetGcpBillingAccountID(v string)`

SetGcpBillingAccountID sets GcpBillingAccountID field to given value.

### HasGcpBillingAccountID

`func (o *WorkloadMetaInfo) HasGcpBillingAccountID() bool`

HasGcpBillingAccountID returns a boolean if a field has been set.

### GetHubspotDealId

`func (o *WorkloadMetaInfo) GetHubspotDealId() string`

GetHubspotDealId returns the HubspotDealId field if non-nil, zero value otherwise.

### GetHubspotDealIdOk

`func (o *WorkloadMetaInfo) GetHubspotDealIdOk() (*string, bool)`

GetHubspotDealIdOk returns a tuple with the HubspotDealId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHubspotDealId

`func (o *WorkloadMetaInfo) SetHubspotDealId(v string)`

SetHubspotDealId sets HubspotDealId field to given value.

### HasHubspotDealId

`func (o *WorkloadMetaInfo) HasHubspotDealId() bool`

HasHubspotDealId returns a boolean if a field has been set.

### GetInternalNote

`func (o *WorkloadMetaInfo) GetInternalNote() string`

GetInternalNote returns the InternalNote field if non-nil, zero value otherwise.

### GetInternalNoteOk

`func (o *WorkloadMetaInfo) GetInternalNoteOk() (*string, bool)`

GetInternalNoteOk returns a tuple with the InternalNote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInternalNote

`func (o *WorkloadMetaInfo) SetInternalNote(v string)`

SetInternalNote sets InternalNote field to given value.

### HasInternalNote

`func (o *WorkloadMetaInfo) HasInternalNote() bool`

HasInternalNote returns a boolean if a field has been set.

### GetIsAgreementBasedOffer

`func (o *WorkloadMetaInfo) GetIsAgreementBasedOffer() bool`

GetIsAgreementBasedOffer returns the IsAgreementBasedOffer field if non-nil, zero value otherwise.

### GetIsAgreementBasedOfferOk

`func (o *WorkloadMetaInfo) GetIsAgreementBasedOfferOk() (*bool, bool)`

GetIsAgreementBasedOfferOk returns a tuple with the IsAgreementBasedOffer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsAgreementBasedOffer

`func (o *WorkloadMetaInfo) SetIsAgreementBasedOffer(v bool)`

SetIsAgreementBasedOffer sets IsAgreementBasedOffer field to given value.

### HasIsAgreementBasedOffer

`func (o *WorkloadMetaInfo) HasIsAgreementBasedOffer() bool`

HasIsAgreementBasedOffer returns a boolean if a field has been set.

### GetIsAzureUpgradeOffer

`func (o *WorkloadMetaInfo) GetIsAzureUpgradeOffer() bool`

GetIsAzureUpgradeOffer returns the IsAzureUpgradeOffer field if non-nil, zero value otherwise.

### GetIsAzureUpgradeOfferOk

`func (o *WorkloadMetaInfo) GetIsAzureUpgradeOfferOk() (*bool, bool)`

GetIsAzureUpgradeOfferOk returns a tuple with the IsAzureUpgradeOffer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsAzureUpgradeOffer

`func (o *WorkloadMetaInfo) SetIsAzureUpgradeOffer(v bool)`

SetIsAzureUpgradeOffer sets IsAzureUpgradeOffer field to given value.

### HasIsAzureUpgradeOffer

`func (o *WorkloadMetaInfo) HasIsAzureUpgradeOffer() bool`

HasIsAzureUpgradeOffer returns a boolean if a field has been set.

### GetIsGrossRevenueFullSync

`func (o *WorkloadMetaInfo) GetIsGrossRevenueFullSync() bool`

GetIsGrossRevenueFullSync returns the IsGrossRevenueFullSync field if non-nil, zero value otherwise.

### GetIsGrossRevenueFullSyncOk

`func (o *WorkloadMetaInfo) GetIsGrossRevenueFullSyncOk() (*bool, bool)`

GetIsGrossRevenueFullSyncOk returns a tuple with the IsGrossRevenueFullSync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsGrossRevenueFullSync

`func (o *WorkloadMetaInfo) SetIsGrossRevenueFullSync(v bool)`

SetIsGrossRevenueFullSync sets IsGrossRevenueFullSync field to given value.

### HasIsGrossRevenueFullSync

`func (o *WorkloadMetaInfo) HasIsGrossRevenueFullSync() bool`

HasIsGrossRevenueFullSync returns a boolean if a field has been set.

### GetIsRenewalOffer

`func (o *WorkloadMetaInfo) GetIsRenewalOffer() bool`

GetIsRenewalOffer returns the IsRenewalOffer field if non-nil, zero value otherwise.

### GetIsRenewalOfferOk

`func (o *WorkloadMetaInfo) GetIsRenewalOfferOk() (*bool, bool)`

GetIsRenewalOfferOk returns a tuple with the IsRenewalOffer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsRenewalOffer

`func (o *WorkloadMetaInfo) SetIsRenewalOffer(v bool)`

SetIsRenewalOffer sets IsRenewalOffer field to given value.

### HasIsRenewalOffer

`func (o *WorkloadMetaInfo) HasIsRenewalOffer() bool`

HasIsRenewalOffer returns a boolean if a field has been set.

### GetIsReplacementOffer

`func (o *WorkloadMetaInfo) GetIsReplacementOffer() bool`

GetIsReplacementOffer returns the IsReplacementOffer field if non-nil, zero value otherwise.

### GetIsReplacementOfferOk

`func (o *WorkloadMetaInfo) GetIsReplacementOfferOk() (*bool, bool)`

GetIsReplacementOfferOk returns a tuple with the IsReplacementOffer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsReplacementOffer

`func (o *WorkloadMetaInfo) SetIsReplacementOffer(v bool)`

SetIsReplacementOffer sets IsReplacementOffer field to given value.

### HasIsReplacementOffer

`func (o *WorkloadMetaInfo) HasIsReplacementOffer() bool`

HasIsReplacementOffer returns a boolean if a field has been set.

### GetLastModifiedBy

`func (o *WorkloadMetaInfo) GetLastModifiedBy() LastModifiedBy`

GetLastModifiedBy returns the LastModifiedBy field if non-nil, zero value otherwise.

### GetLastModifiedByOk

`func (o *WorkloadMetaInfo) GetLastModifiedByOk() (*LastModifiedBy, bool)`

GetLastModifiedByOk returns a tuple with the LastModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastModifiedBy

`func (o *WorkloadMetaInfo) SetLastModifiedBy(v LastModifiedBy)`

SetLastModifiedBy sets LastModifiedBy field to given value.

### HasLastModifiedBy

`func (o *WorkloadMetaInfo) HasLastModifiedBy() bool`

HasLastModifiedBy returns a boolean if a field has been set.

### GetNextCreateRetryAt

`func (o *WorkloadMetaInfo) GetNextCreateRetryAt() time.Time`

GetNextCreateRetryAt returns the NextCreateRetryAt field if non-nil, zero value otherwise.

### GetNextCreateRetryAtOk

`func (o *WorkloadMetaInfo) GetNextCreateRetryAtOk() (*time.Time, bool)`

GetNextCreateRetryAtOk returns a tuple with the NextCreateRetryAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextCreateRetryAt

`func (o *WorkloadMetaInfo) SetNextCreateRetryAt(v time.Time)`

SetNextCreateRetryAt sets NextCreateRetryAt field to given value.

### HasNextCreateRetryAt

`func (o *WorkloadMetaInfo) HasNextCreateRetryAt() bool`

HasNextCreateRetryAt returns a boolean if a field has been set.

### GetNotifications

`func (o *WorkloadMetaInfo) GetNotifications() []NotificationEvent`

GetNotifications returns the Notifications field if non-nil, zero value otherwise.

### GetNotificationsOk

`func (o *WorkloadMetaInfo) GetNotificationsOk() (*[]NotificationEvent, bool)`

GetNotificationsOk returns a tuple with the Notifications field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotifications

`func (o *WorkloadMetaInfo) SetNotifications(v []NotificationEvent)`

SetNotifications sets Notifications field to given value.

### HasNotifications

`func (o *WorkloadMetaInfo) HasNotifications() bool`

HasNotifications returns a boolean if a field has been set.

### GetOfferAcceptDate

`func (o *WorkloadMetaInfo) GetOfferAcceptDate() time.Time`

GetOfferAcceptDate returns the OfferAcceptDate field if non-nil, zero value otherwise.

### GetOfferAcceptDateOk

`func (o *WorkloadMetaInfo) GetOfferAcceptDateOk() (*time.Time, bool)`

GetOfferAcceptDateOk returns a tuple with the OfferAcceptDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOfferAcceptDate

`func (o *WorkloadMetaInfo) SetOfferAcceptDate(v time.Time)`

SetOfferAcceptDate sets OfferAcceptDate field to given value.

### HasOfferAcceptDate

`func (o *WorkloadMetaInfo) HasOfferAcceptDate() bool`

HasOfferAcceptDate returns a boolean if a field has been set.

### GetOfferCreationSuccessDate

`func (o *WorkloadMetaInfo) GetOfferCreationSuccessDate() time.Time`

GetOfferCreationSuccessDate returns the OfferCreationSuccessDate field if non-nil, zero value otherwise.

### GetOfferCreationSuccessDateOk

`func (o *WorkloadMetaInfo) GetOfferCreationSuccessDateOk() (*time.Time, bool)`

GetOfferCreationSuccessDateOk returns a tuple with the OfferCreationSuccessDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOfferCreationSuccessDate

`func (o *WorkloadMetaInfo) SetOfferCreationSuccessDate(v time.Time)`

SetOfferCreationSuccessDate sets OfferCreationSuccessDate field to given value.

### HasOfferCreationSuccessDate

`func (o *WorkloadMetaInfo) HasOfferCreationSuccessDate() bool`

HasOfferCreationSuccessDate returns a boolean if a field has been set.

### GetOrbAppliedCreditLedgerEntries

`func (o *WorkloadMetaInfo) GetOrbAppliedCreditLedgerEntries() map[string]float32`

GetOrbAppliedCreditLedgerEntries returns the OrbAppliedCreditLedgerEntries field if non-nil, zero value otherwise.

### GetOrbAppliedCreditLedgerEntriesOk

`func (o *WorkloadMetaInfo) GetOrbAppliedCreditLedgerEntriesOk() (*map[string]float32, bool)`

GetOrbAppliedCreditLedgerEntriesOk returns a tuple with the OrbAppliedCreditLedgerEntries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrbAppliedCreditLedgerEntries

`func (o *WorkloadMetaInfo) SetOrbAppliedCreditLedgerEntries(v map[string]float32)`

SetOrbAppliedCreditLedgerEntries sets OrbAppliedCreditLedgerEntries field to given value.

### HasOrbAppliedCreditLedgerEntries

`func (o *WorkloadMetaInfo) HasOrbAppliedCreditLedgerEntries() bool`

HasOrbAppliedCreditLedgerEntries returns a boolean if a field has been set.

### GetOriginalEulaInfo

`func (o *WorkloadMetaInfo) GetOriginalEulaInfo() OriginalEulaInfo`

GetOriginalEulaInfo returns the OriginalEulaInfo field if non-nil, zero value otherwise.

### GetOriginalEulaInfoOk

`func (o *WorkloadMetaInfo) GetOriginalEulaInfoOk() (*OriginalEulaInfo, bool)`

GetOriginalEulaInfoOk returns a tuple with the OriginalEulaInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginalEulaInfo

`func (o *WorkloadMetaInfo) SetOriginalEulaInfo(v OriginalEulaInfo)`

SetOriginalEulaInfo sets OriginalEulaInfo field to given value.

### HasOriginalEulaInfo

`func (o *WorkloadMetaInfo) HasOriginalEulaInfo() bool`

HasOriginalEulaInfo returns a boolean if a field has been set.

### GetOverrideDuplicateActiveOfferSameProduct

`func (o *WorkloadMetaInfo) GetOverrideDuplicateActiveOfferSameProduct() bool`

GetOverrideDuplicateActiveOfferSameProduct returns the OverrideDuplicateActiveOfferSameProduct field if non-nil, zero value otherwise.

### GetOverrideDuplicateActiveOfferSameProductOk

`func (o *WorkloadMetaInfo) GetOverrideDuplicateActiveOfferSameProductOk() (*bool, bool)`

GetOverrideDuplicateActiveOfferSameProductOk returns a tuple with the OverrideDuplicateActiveOfferSameProduct field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverrideDuplicateActiveOfferSameProduct

`func (o *WorkloadMetaInfo) SetOverrideDuplicateActiveOfferSameProduct(v bool)`

SetOverrideDuplicateActiveOfferSameProduct sets OverrideDuplicateActiveOfferSameProduct field to given value.

### HasOverrideDuplicateActiveOfferSameProduct

`func (o *WorkloadMetaInfo) HasOverrideDuplicateActiveOfferSameProduct() bool`

HasOverrideDuplicateActiveOfferSameProduct returns a boolean if a field has been set.

### GetPrettifiedErrorMessages

`func (o *WorkloadMetaInfo) GetPrettifiedErrorMessages() []string`

GetPrettifiedErrorMessages returns the PrettifiedErrorMessages field if non-nil, zero value otherwise.

### GetPrettifiedErrorMessagesOk

`func (o *WorkloadMetaInfo) GetPrettifiedErrorMessagesOk() (*[]string, bool)`

GetPrettifiedErrorMessagesOk returns a tuple with the PrettifiedErrorMessages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrettifiedErrorMessages

`func (o *WorkloadMetaInfo) SetPrettifiedErrorMessages(v []string)`

SetPrettifiedErrorMessages sets PrettifiedErrorMessages field to given value.

### HasPrettifiedErrorMessages

`func (o *WorkloadMetaInfo) HasPrettifiedErrorMessages() bool`

HasPrettifiedErrorMessages returns a boolean if a field has been set.

### GetRenewalOfferType

`func (o *WorkloadMetaInfo) GetRenewalOfferType() AwsRenewalOfferType`

GetRenewalOfferType returns the RenewalOfferType field if non-nil, zero value otherwise.

### GetRenewalOfferTypeOk

`func (o *WorkloadMetaInfo) GetRenewalOfferTypeOk() (*AwsRenewalOfferType, bool)`

GetRenewalOfferTypeOk returns a tuple with the RenewalOfferType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRenewalOfferType

`func (o *WorkloadMetaInfo) SetRenewalOfferType(v AwsRenewalOfferType)`

SetRenewalOfferType sets RenewalOfferType field to given value.

### HasRenewalOfferType

`func (o *WorkloadMetaInfo) HasRenewalOfferType() bool`

HasRenewalOfferType returns a boolean if a field has been set.

### GetReplacedOfferEndTime

`func (o *WorkloadMetaInfo) GetReplacedOfferEndTime() time.Time`

GetReplacedOfferEndTime returns the ReplacedOfferEndTime field if non-nil, zero value otherwise.

### GetReplacedOfferEndTimeOk

`func (o *WorkloadMetaInfo) GetReplacedOfferEndTimeOk() (*time.Time, bool)`

GetReplacedOfferEndTimeOk returns a tuple with the ReplacedOfferEndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReplacedOfferEndTime

`func (o *WorkloadMetaInfo) SetReplacedOfferEndTime(v time.Time)`

SetReplacedOfferEndTime sets ReplacedOfferEndTime field to given value.

### HasReplacedOfferEndTime

`func (o *WorkloadMetaInfo) HasReplacedOfferEndTime() bool`

HasReplacedOfferEndTime returns a boolean if a field has been set.

### GetReplacedOfferPaymentRecurrence

`func (o *WorkloadMetaInfo) GetReplacedOfferPaymentRecurrence() string`

GetReplacedOfferPaymentRecurrence returns the ReplacedOfferPaymentRecurrence field if non-nil, zero value otherwise.

### GetReplacedOfferPaymentRecurrenceOk

`func (o *WorkloadMetaInfo) GetReplacedOfferPaymentRecurrenceOk() (*string, bool)`

GetReplacedOfferPaymentRecurrenceOk returns a tuple with the ReplacedOfferPaymentRecurrence field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReplacedOfferPaymentRecurrence

`func (o *WorkloadMetaInfo) SetReplacedOfferPaymentRecurrence(v string)`

SetReplacedOfferPaymentRecurrence sets ReplacedOfferPaymentRecurrence field to given value.

### HasReplacedOfferPaymentRecurrence

`func (o *WorkloadMetaInfo) HasReplacedOfferPaymentRecurrence() bool`

HasReplacedOfferPaymentRecurrence returns a boolean if a field has been set.

### GetReplacedOfferResourceName

`func (o *WorkloadMetaInfo) GetReplacedOfferResourceName() string`

GetReplacedOfferResourceName returns the ReplacedOfferResourceName field if non-nil, zero value otherwise.

### GetReplacedOfferResourceNameOk

`func (o *WorkloadMetaInfo) GetReplacedOfferResourceNameOk() (*string, bool)`

GetReplacedOfferResourceNameOk returns a tuple with the ReplacedOfferResourceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReplacedOfferResourceName

`func (o *WorkloadMetaInfo) SetReplacedOfferResourceName(v string)`

SetReplacedOfferResourceName sets ReplacedOfferResourceName field to given value.

### HasReplacedOfferResourceName

`func (o *WorkloadMetaInfo) HasReplacedOfferResourceName() bool`

HasReplacedOfferResourceName returns a boolean if a field has been set.

### GetReplacedResellerPrivateOfferPlan

`func (o *WorkloadMetaInfo) GetReplacedResellerPrivateOfferPlan() string`

GetReplacedResellerPrivateOfferPlan returns the ReplacedResellerPrivateOfferPlan field if non-nil, zero value otherwise.

### GetReplacedResellerPrivateOfferPlanOk

`func (o *WorkloadMetaInfo) GetReplacedResellerPrivateOfferPlanOk() (*string, bool)`

GetReplacedResellerPrivateOfferPlanOk returns a tuple with the ReplacedResellerPrivateOfferPlan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReplacedResellerPrivateOfferPlan

`func (o *WorkloadMetaInfo) SetReplacedResellerPrivateOfferPlan(v string)`

SetReplacedResellerPrivateOfferPlan sets ReplacedResellerPrivateOfferPlan field to given value.

### HasReplacedResellerPrivateOfferPlan

`func (o *WorkloadMetaInfo) HasReplacedResellerPrivateOfferPlan() bool`

HasReplacedResellerPrivateOfferPlan returns a boolean if a field has been set.

### GetReplacedStandardOfferResourceName

`func (o *WorkloadMetaInfo) GetReplacedStandardOfferResourceName() string`

GetReplacedStandardOfferResourceName returns the ReplacedStandardOfferResourceName field if non-nil, zero value otherwise.

### GetReplacedStandardOfferResourceNameOk

`func (o *WorkloadMetaInfo) GetReplacedStandardOfferResourceNameOk() (*string, bool)`

GetReplacedStandardOfferResourceNameOk returns a tuple with the ReplacedStandardOfferResourceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReplacedStandardOfferResourceName

`func (o *WorkloadMetaInfo) SetReplacedStandardOfferResourceName(v string)`

SetReplacedStandardOfferResourceName sets ReplacedStandardOfferResourceName field to given value.

### HasReplacedStandardOfferResourceName

`func (o *WorkloadMetaInfo) HasReplacedStandardOfferResourceName() bool`

HasReplacedStandardOfferResourceName returns a boolean if a field has been set.

### GetResellerIds

`func (o *WorkloadMetaInfo) GetResellerIds() []string`

GetResellerIds returns the ResellerIds field if non-nil, zero value otherwise.

### GetResellerIdsOk

`func (o *WorkloadMetaInfo) GetResellerIdsOk() (*[]string, bool)`

GetResellerIdsOk returns a tuple with the ResellerIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResellerIds

`func (o *WorkloadMetaInfo) SetResellerIds(v []string)`

SetResellerIds sets ResellerIds field to given value.

### HasResellerIds

`func (o *WorkloadMetaInfo) HasResellerIds() bool`

HasResellerIds returns a boolean if a field has been set.

### GetSalesforceAccountId

`func (o *WorkloadMetaInfo) GetSalesforceAccountId() string`

GetSalesforceAccountId returns the SalesforceAccountId field if non-nil, zero value otherwise.

### GetSalesforceAccountIdOk

`func (o *WorkloadMetaInfo) GetSalesforceAccountIdOk() (*string, bool)`

GetSalesforceAccountIdOk returns a tuple with the SalesforceAccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesforceAccountId

`func (o *WorkloadMetaInfo) SetSalesforceAccountId(v string)`

SetSalesforceAccountId sets SalesforceAccountId field to given value.

### HasSalesforceAccountId

`func (o *WorkloadMetaInfo) HasSalesforceAccountId() bool`

HasSalesforceAccountId returns a boolean if a field has been set.

### GetSalesforceEntitlementURL

`func (o *WorkloadMetaInfo) GetSalesforceEntitlementURL() string`

GetSalesforceEntitlementURL returns the SalesforceEntitlementURL field if non-nil, zero value otherwise.

### GetSalesforceEntitlementURLOk

`func (o *WorkloadMetaInfo) GetSalesforceEntitlementURLOk() (*string, bool)`

GetSalesforceEntitlementURLOk returns a tuple with the SalesforceEntitlementURL field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesforceEntitlementURL

`func (o *WorkloadMetaInfo) SetSalesforceEntitlementURL(v string)`

SetSalesforceEntitlementURL sets SalesforceEntitlementURL field to given value.

### HasSalesforceEntitlementURL

`func (o *WorkloadMetaInfo) HasSalesforceEntitlementURL() bool`

HasSalesforceEntitlementURL returns a boolean if a field has been set.

### GetSalesforceOpportunityId

`func (o *WorkloadMetaInfo) GetSalesforceOpportunityId() string`

GetSalesforceOpportunityId returns the SalesforceOpportunityId field if non-nil, zero value otherwise.

### GetSalesforceOpportunityIdOk

`func (o *WorkloadMetaInfo) GetSalesforceOpportunityIdOk() (*string, bool)`

GetSalesforceOpportunityIdOk returns a tuple with the SalesforceOpportunityId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesforceOpportunityId

`func (o *WorkloadMetaInfo) SetSalesforceOpportunityId(v string)`

SetSalesforceOpportunityId sets SalesforceOpportunityId field to given value.

### HasSalesforceOpportunityId

`func (o *WorkloadMetaInfo) HasSalesforceOpportunityId() bool`

HasSalesforceOpportunityId returns a boolean if a field has been set.

### GetSalesforceQuoteId

`func (o *WorkloadMetaInfo) GetSalesforceQuoteId() string`

GetSalesforceQuoteId returns the SalesforceQuoteId field if non-nil, zero value otherwise.

### GetSalesforceQuoteIdOk

`func (o *WorkloadMetaInfo) GetSalesforceQuoteIdOk() (*string, bool)`

GetSalesforceQuoteIdOk returns a tuple with the SalesforceQuoteId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesforceQuoteId

`func (o *WorkloadMetaInfo) SetSalesforceQuoteId(v string)`

SetSalesforceQuoteId sets SalesforceQuoteId field to given value.

### HasSalesforceQuoteId

`func (o *WorkloadMetaInfo) HasSalesforceQuoteId() bool`

HasSalesforceQuoteId returns a boolean if a field has been set.

### GetSourceOfferCancelAfterPublishAt

`func (o *WorkloadMetaInfo) GetSourceOfferCancelAfterPublishAt() time.Time`

GetSourceOfferCancelAfterPublishAt returns the SourceOfferCancelAfterPublishAt field if non-nil, zero value otherwise.

### GetSourceOfferCancelAfterPublishAtOk

`func (o *WorkloadMetaInfo) GetSourceOfferCancelAfterPublishAtOk() (*time.Time, bool)`

GetSourceOfferCancelAfterPublishAtOk returns a tuple with the SourceOfferCancelAfterPublishAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceOfferCancelAfterPublishAt

`func (o *WorkloadMetaInfo) SetSourceOfferCancelAfterPublishAt(v time.Time)`

SetSourceOfferCancelAfterPublishAt sets SourceOfferCancelAfterPublishAt field to given value.

### HasSourceOfferCancelAfterPublishAt

`func (o *WorkloadMetaInfo) HasSourceOfferCancelAfterPublishAt() bool`

HasSourceOfferCancelAfterPublishAt returns a boolean if a field has been set.

### GetSourceOfferCancelAfterPublishError

`func (o *WorkloadMetaInfo) GetSourceOfferCancelAfterPublishError() string`

GetSourceOfferCancelAfterPublishError returns the SourceOfferCancelAfterPublishError field if non-nil, zero value otherwise.

### GetSourceOfferCancelAfterPublishErrorOk

`func (o *WorkloadMetaInfo) GetSourceOfferCancelAfterPublishErrorOk() (*string, bool)`

GetSourceOfferCancelAfterPublishErrorOk returns a tuple with the SourceOfferCancelAfterPublishError field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceOfferCancelAfterPublishError

`func (o *WorkloadMetaInfo) SetSourceOfferCancelAfterPublishError(v string)`

SetSourceOfferCancelAfterPublishError sets SourceOfferCancelAfterPublishError field to given value.

### HasSourceOfferCancelAfterPublishError

`func (o *WorkloadMetaInfo) HasSourceOfferCancelAfterPublishError() bool`

HasSourceOfferCancelAfterPublishError returns a boolean if a field has been set.

### GetSourceOfferCancelAfterPublishStatus

`func (o *WorkloadMetaInfo) GetSourceOfferCancelAfterPublishStatus() string`

GetSourceOfferCancelAfterPublishStatus returns the SourceOfferCancelAfterPublishStatus field if non-nil, zero value otherwise.

### GetSourceOfferCancelAfterPublishStatusOk

`func (o *WorkloadMetaInfo) GetSourceOfferCancelAfterPublishStatusOk() (*string, bool)`

GetSourceOfferCancelAfterPublishStatusOk returns a tuple with the SourceOfferCancelAfterPublishStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceOfferCancelAfterPublishStatus

`func (o *WorkloadMetaInfo) SetSourceOfferCancelAfterPublishStatus(v string)`

SetSourceOfferCancelAfterPublishStatus sets SourceOfferCancelAfterPublishStatus field to given value.

### HasSourceOfferCancelAfterPublishStatus

`func (o *WorkloadMetaInfo) HasSourceOfferCancelAfterPublishStatus() bool`

HasSourceOfferCancelAfterPublishStatus returns a boolean if a field has been set.

### GetSourceOfferIdToCancelAfterPublish

`func (o *WorkloadMetaInfo) GetSourceOfferIdToCancelAfterPublish() string`

GetSourceOfferIdToCancelAfterPublish returns the SourceOfferIdToCancelAfterPublish field if non-nil, zero value otherwise.

### GetSourceOfferIdToCancelAfterPublishOk

`func (o *WorkloadMetaInfo) GetSourceOfferIdToCancelAfterPublishOk() (*string, bool)`

GetSourceOfferIdToCancelAfterPublishOk returns a tuple with the SourceOfferIdToCancelAfterPublish field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceOfferIdToCancelAfterPublish

`func (o *WorkloadMetaInfo) SetSourceOfferIdToCancelAfterPublish(v string)`

SetSourceOfferIdToCancelAfterPublish sets SourceOfferIdToCancelAfterPublish field to given value.

### HasSourceOfferIdToCancelAfterPublish

`func (o *WorkloadMetaInfo) HasSourceOfferIdToCancelAfterPublish() bool`

HasSourceOfferIdToCancelAfterPublish returns a boolean if a field has been set.

### GetSupersededByOffers

`func (o *WorkloadMetaInfo) GetSupersededByOffers() []OfferReference`

GetSupersededByOffers returns the SupersededByOffers field if non-nil, zero value otherwise.

### GetSupersededByOffersOk

`func (o *WorkloadMetaInfo) GetSupersededByOffersOk() (*[]OfferReference, bool)`

GetSupersededByOffersOk returns a tuple with the SupersededByOffers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupersededByOffers

`func (o *WorkloadMetaInfo) SetSupersededByOffers(v []OfferReference)`

SetSupersededByOffers sets SupersededByOffers field to given value.

### HasSupersededByOffers

`func (o *WorkloadMetaInfo) HasSupersededByOffers() bool`

HasSupersededByOffers returns a boolean if a field has been set.

### GetTestUsageMeteringEndTime

`func (o *WorkloadMetaInfo) GetTestUsageMeteringEndTime() time.Time`

GetTestUsageMeteringEndTime returns the TestUsageMeteringEndTime field if non-nil, zero value otherwise.

### GetTestUsageMeteringEndTimeOk

`func (o *WorkloadMetaInfo) GetTestUsageMeteringEndTimeOk() (*time.Time, bool)`

GetTestUsageMeteringEndTimeOk returns a tuple with the TestUsageMeteringEndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestUsageMeteringEndTime

`func (o *WorkloadMetaInfo) SetTestUsageMeteringEndTime(v time.Time)`

SetTestUsageMeteringEndTime sets TestUsageMeteringEndTime field to given value.

### HasTestUsageMeteringEndTime

`func (o *WorkloadMetaInfo) HasTestUsageMeteringEndTime() bool`

HasTestUsageMeteringEndTime returns a boolean if a field has been set.

### GetUpdateMessage

`func (o *WorkloadMetaInfo) GetUpdateMessage() string`

GetUpdateMessage returns the UpdateMessage field if non-nil, zero value otherwise.

### GetUpdateMessageOk

`func (o *WorkloadMetaInfo) GetUpdateMessageOk() (*string, bool)`

GetUpdateMessageOk returns a tuple with the UpdateMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdateMessage

`func (o *WorkloadMetaInfo) SetUpdateMessage(v string)`

SetUpdateMessage sets UpdateMessage field to given value.

### HasUpdateMessage

`func (o *WorkloadMetaInfo) HasUpdateMessage() bool`

HasUpdateMessage returns a boolean if a field has been set.

### GetWarningMessages

`func (o *WorkloadMetaInfo) GetWarningMessages() []string`

GetWarningMessages returns the WarningMessages field if non-nil, zero value otherwise.

### GetWarningMessagesOk

`func (o *WorkloadMetaInfo) GetWarningMessagesOk() (*[]string, bool)`

GetWarningMessagesOk returns a tuple with the WarningMessages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWarningMessages

`func (o *WorkloadMetaInfo) SetWarningMessages(v []string)`

SetWarningMessages sets WarningMessages field to given value.

### HasWarningMessages

`func (o *WorkloadMetaInfo) HasWarningMessages() bool`

HasWarningMessages returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


