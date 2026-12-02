# OfferInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AdditionalEulaUrls** | Pointer to **[]string** | The URL of the additional EULA files. Only applicable when EulaType &#x3D; CUSTOM. The additional EULA files will be attached to the EULA file in the EulaUrl, and form a single EULA file. | [optional] 
**AdditionalResellerEulaUrls** | Pointer to **[]string** | The URL of the additional reseller EULA files. Only applicable when ResellerEulaType &#x3D; CUSTOM. | [optional] 
**AttachEulaType** | Pointer to [**EulaType**](EulaType.md) | Attach the standard EULA file to the CUSTOM EULA file. Only applicable when EulaType &#x3D; CUSTOM | [optional] 
**AutoRenew** | Pointer to **bool** | Is this offer Auto Renew enabled. Coarse/back-compat flag, derivable from AwsRenewalTerm !&#x3D; nil. | [optional] 
**AwsAgreementDuration** | Pointer to **string** | Aws private subscription offer Usage duration. ISO8601 format. P300D means the contract Usage start date At acceptance, and with duration 300 days. | [optional] 
**AwsChannelPartner** | Pointer to [**AwsChannelPartner**](AwsChannelPartner.md) | The AWS channel partner (reseller), only applicable for AWS Marketplace CPPO_OUT or CPPO offers. | [optional] 
**AwsCppoEventDetail** | Pointer to [**AwsMarketplaceEventBridgeEventDetail**](AwsMarketplaceEventBridgeEventDetail.md) | AWS EventBridge Event, only applicable for AWS Marketplace CPPO offers. | [optional] 
**AwsCppoOpportunity** | Pointer to [**AwsMarketplaceCppoOpportunity**](AwsMarketplaceCppoOpportunity.md) | AWS CPPO Opportunity, only applicable for AWS Marketplace CPPO_OUT or CPPO_IN offers. | [optional] 
**AwsMachineLearningContractDuration** | Pointer to **int32** | For AWS machine learning contract private offer only. The contract duration of the offer in months. | [optional] 
**AwsMarkupPercentage** | Pointer to **float32** | AWS private reseller offer using markup percentage. 10.0 represent 10% partner margin. | [optional] 
**AwsNetPaymentTerm** | Pointer to [**NullableAwsMarketplaceNetPaymentTerm**](AwsMarketplaceNetPaymentTerm.md) | AwsNetPaymentTerm is the buyer term for purchase records and the maximum for resale authorizations. Downstream offers store only their buyer term; revenue stores only the accepted buyer term, while the linked authorization retains its maximum. | [optional] 
**AwsOfferSetId** | Pointer to **string** | For AWS Offer Set feature. If this offer is linked to an offer set, save the OfferSet ID in this field. An offer set is a collection of offers that can be shared with a customer. | [optional] 
**AwsRenewalTerm** | Pointer to [**AwsRenewalTerm**](AwsRenewalTerm.md) | Pre-authorized auto-renewal (PAR) config for AWS Contract offers — the seller&#39;s proposed renewal template, fixed at offer creation (data-model Entity 1). nil &#x3D; no renewal term. | [optional] 
**AwsResaleAuthorizationId** | Pointer to **string** | AWS ResaleAuthorizationId(CPPO_IN offer id) for CPPO offers of the reseller. | [optional] 
**AzureOriginalPlan** | Pointer to [**AzureMarketplacePriceAndAvailabilityPrivateOfferPlan**](AzureMarketplacePriceAndAvailabilityPrivateOfferPlan.md) | The origin pricing of Azure plan. Only applicable for Azure Marketplace plans. | [optional] 
**AzurePlanSoftwareReservations** | Pointer to [**[]AzureMarketplacePriceAndAvailabilitySoftwareReservation**](AzureMarketplacePriceAndAvailabilitySoftwareReservation.md) | All software reservation billing term options from the Azure plan (e.g., monthly, 1-year, 3-year with different discounts). Only applicable for Azure Marketplace VM offers with software reservations. | [optional] 
**AzurePrivateOffer** | Pointer to [**AzureMarketplacePrivateOffer**](AzureMarketplacePrivateOffer.md) | The private offer for Azure Marketplace. Only applicable for Azure Marketplace private offers. | [optional] 
**AzureProductVariant** | Pointer to [**AzureProductVariant**](AzureProductVariant.md) | For Azure marketplace only. | [optional] 
**AzureResaleEnabledOfferAuthorization** | Pointer to [**AzureMarketplaceResaleEnabledOfferAuthorization**](AzureMarketplaceResaleEnabledOfferAuthorization.md) | The resale-enabled offer authorization for Azure Marketplace: set when this Partner_AZURE + OfferType_CPPO_OUT offer is a publisher&#39;s standing grant to a resale partner rather than a private offer. Mutually exclusive with AzurePrivateOffer — the Azure offer routes, validation, workflows and sync all branch on this being non-nil. See partner/azure/marketplace_resale_authorization.go for the design note. | [optional] 
**AzureVmImageSkuIds** | Pointer to **[]string** | VM image SKU ids associated with this VM plan (gen1/gen2/arm64 variants). Azure billing reports each customer&#39;s deployment as one of these skuId values in the CMA PlanId, so revenue matching uses this list to resolve a suffixed PlanId back to the base plan&#39;s offer. Only applicable for Azure Marketplace VM default offers. | [optional] 
**BillableDimensions** | Pointer to [**[]BillableDimension**](BillableDimension.md) | Usage based metering dimensions based on Billable Metrics, managed by Suger only. | [optional] 
**BillingCycle** | Pointer to [**BillingCycle**](BillingCycle.md) | Billing Cycle for the offer. | [optional] 
**BillingIntervalInMonths** | Pointer to **int32** | Billing interval in months for the offer. | [optional] 
**BuyerAwsAccountIds** | Pointer to **[]string** | The buyers&#39; AWS Account IDs of this offer. | [optional] 
**BuyerAzureTenants** | Pointer to [**[]AzureAudience**](AzureAudience.md) | The buyers&#39; Azure tenants of this offer. | [optional] 
**BuyerCountryCodes** | Pointer to **[]string** | The buyer region availability of this AWS private offer, as ISO 3166-1 alpha-2 country codes. When set, the buyer can only accept the offer from one of these countries. Empty means no region restriction. Not applicable to CPPO_OUT (resale authorization) offers. | [optional] 
**CommitAmount** | Pointer to **float32** | The amount that the buyer has committed to pay, before discount if applicable. It can be monthly commitment or total commitment. When you create a GCP private offer or reseller private offer plan without paymentInstallments, set this to the flat fee (or commitment) for one billing period of gcpPaymentRecurrence, in USD: it is the only field sent to GCP, and a fee left only on commits[].rate is rejected. On an offer read back from GCP Marketplace this same field is the total over the offer term, not the per-period fee. Elsewhere it is for display or analysis and not used for billing. | [optional] 
**CommitBillingIntervalInMonths** | Pointer to **int32** | Deprecated: Use BillingIntervalInMonths instead. | [optional] 
**Commits** | Pointer to [**[]CommitDimension**](CommitDimension.md) | Recurring flat fee for the offer, managed by cloud marketplaces or Suger. | [optional] 
**Currency** | Pointer to **string** | The currency code of the offer. ISO 4217 format. GCP Marketplace private offers are USD only; any other value is rejected. | [optional] 
**DeliveryMethod** | Pointer to [**OfferDeliveryMethod**](OfferDeliveryMethod.md) | The public/private delivery method of the offer, derived from OfferType at persistence time (see DeriveOfferDeliveryMethod). This is the user-facing rename of Visibility; both carry the same value and Visibility is retained for backwards compatibility. | [optional] 
**Dimensions** | Pointer to [**[]MeteringDimension**](MeteringDimension.md) | Usage based metering dimensions defined on cloud marketplaces, managed by Cloud marketplaces only. | [optional] 
**DiscountGroupApplications** | Pointer to [**[]OfferDiscountGroupApplication**](OfferDiscountGroupApplication.md) | Discount groups applied to this offer&#39;s metering dimensions (Dimension Tagging &amp; Discount Groups). Suger-managed: retained across marketplace sync. The slice order is the precedence (first match wins). This is an audit/re-render/re-resolve record — the submitted prices live in Dimensions[].Rate (AWS/Azure) / GcpSkuDiscounts (GCP). | [optional] 
**DiscountPercentage** | Pointer to **float32** | The discount percentage off the original price. For example, 20 means 20% off. 0 means no discount. Absent if it was never set; a saved 0 is returned as 0. It can be discount off the commitment amount or discount off the usage price. | [optional] 
**DocusignEnvelopeIds** | Pointer to **map[string]string** | The Docusign envelope IDs generated for the offer. The key is the contact ID, the value is the Docusign envelope ID. | [optional] 
**EulaMergeOrder** | Pointer to **[]int32** | The merge order of the EULA files. Only applicable when EulaType &#x3D; CUSTOM. Elements are the original index of the EULA files in the index they should be transferred to, where original indexes are: AttachEulaType is index 0, EulaUrl is index 1, additionalEulaUrls is index 2 onwards. | [optional] 
**EulaType** | Pointer to [**EulaType**](EulaType.md) |  | [optional] 
**EulaUrl** | Pointer to **string** |  | [optional] 
**GcpCotermAlignment** | Pointer to [**StructsGcpMarketplaceCotermAlignment**](StructsGcpMarketplaceCotermAlignment.md) | GcpCotermAlignment controls the end-time relationship between a GCP Marketplace replacement offer and the offer it replaces. ALIGN_END_TIME inherits the replaced offer&#39;s end time (coterming); COTERM_ALIGNMENT_UNSPECIFIED (the default) lets the provider set an explicit end time. Only applicable to GCP Marketplace replacement offers. | [optional] 
**GcpCustomerInfo** | Pointer to [**GcpMarketplacePrivateOfferCustomerInfo**](GcpMarketplacePrivateOfferCustomerInfo.md) | Only required when creating GCP Marketplace private offer. | [optional] 
**GcpDuration** | Pointer to **int32** | The duration of the offer in months. Only required when creating GCP Marketplace private offer. | [optional] 
**GcpFeatures** | Pointer to [**[]GcpMarketplaceProductFeatureValue**](GcpMarketplaceProductFeatureValue.md) | Optional when creating GCP Marketplace private offer. Custom feature values to set for the private offer. Each feature name must exist in the product&#39;s feature list. The feature list is available at product.Info.GcpProduct.ListingSpec.PurchaseSpec.Features. | [optional] 
**GcpMaxRenewalTimes** | Pointer to **int32** | Optional when creating a GCP Marketplace private offer with AutoRenew enabled. The number of times the customer can renew the offer after its first term. The first term plus every renewal cannot exceed 84 months (7 years), so a 12-month term renews at most 6 times. 0 (unset) means 1 renewal. Ignored when AutoRenew is false, and for CUSTOM_PERIOD (installment) offers, which cannot renew. | [optional] 
**GcpMetrics** | Pointer to [**[]GcpMarketplaceProductMeteringMetric**](GcpMarketplaceProductMeteringMetric.md) | Only applicable for GCP Marketplace Offers (the default or private offer) | [optional] 
**GcpOfferDataSource** | Pointer to [**StructsGcpOfferDataSource**](StructsGcpOfferDataSource.md) | GcpOfferDataSource records which channel CREATED this offer — the Commerce Producer SDK (API) or gcp-chrome (CHROME) — and is what cancel/extend route on. Only the SDK create path sets it; sync never claims ownership of an offer it merely discovered, and an offer predating the SDK path carries no value (treated as CHROME). | [optional] 
**GcpOfferDealType** | Pointer to [**GcpMarketplaceOfferDealType**](GcpMarketplaceOfferDealType.md) | Optional when creating GCP Marketplace private offer and replacement offer. | [optional] 
**GcpOfferEndTimeExclusive** | Pointer to **time.Time** | GcpOfferEndTimeExclusive is a server-owned presentation boundary for the matching GCP resource: EndTime for a retained exclusive checkpoint, or one UTC calendar day after a duration-derived inclusive EndTime from SDK readback. It never changes a term or entitlement end. Create and draft requests cannot set it. | [optional] 
**GcpPaymentRecurrence** | Pointer to [**StructsGcpMarketplacePaymentRecurrence**](StructsGcpMarketplacePaymentRecurrence.md) | GcpPaymentRecurrence is the billing cadence selected by the provider when creating a GCP Marketplace private offer or amendment/replacement offer. One of MONTHLY_PERIOD, QUARTERLY_PERIOD, YEARLY_PERIOD, or CUSTOM_PERIOD. CUSTOM_PERIOD is the only value that pairs with PaymentInstallments; the other three denote GCP-managed billing on that cadence within the offer term.  This field is authoritative on submission: GcpPaymentSchedule is derived from it server-side, and ValidateGcpPaymentRecurrenceAndInstallments enforces the installments↔recurrence invariant before any payload reaches GCP. | [optional] 
**GcpPaymentSchedule** | Pointer to [**PaymentScheduleType**](PaymentScheduleType.md) | GcpPaymentSchedule was previously set by the GCP private offer creation/amendment forms (PREPAY / POSTPAY). The forms now expose GcpPaymentRecurrence instead, and the marketplace service derives this field server-side from (GcpPaymentRecurrence, GcpPlans, GcpUsagePlanPriceModel) before sending the offer to GCP. The field is retained because downstream readers (pkg/etl, pkg/structs/gcp_util, pkg/structs/rds_db_util, and the legacy PREPAY/POSTPAY branching in partner/gcp/marketplace_private_offer.go) still consume it. TODO: It will be deprecated in the future and replaced by PaymentSchedule. | [optional] 
**GcpPlans** | Pointer to [**[]GcpMarketplaceProductPurchaseOptionSpec**](GcpMarketplaceProductPurchaseOptionSpec.md) | Only applicable for GCP Marketplace | [optional] 
**GcpPrivateOffer** | Pointer to [**GcpMarketplacePrivateOffer**](GcpMarketplacePrivateOffer.md) | The private offer for GCP Marketplace. Only applicable for GCP Marketplace private offers. | [optional] 
**GcpProviderInfo** | Pointer to [**GcpMarketplacePrivateOfferProviderInfo**](GcpMarketplacePrivateOfferProviderInfo.md) | Only required when creating GCP Marketplace private offer. | [optional] 
**GcpProviderInternalNote** | Pointer to **string** | Optional when creating GCP Marketplace private offer. The internal note for the seller/ISV. It is only visible to the seller/ISV. | [optional] 
**GcpProviderPublicNote** | Pointer to **string** | Optional when creating GCP Marketplace private offer. By default, it is the same as offer name. The public note for the buyer. It is visible to the buyer. | [optional] 
**GcpResellerPrivateOfferPlan** | Pointer to [**GcpMarketplaceResellerPrivateOfferPlan**](GcpMarketplaceResellerPrivateOfferPlan.md) |  | [optional] 
**GcpSkuDiscounts** | Pointer to [**[]GcpOfferSkuDiscount**](GcpOfferSkuDiscount.md) | GcpSkuDiscounts contains per-metric discount percentages for GCP POSTPAY offers. Each entry specifies a discount for a specific usage metric identified by its metricId (from the plan&#39;s priceInfo.usageFees). For PREPAY offers, use PaymentInstallment.SkuDiscounts instead. | [optional] 
**GcpSowAgreementDocument** | Pointer to [**GcpAgreementDocument**](GcpAgreementDocument.md) | Optional when creating GCP Marketplace private offer for professional services. | [optional] 
**GcpUsagePlanPriceModel** | Pointer to [**GcpMarketplaceUsagePlanPriceModel**](GcpMarketplaceUsagePlanPriceModel.md) | Only applicable for GCP Marketplace with Usage plan. Not appliable for Subscription plan. | [optional] 
**GracePeriodInDays** | Pointer to **int32** | The grace period in days for the offer. This is the number of days during which invoices remain in draft status, for reviewing. This filed can be overridden at the entitlement level. | [optional] 
**IsMeteringOverageCommit** | Pointer to **bool** | Whether the usage metering will only be charged for the amount that exceeds the committed amount. e.g. the buyer has committed $100, and the usage is $120, - if true, the buyer will be charged for the usage at $20, and the commit at $100. - if false, the buyer will be charged for the usage at $120, and the commit at $100. | [optional] 
**NetTermsInDays** | Pointer to **int32** | The net terms in days for the offer. This is the number of days the buyer has to pay the invoice. This filed can be overridden at the entitlement level. | [optional] 
**OracleOffer** | Pointer to [**OracleMarketplaceOffer**](OracleMarketplaceOffer.md) | The private offer for Oracle Cloud Marketplace. Only applicable for Oracle Marketplace private offers. | [optional] 
**PaymentInstallments** | Pointer to [**[]PaymentInstallment**](PaymentInstallment.md) | For flexible payment schedule, managed by cloud marketplaces or Suger. | [optional] 
**PaymentSchedule** | Pointer to [**PaymentScheduleType**](PaymentScheduleType.md) | The payment schedule for the offer. PREPAY means the buyer pays before the service is provided. POSTPAY means the buyer pays after the service is provided. | [optional] 
**PdfURL** | Pointer to **string** | Not needed when creating stripe offer This URL points to the PDF version of the offer. | [optional] 
**PrivateOfferUrl** | Pointer to **string** | The URL of the private offer sent to buyers to accept. Only applicable for private offer. | [optional] 
**ProratedBilling** | Pointer to **bool** | Prorated billing for the offer. If true, the billing is prorated based on the start date and end date. If false, the billing is not prorated. This filed can be overridden at the entitlement level. | [optional] 
**RefundCancellationPolicy** | Pointer to **string** |  | [optional] 
**ResellerAttachEulaType** | Pointer to [**EulaType**](EulaType.md) | Attach the standard EULA file to the CUSTOM EULA file. Only applicable when EulaType &#x3D; CUSTOM | [optional] 
**ResellerEulaType** | Pointer to [**EulaType**](EulaType.md) | The type of the reseller EULA. Only applicable for CPPO offers. | [optional] 
**ResellerEulaUrl** | Pointer to **string** |  | [optional] 
**SellerNotes** | Pointer to **string** |  | [optional] 
**SnowflakeOffer** | Pointer to [**SnowflakeMarketplaceOffer**](SnowflakeMarketplaceOffer.md) | The private offer for Snowflake marketplace. Only applicable for Snowflake Marketplace offers. | [optional] 
**StartTime** | Pointer to **time.Time** | Optional when creating AWS or GCP Marketplace private offer on the contract product. The future start time of the offer if it is not started on the acceptance. | [optional] 
**TaxIds** | Pointer to **[]string** | Tax ids for the offer, used to calculate the tax amount for the offer. This field can be overridden at the entitlement level. | [optional] 
**TrialConfig** | Pointer to [**TrialConfig**](TrialConfig.md) | The offer for Direct. Only applicable for Direct offers. It is used in Stripe, Adyen, and other direct payment providers. The trial configuration for the offer. | [optional] 
**UsageBillingIntervalInMonths** | Pointer to **int32** | Deprecated: Use BillingIntervalInMonths instead. | [optional] 
**Visibility** | Pointer to **string** | The public/private origin of the offer, derived from OfferType at persistence time (see DeriveOfferVisibility): PUBLIC for the marketplace default/free-trial listing offer, PRIVATE for negotiated private offers. | [optional] 

## Methods

### NewOfferInfo

`func NewOfferInfo() *OfferInfo`

NewOfferInfo instantiates a new OfferInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOfferInfoWithDefaults

`func NewOfferInfoWithDefaults() *OfferInfo`

NewOfferInfoWithDefaults instantiates a new OfferInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAdditionalEulaUrls

`func (o *OfferInfo) GetAdditionalEulaUrls() []string`

GetAdditionalEulaUrls returns the AdditionalEulaUrls field if non-nil, zero value otherwise.

### GetAdditionalEulaUrlsOk

`func (o *OfferInfo) GetAdditionalEulaUrlsOk() (*[]string, bool)`

GetAdditionalEulaUrlsOk returns a tuple with the AdditionalEulaUrls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdditionalEulaUrls

`func (o *OfferInfo) SetAdditionalEulaUrls(v []string)`

SetAdditionalEulaUrls sets AdditionalEulaUrls field to given value.

### HasAdditionalEulaUrls

`func (o *OfferInfo) HasAdditionalEulaUrls() bool`

HasAdditionalEulaUrls returns a boolean if a field has been set.

### GetAdditionalResellerEulaUrls

`func (o *OfferInfo) GetAdditionalResellerEulaUrls() []string`

GetAdditionalResellerEulaUrls returns the AdditionalResellerEulaUrls field if non-nil, zero value otherwise.

### GetAdditionalResellerEulaUrlsOk

`func (o *OfferInfo) GetAdditionalResellerEulaUrlsOk() (*[]string, bool)`

GetAdditionalResellerEulaUrlsOk returns a tuple with the AdditionalResellerEulaUrls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdditionalResellerEulaUrls

`func (o *OfferInfo) SetAdditionalResellerEulaUrls(v []string)`

SetAdditionalResellerEulaUrls sets AdditionalResellerEulaUrls field to given value.

### HasAdditionalResellerEulaUrls

`func (o *OfferInfo) HasAdditionalResellerEulaUrls() bool`

HasAdditionalResellerEulaUrls returns a boolean if a field has been set.

### GetAttachEulaType

`func (o *OfferInfo) GetAttachEulaType() EulaType`

GetAttachEulaType returns the AttachEulaType field if non-nil, zero value otherwise.

### GetAttachEulaTypeOk

`func (o *OfferInfo) GetAttachEulaTypeOk() (*EulaType, bool)`

GetAttachEulaTypeOk returns a tuple with the AttachEulaType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttachEulaType

`func (o *OfferInfo) SetAttachEulaType(v EulaType)`

SetAttachEulaType sets AttachEulaType field to given value.

### HasAttachEulaType

`func (o *OfferInfo) HasAttachEulaType() bool`

HasAttachEulaType returns a boolean if a field has been set.

### GetAutoRenew

`func (o *OfferInfo) GetAutoRenew() bool`

GetAutoRenew returns the AutoRenew field if non-nil, zero value otherwise.

### GetAutoRenewOk

`func (o *OfferInfo) GetAutoRenewOk() (*bool, bool)`

GetAutoRenewOk returns a tuple with the AutoRenew field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoRenew

`func (o *OfferInfo) SetAutoRenew(v bool)`

SetAutoRenew sets AutoRenew field to given value.

### HasAutoRenew

`func (o *OfferInfo) HasAutoRenew() bool`

HasAutoRenew returns a boolean if a field has been set.

### GetAwsAgreementDuration

`func (o *OfferInfo) GetAwsAgreementDuration() string`

GetAwsAgreementDuration returns the AwsAgreementDuration field if non-nil, zero value otherwise.

### GetAwsAgreementDurationOk

`func (o *OfferInfo) GetAwsAgreementDurationOk() (*string, bool)`

GetAwsAgreementDurationOk returns a tuple with the AwsAgreementDuration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsAgreementDuration

`func (o *OfferInfo) SetAwsAgreementDuration(v string)`

SetAwsAgreementDuration sets AwsAgreementDuration field to given value.

### HasAwsAgreementDuration

`func (o *OfferInfo) HasAwsAgreementDuration() bool`

HasAwsAgreementDuration returns a boolean if a field has been set.

### GetAwsChannelPartner

`func (o *OfferInfo) GetAwsChannelPartner() AwsChannelPartner`

GetAwsChannelPartner returns the AwsChannelPartner field if non-nil, zero value otherwise.

### GetAwsChannelPartnerOk

`func (o *OfferInfo) GetAwsChannelPartnerOk() (*AwsChannelPartner, bool)`

GetAwsChannelPartnerOk returns a tuple with the AwsChannelPartner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsChannelPartner

`func (o *OfferInfo) SetAwsChannelPartner(v AwsChannelPartner)`

SetAwsChannelPartner sets AwsChannelPartner field to given value.

### HasAwsChannelPartner

`func (o *OfferInfo) HasAwsChannelPartner() bool`

HasAwsChannelPartner returns a boolean if a field has been set.

### GetAwsCppoEventDetail

`func (o *OfferInfo) GetAwsCppoEventDetail() AwsMarketplaceEventBridgeEventDetail`

GetAwsCppoEventDetail returns the AwsCppoEventDetail field if non-nil, zero value otherwise.

### GetAwsCppoEventDetailOk

`func (o *OfferInfo) GetAwsCppoEventDetailOk() (*AwsMarketplaceEventBridgeEventDetail, bool)`

GetAwsCppoEventDetailOk returns a tuple with the AwsCppoEventDetail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsCppoEventDetail

`func (o *OfferInfo) SetAwsCppoEventDetail(v AwsMarketplaceEventBridgeEventDetail)`

SetAwsCppoEventDetail sets AwsCppoEventDetail field to given value.

### HasAwsCppoEventDetail

`func (o *OfferInfo) HasAwsCppoEventDetail() bool`

HasAwsCppoEventDetail returns a boolean if a field has been set.

### GetAwsCppoOpportunity

`func (o *OfferInfo) GetAwsCppoOpportunity() AwsMarketplaceCppoOpportunity`

GetAwsCppoOpportunity returns the AwsCppoOpportunity field if non-nil, zero value otherwise.

### GetAwsCppoOpportunityOk

`func (o *OfferInfo) GetAwsCppoOpportunityOk() (*AwsMarketplaceCppoOpportunity, bool)`

GetAwsCppoOpportunityOk returns a tuple with the AwsCppoOpportunity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsCppoOpportunity

`func (o *OfferInfo) SetAwsCppoOpportunity(v AwsMarketplaceCppoOpportunity)`

SetAwsCppoOpportunity sets AwsCppoOpportunity field to given value.

### HasAwsCppoOpportunity

`func (o *OfferInfo) HasAwsCppoOpportunity() bool`

HasAwsCppoOpportunity returns a boolean if a field has been set.

### GetAwsMachineLearningContractDuration

`func (o *OfferInfo) GetAwsMachineLearningContractDuration() int32`

GetAwsMachineLearningContractDuration returns the AwsMachineLearningContractDuration field if non-nil, zero value otherwise.

### GetAwsMachineLearningContractDurationOk

`func (o *OfferInfo) GetAwsMachineLearningContractDurationOk() (*int32, bool)`

GetAwsMachineLearningContractDurationOk returns a tuple with the AwsMachineLearningContractDuration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsMachineLearningContractDuration

`func (o *OfferInfo) SetAwsMachineLearningContractDuration(v int32)`

SetAwsMachineLearningContractDuration sets AwsMachineLearningContractDuration field to given value.

### HasAwsMachineLearningContractDuration

`func (o *OfferInfo) HasAwsMachineLearningContractDuration() bool`

HasAwsMachineLearningContractDuration returns a boolean if a field has been set.

### GetAwsMarkupPercentage

`func (o *OfferInfo) GetAwsMarkupPercentage() float32`

GetAwsMarkupPercentage returns the AwsMarkupPercentage field if non-nil, zero value otherwise.

### GetAwsMarkupPercentageOk

`func (o *OfferInfo) GetAwsMarkupPercentageOk() (*float32, bool)`

GetAwsMarkupPercentageOk returns a tuple with the AwsMarkupPercentage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsMarkupPercentage

`func (o *OfferInfo) SetAwsMarkupPercentage(v float32)`

SetAwsMarkupPercentage sets AwsMarkupPercentage field to given value.

### HasAwsMarkupPercentage

`func (o *OfferInfo) HasAwsMarkupPercentage() bool`

HasAwsMarkupPercentage returns a boolean if a field has been set.

### GetAwsNetPaymentTerm

`func (o *OfferInfo) GetAwsNetPaymentTerm() AwsMarketplaceNetPaymentTerm`

GetAwsNetPaymentTerm returns the AwsNetPaymentTerm field if non-nil, zero value otherwise.

### GetAwsNetPaymentTermOk

`func (o *OfferInfo) GetAwsNetPaymentTermOk() (*AwsMarketplaceNetPaymentTerm, bool)`

GetAwsNetPaymentTermOk returns a tuple with the AwsNetPaymentTerm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsNetPaymentTerm

`func (o *OfferInfo) SetAwsNetPaymentTerm(v AwsMarketplaceNetPaymentTerm)`

SetAwsNetPaymentTerm sets AwsNetPaymentTerm field to given value.

### HasAwsNetPaymentTerm

`func (o *OfferInfo) HasAwsNetPaymentTerm() bool`

HasAwsNetPaymentTerm returns a boolean if a field has been set.

### SetAwsNetPaymentTermNil

`func (o *OfferInfo) SetAwsNetPaymentTermNil(b bool)`

 SetAwsNetPaymentTermNil sets the value for AwsNetPaymentTerm to be an explicit nil

### UnsetAwsNetPaymentTerm
`func (o *OfferInfo) UnsetAwsNetPaymentTerm()`

UnsetAwsNetPaymentTerm ensures that no value is present for AwsNetPaymentTerm, not even an explicit nil
### GetAwsOfferSetId

`func (o *OfferInfo) GetAwsOfferSetId() string`

GetAwsOfferSetId returns the AwsOfferSetId field if non-nil, zero value otherwise.

### GetAwsOfferSetIdOk

`func (o *OfferInfo) GetAwsOfferSetIdOk() (*string, bool)`

GetAwsOfferSetIdOk returns a tuple with the AwsOfferSetId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsOfferSetId

`func (o *OfferInfo) SetAwsOfferSetId(v string)`

SetAwsOfferSetId sets AwsOfferSetId field to given value.

### HasAwsOfferSetId

`func (o *OfferInfo) HasAwsOfferSetId() bool`

HasAwsOfferSetId returns a boolean if a field has been set.

### GetAwsRenewalTerm

`func (o *OfferInfo) GetAwsRenewalTerm() AwsRenewalTerm`

GetAwsRenewalTerm returns the AwsRenewalTerm field if non-nil, zero value otherwise.

### GetAwsRenewalTermOk

`func (o *OfferInfo) GetAwsRenewalTermOk() (*AwsRenewalTerm, bool)`

GetAwsRenewalTermOk returns a tuple with the AwsRenewalTerm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsRenewalTerm

`func (o *OfferInfo) SetAwsRenewalTerm(v AwsRenewalTerm)`

SetAwsRenewalTerm sets AwsRenewalTerm field to given value.

### HasAwsRenewalTerm

`func (o *OfferInfo) HasAwsRenewalTerm() bool`

HasAwsRenewalTerm returns a boolean if a field has been set.

### GetAwsResaleAuthorizationId

`func (o *OfferInfo) GetAwsResaleAuthorizationId() string`

GetAwsResaleAuthorizationId returns the AwsResaleAuthorizationId field if non-nil, zero value otherwise.

### GetAwsResaleAuthorizationIdOk

`func (o *OfferInfo) GetAwsResaleAuthorizationIdOk() (*string, bool)`

GetAwsResaleAuthorizationIdOk returns a tuple with the AwsResaleAuthorizationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsResaleAuthorizationId

`func (o *OfferInfo) SetAwsResaleAuthorizationId(v string)`

SetAwsResaleAuthorizationId sets AwsResaleAuthorizationId field to given value.

### HasAwsResaleAuthorizationId

`func (o *OfferInfo) HasAwsResaleAuthorizationId() bool`

HasAwsResaleAuthorizationId returns a boolean if a field has been set.

### GetAzureOriginalPlan

`func (o *OfferInfo) GetAzureOriginalPlan() AzureMarketplacePriceAndAvailabilityPrivateOfferPlan`

GetAzureOriginalPlan returns the AzureOriginalPlan field if non-nil, zero value otherwise.

### GetAzureOriginalPlanOk

`func (o *OfferInfo) GetAzureOriginalPlanOk() (*AzureMarketplacePriceAndAvailabilityPrivateOfferPlan, bool)`

GetAzureOriginalPlanOk returns a tuple with the AzureOriginalPlan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAzureOriginalPlan

`func (o *OfferInfo) SetAzureOriginalPlan(v AzureMarketplacePriceAndAvailabilityPrivateOfferPlan)`

SetAzureOriginalPlan sets AzureOriginalPlan field to given value.

### HasAzureOriginalPlan

`func (o *OfferInfo) HasAzureOriginalPlan() bool`

HasAzureOriginalPlan returns a boolean if a field has been set.

### GetAzurePlanSoftwareReservations

`func (o *OfferInfo) GetAzurePlanSoftwareReservations() []AzureMarketplacePriceAndAvailabilitySoftwareReservation`

GetAzurePlanSoftwareReservations returns the AzurePlanSoftwareReservations field if non-nil, zero value otherwise.

### GetAzurePlanSoftwareReservationsOk

`func (o *OfferInfo) GetAzurePlanSoftwareReservationsOk() (*[]AzureMarketplacePriceAndAvailabilitySoftwareReservation, bool)`

GetAzurePlanSoftwareReservationsOk returns a tuple with the AzurePlanSoftwareReservations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAzurePlanSoftwareReservations

`func (o *OfferInfo) SetAzurePlanSoftwareReservations(v []AzureMarketplacePriceAndAvailabilitySoftwareReservation)`

SetAzurePlanSoftwareReservations sets AzurePlanSoftwareReservations field to given value.

### HasAzurePlanSoftwareReservations

`func (o *OfferInfo) HasAzurePlanSoftwareReservations() bool`

HasAzurePlanSoftwareReservations returns a boolean if a field has been set.

### GetAzurePrivateOffer

`func (o *OfferInfo) GetAzurePrivateOffer() AzureMarketplacePrivateOffer`

GetAzurePrivateOffer returns the AzurePrivateOffer field if non-nil, zero value otherwise.

### GetAzurePrivateOfferOk

`func (o *OfferInfo) GetAzurePrivateOfferOk() (*AzureMarketplacePrivateOffer, bool)`

GetAzurePrivateOfferOk returns a tuple with the AzurePrivateOffer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAzurePrivateOffer

`func (o *OfferInfo) SetAzurePrivateOffer(v AzureMarketplacePrivateOffer)`

SetAzurePrivateOffer sets AzurePrivateOffer field to given value.

### HasAzurePrivateOffer

`func (o *OfferInfo) HasAzurePrivateOffer() bool`

HasAzurePrivateOffer returns a boolean if a field has been set.

### GetAzureProductVariant

`func (o *OfferInfo) GetAzureProductVariant() AzureProductVariant`

GetAzureProductVariant returns the AzureProductVariant field if non-nil, zero value otherwise.

### GetAzureProductVariantOk

`func (o *OfferInfo) GetAzureProductVariantOk() (*AzureProductVariant, bool)`

GetAzureProductVariantOk returns a tuple with the AzureProductVariant field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAzureProductVariant

`func (o *OfferInfo) SetAzureProductVariant(v AzureProductVariant)`

SetAzureProductVariant sets AzureProductVariant field to given value.

### HasAzureProductVariant

`func (o *OfferInfo) HasAzureProductVariant() bool`

HasAzureProductVariant returns a boolean if a field has been set.

### GetAzureResaleEnabledOfferAuthorization

`func (o *OfferInfo) GetAzureResaleEnabledOfferAuthorization() AzureMarketplaceResaleEnabledOfferAuthorization`

GetAzureResaleEnabledOfferAuthorization returns the AzureResaleEnabledOfferAuthorization field if non-nil, zero value otherwise.

### GetAzureResaleEnabledOfferAuthorizationOk

`func (o *OfferInfo) GetAzureResaleEnabledOfferAuthorizationOk() (*AzureMarketplaceResaleEnabledOfferAuthorization, bool)`

GetAzureResaleEnabledOfferAuthorizationOk returns a tuple with the AzureResaleEnabledOfferAuthorization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAzureResaleEnabledOfferAuthorization

`func (o *OfferInfo) SetAzureResaleEnabledOfferAuthorization(v AzureMarketplaceResaleEnabledOfferAuthorization)`

SetAzureResaleEnabledOfferAuthorization sets AzureResaleEnabledOfferAuthorization field to given value.

### HasAzureResaleEnabledOfferAuthorization

`func (o *OfferInfo) HasAzureResaleEnabledOfferAuthorization() bool`

HasAzureResaleEnabledOfferAuthorization returns a boolean if a field has been set.

### GetAzureVmImageSkuIds

`func (o *OfferInfo) GetAzureVmImageSkuIds() []string`

GetAzureVmImageSkuIds returns the AzureVmImageSkuIds field if non-nil, zero value otherwise.

### GetAzureVmImageSkuIdsOk

`func (o *OfferInfo) GetAzureVmImageSkuIdsOk() (*[]string, bool)`

GetAzureVmImageSkuIdsOk returns a tuple with the AzureVmImageSkuIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAzureVmImageSkuIds

`func (o *OfferInfo) SetAzureVmImageSkuIds(v []string)`

SetAzureVmImageSkuIds sets AzureVmImageSkuIds field to given value.

### HasAzureVmImageSkuIds

`func (o *OfferInfo) HasAzureVmImageSkuIds() bool`

HasAzureVmImageSkuIds returns a boolean if a field has been set.

### GetBillableDimensions

`func (o *OfferInfo) GetBillableDimensions() []BillableDimension`

GetBillableDimensions returns the BillableDimensions field if non-nil, zero value otherwise.

### GetBillableDimensionsOk

`func (o *OfferInfo) GetBillableDimensionsOk() (*[]BillableDimension, bool)`

GetBillableDimensionsOk returns a tuple with the BillableDimensions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBillableDimensions

`func (o *OfferInfo) SetBillableDimensions(v []BillableDimension)`

SetBillableDimensions sets BillableDimensions field to given value.

### HasBillableDimensions

`func (o *OfferInfo) HasBillableDimensions() bool`

HasBillableDimensions returns a boolean if a field has been set.

### GetBillingCycle

`func (o *OfferInfo) GetBillingCycle() BillingCycle`

GetBillingCycle returns the BillingCycle field if non-nil, zero value otherwise.

### GetBillingCycleOk

`func (o *OfferInfo) GetBillingCycleOk() (*BillingCycle, bool)`

GetBillingCycleOk returns a tuple with the BillingCycle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBillingCycle

`func (o *OfferInfo) SetBillingCycle(v BillingCycle)`

SetBillingCycle sets BillingCycle field to given value.

### HasBillingCycle

`func (o *OfferInfo) HasBillingCycle() bool`

HasBillingCycle returns a boolean if a field has been set.

### GetBillingIntervalInMonths

`func (o *OfferInfo) GetBillingIntervalInMonths() int32`

GetBillingIntervalInMonths returns the BillingIntervalInMonths field if non-nil, zero value otherwise.

### GetBillingIntervalInMonthsOk

`func (o *OfferInfo) GetBillingIntervalInMonthsOk() (*int32, bool)`

GetBillingIntervalInMonthsOk returns a tuple with the BillingIntervalInMonths field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBillingIntervalInMonths

`func (o *OfferInfo) SetBillingIntervalInMonths(v int32)`

SetBillingIntervalInMonths sets BillingIntervalInMonths field to given value.

### HasBillingIntervalInMonths

`func (o *OfferInfo) HasBillingIntervalInMonths() bool`

HasBillingIntervalInMonths returns a boolean if a field has been set.

### GetBuyerAwsAccountIds

`func (o *OfferInfo) GetBuyerAwsAccountIds() []string`

GetBuyerAwsAccountIds returns the BuyerAwsAccountIds field if non-nil, zero value otherwise.

### GetBuyerAwsAccountIdsOk

`func (o *OfferInfo) GetBuyerAwsAccountIdsOk() (*[]string, bool)`

GetBuyerAwsAccountIdsOk returns a tuple with the BuyerAwsAccountIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuyerAwsAccountIds

`func (o *OfferInfo) SetBuyerAwsAccountIds(v []string)`

SetBuyerAwsAccountIds sets BuyerAwsAccountIds field to given value.

### HasBuyerAwsAccountIds

`func (o *OfferInfo) HasBuyerAwsAccountIds() bool`

HasBuyerAwsAccountIds returns a boolean if a field has been set.

### GetBuyerAzureTenants

`func (o *OfferInfo) GetBuyerAzureTenants() []AzureAudience`

GetBuyerAzureTenants returns the BuyerAzureTenants field if non-nil, zero value otherwise.

### GetBuyerAzureTenantsOk

`func (o *OfferInfo) GetBuyerAzureTenantsOk() (*[]AzureAudience, bool)`

GetBuyerAzureTenantsOk returns a tuple with the BuyerAzureTenants field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuyerAzureTenants

`func (o *OfferInfo) SetBuyerAzureTenants(v []AzureAudience)`

SetBuyerAzureTenants sets BuyerAzureTenants field to given value.

### HasBuyerAzureTenants

`func (o *OfferInfo) HasBuyerAzureTenants() bool`

HasBuyerAzureTenants returns a boolean if a field has been set.

### GetBuyerCountryCodes

`func (o *OfferInfo) GetBuyerCountryCodes() []string`

GetBuyerCountryCodes returns the BuyerCountryCodes field if non-nil, zero value otherwise.

### GetBuyerCountryCodesOk

`func (o *OfferInfo) GetBuyerCountryCodesOk() (*[]string, bool)`

GetBuyerCountryCodesOk returns a tuple with the BuyerCountryCodes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuyerCountryCodes

`func (o *OfferInfo) SetBuyerCountryCodes(v []string)`

SetBuyerCountryCodes sets BuyerCountryCodes field to given value.

### HasBuyerCountryCodes

`func (o *OfferInfo) HasBuyerCountryCodes() bool`

HasBuyerCountryCodes returns a boolean if a field has been set.

### GetCommitAmount

`func (o *OfferInfo) GetCommitAmount() float32`

GetCommitAmount returns the CommitAmount field if non-nil, zero value otherwise.

### GetCommitAmountOk

`func (o *OfferInfo) GetCommitAmountOk() (*float32, bool)`

GetCommitAmountOk returns a tuple with the CommitAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommitAmount

`func (o *OfferInfo) SetCommitAmount(v float32)`

SetCommitAmount sets CommitAmount field to given value.

### HasCommitAmount

`func (o *OfferInfo) HasCommitAmount() bool`

HasCommitAmount returns a boolean if a field has been set.

### GetCommitBillingIntervalInMonths

`func (o *OfferInfo) GetCommitBillingIntervalInMonths() int32`

GetCommitBillingIntervalInMonths returns the CommitBillingIntervalInMonths field if non-nil, zero value otherwise.

### GetCommitBillingIntervalInMonthsOk

`func (o *OfferInfo) GetCommitBillingIntervalInMonthsOk() (*int32, bool)`

GetCommitBillingIntervalInMonthsOk returns a tuple with the CommitBillingIntervalInMonths field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommitBillingIntervalInMonths

`func (o *OfferInfo) SetCommitBillingIntervalInMonths(v int32)`

SetCommitBillingIntervalInMonths sets CommitBillingIntervalInMonths field to given value.

### HasCommitBillingIntervalInMonths

`func (o *OfferInfo) HasCommitBillingIntervalInMonths() bool`

HasCommitBillingIntervalInMonths returns a boolean if a field has been set.

### GetCommits

`func (o *OfferInfo) GetCommits() []CommitDimension`

GetCommits returns the Commits field if non-nil, zero value otherwise.

### GetCommitsOk

`func (o *OfferInfo) GetCommitsOk() (*[]CommitDimension, bool)`

GetCommitsOk returns a tuple with the Commits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommits

`func (o *OfferInfo) SetCommits(v []CommitDimension)`

SetCommits sets Commits field to given value.

### HasCommits

`func (o *OfferInfo) HasCommits() bool`

HasCommits returns a boolean if a field has been set.

### GetCurrency

`func (o *OfferInfo) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *OfferInfo) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *OfferInfo) SetCurrency(v string)`

SetCurrency sets Currency field to given value.

### HasCurrency

`func (o *OfferInfo) HasCurrency() bool`

HasCurrency returns a boolean if a field has been set.

### GetDeliveryMethod

`func (o *OfferInfo) GetDeliveryMethod() OfferDeliveryMethod`

GetDeliveryMethod returns the DeliveryMethod field if non-nil, zero value otherwise.

### GetDeliveryMethodOk

`func (o *OfferInfo) GetDeliveryMethodOk() (*OfferDeliveryMethod, bool)`

GetDeliveryMethodOk returns a tuple with the DeliveryMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeliveryMethod

`func (o *OfferInfo) SetDeliveryMethod(v OfferDeliveryMethod)`

SetDeliveryMethod sets DeliveryMethod field to given value.

### HasDeliveryMethod

`func (o *OfferInfo) HasDeliveryMethod() bool`

HasDeliveryMethod returns a boolean if a field has been set.

### GetDimensions

`func (o *OfferInfo) GetDimensions() []MeteringDimension`

GetDimensions returns the Dimensions field if non-nil, zero value otherwise.

### GetDimensionsOk

`func (o *OfferInfo) GetDimensionsOk() (*[]MeteringDimension, bool)`

GetDimensionsOk returns a tuple with the Dimensions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDimensions

`func (o *OfferInfo) SetDimensions(v []MeteringDimension)`

SetDimensions sets Dimensions field to given value.

### HasDimensions

`func (o *OfferInfo) HasDimensions() bool`

HasDimensions returns a boolean if a field has been set.

### GetDiscountGroupApplications

`func (o *OfferInfo) GetDiscountGroupApplications() []OfferDiscountGroupApplication`

GetDiscountGroupApplications returns the DiscountGroupApplications field if non-nil, zero value otherwise.

### GetDiscountGroupApplicationsOk

`func (o *OfferInfo) GetDiscountGroupApplicationsOk() (*[]OfferDiscountGroupApplication, bool)`

GetDiscountGroupApplicationsOk returns a tuple with the DiscountGroupApplications field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiscountGroupApplications

`func (o *OfferInfo) SetDiscountGroupApplications(v []OfferDiscountGroupApplication)`

SetDiscountGroupApplications sets DiscountGroupApplications field to given value.

### HasDiscountGroupApplications

`func (o *OfferInfo) HasDiscountGroupApplications() bool`

HasDiscountGroupApplications returns a boolean if a field has been set.

### GetDiscountPercentage

`func (o *OfferInfo) GetDiscountPercentage() float32`

GetDiscountPercentage returns the DiscountPercentage field if non-nil, zero value otherwise.

### GetDiscountPercentageOk

`func (o *OfferInfo) GetDiscountPercentageOk() (*float32, bool)`

GetDiscountPercentageOk returns a tuple with the DiscountPercentage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiscountPercentage

`func (o *OfferInfo) SetDiscountPercentage(v float32)`

SetDiscountPercentage sets DiscountPercentage field to given value.

### HasDiscountPercentage

`func (o *OfferInfo) HasDiscountPercentage() bool`

HasDiscountPercentage returns a boolean if a field has been set.

### GetDocusignEnvelopeIds

`func (o *OfferInfo) GetDocusignEnvelopeIds() map[string]string`

GetDocusignEnvelopeIds returns the DocusignEnvelopeIds field if non-nil, zero value otherwise.

### GetDocusignEnvelopeIdsOk

`func (o *OfferInfo) GetDocusignEnvelopeIdsOk() (*map[string]string, bool)`

GetDocusignEnvelopeIdsOk returns a tuple with the DocusignEnvelopeIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDocusignEnvelopeIds

`func (o *OfferInfo) SetDocusignEnvelopeIds(v map[string]string)`

SetDocusignEnvelopeIds sets DocusignEnvelopeIds field to given value.

### HasDocusignEnvelopeIds

`func (o *OfferInfo) HasDocusignEnvelopeIds() bool`

HasDocusignEnvelopeIds returns a boolean if a field has been set.

### GetEulaMergeOrder

`func (o *OfferInfo) GetEulaMergeOrder() []int32`

GetEulaMergeOrder returns the EulaMergeOrder field if non-nil, zero value otherwise.

### GetEulaMergeOrderOk

`func (o *OfferInfo) GetEulaMergeOrderOk() (*[]int32, bool)`

GetEulaMergeOrderOk returns a tuple with the EulaMergeOrder field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEulaMergeOrder

`func (o *OfferInfo) SetEulaMergeOrder(v []int32)`

SetEulaMergeOrder sets EulaMergeOrder field to given value.

### HasEulaMergeOrder

`func (o *OfferInfo) HasEulaMergeOrder() bool`

HasEulaMergeOrder returns a boolean if a field has been set.

### GetEulaType

`func (o *OfferInfo) GetEulaType() EulaType`

GetEulaType returns the EulaType field if non-nil, zero value otherwise.

### GetEulaTypeOk

`func (o *OfferInfo) GetEulaTypeOk() (*EulaType, bool)`

GetEulaTypeOk returns a tuple with the EulaType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEulaType

`func (o *OfferInfo) SetEulaType(v EulaType)`

SetEulaType sets EulaType field to given value.

### HasEulaType

`func (o *OfferInfo) HasEulaType() bool`

HasEulaType returns a boolean if a field has been set.

### GetEulaUrl

`func (o *OfferInfo) GetEulaUrl() string`

GetEulaUrl returns the EulaUrl field if non-nil, zero value otherwise.

### GetEulaUrlOk

`func (o *OfferInfo) GetEulaUrlOk() (*string, bool)`

GetEulaUrlOk returns a tuple with the EulaUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEulaUrl

`func (o *OfferInfo) SetEulaUrl(v string)`

SetEulaUrl sets EulaUrl field to given value.

### HasEulaUrl

`func (o *OfferInfo) HasEulaUrl() bool`

HasEulaUrl returns a boolean if a field has been set.

### GetGcpCotermAlignment

`func (o *OfferInfo) GetGcpCotermAlignment() StructsGcpMarketplaceCotermAlignment`

GetGcpCotermAlignment returns the GcpCotermAlignment field if non-nil, zero value otherwise.

### GetGcpCotermAlignmentOk

`func (o *OfferInfo) GetGcpCotermAlignmentOk() (*StructsGcpMarketplaceCotermAlignment, bool)`

GetGcpCotermAlignmentOk returns a tuple with the GcpCotermAlignment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpCotermAlignment

`func (o *OfferInfo) SetGcpCotermAlignment(v StructsGcpMarketplaceCotermAlignment)`

SetGcpCotermAlignment sets GcpCotermAlignment field to given value.

### HasGcpCotermAlignment

`func (o *OfferInfo) HasGcpCotermAlignment() bool`

HasGcpCotermAlignment returns a boolean if a field has been set.

### GetGcpCustomerInfo

`func (o *OfferInfo) GetGcpCustomerInfo() GcpMarketplacePrivateOfferCustomerInfo`

GetGcpCustomerInfo returns the GcpCustomerInfo field if non-nil, zero value otherwise.

### GetGcpCustomerInfoOk

`func (o *OfferInfo) GetGcpCustomerInfoOk() (*GcpMarketplacePrivateOfferCustomerInfo, bool)`

GetGcpCustomerInfoOk returns a tuple with the GcpCustomerInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpCustomerInfo

`func (o *OfferInfo) SetGcpCustomerInfo(v GcpMarketplacePrivateOfferCustomerInfo)`

SetGcpCustomerInfo sets GcpCustomerInfo field to given value.

### HasGcpCustomerInfo

`func (o *OfferInfo) HasGcpCustomerInfo() bool`

HasGcpCustomerInfo returns a boolean if a field has been set.

### GetGcpDuration

`func (o *OfferInfo) GetGcpDuration() int32`

GetGcpDuration returns the GcpDuration field if non-nil, zero value otherwise.

### GetGcpDurationOk

`func (o *OfferInfo) GetGcpDurationOk() (*int32, bool)`

GetGcpDurationOk returns a tuple with the GcpDuration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpDuration

`func (o *OfferInfo) SetGcpDuration(v int32)`

SetGcpDuration sets GcpDuration field to given value.

### HasGcpDuration

`func (o *OfferInfo) HasGcpDuration() bool`

HasGcpDuration returns a boolean if a field has been set.

### GetGcpFeatures

`func (o *OfferInfo) GetGcpFeatures() []GcpMarketplaceProductFeatureValue`

GetGcpFeatures returns the GcpFeatures field if non-nil, zero value otherwise.

### GetGcpFeaturesOk

`func (o *OfferInfo) GetGcpFeaturesOk() (*[]GcpMarketplaceProductFeatureValue, bool)`

GetGcpFeaturesOk returns a tuple with the GcpFeatures field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpFeatures

`func (o *OfferInfo) SetGcpFeatures(v []GcpMarketplaceProductFeatureValue)`

SetGcpFeatures sets GcpFeatures field to given value.

### HasGcpFeatures

`func (o *OfferInfo) HasGcpFeatures() bool`

HasGcpFeatures returns a boolean if a field has been set.

### GetGcpMaxRenewalTimes

`func (o *OfferInfo) GetGcpMaxRenewalTimes() int32`

GetGcpMaxRenewalTimes returns the GcpMaxRenewalTimes field if non-nil, zero value otherwise.

### GetGcpMaxRenewalTimesOk

`func (o *OfferInfo) GetGcpMaxRenewalTimesOk() (*int32, bool)`

GetGcpMaxRenewalTimesOk returns a tuple with the GcpMaxRenewalTimes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpMaxRenewalTimes

`func (o *OfferInfo) SetGcpMaxRenewalTimes(v int32)`

SetGcpMaxRenewalTimes sets GcpMaxRenewalTimes field to given value.

### HasGcpMaxRenewalTimes

`func (o *OfferInfo) HasGcpMaxRenewalTimes() bool`

HasGcpMaxRenewalTimes returns a boolean if a field has been set.

### GetGcpMetrics

`func (o *OfferInfo) GetGcpMetrics() []GcpMarketplaceProductMeteringMetric`

GetGcpMetrics returns the GcpMetrics field if non-nil, zero value otherwise.

### GetGcpMetricsOk

`func (o *OfferInfo) GetGcpMetricsOk() (*[]GcpMarketplaceProductMeteringMetric, bool)`

GetGcpMetricsOk returns a tuple with the GcpMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpMetrics

`func (o *OfferInfo) SetGcpMetrics(v []GcpMarketplaceProductMeteringMetric)`

SetGcpMetrics sets GcpMetrics field to given value.

### HasGcpMetrics

`func (o *OfferInfo) HasGcpMetrics() bool`

HasGcpMetrics returns a boolean if a field has been set.

### GetGcpOfferDataSource

`func (o *OfferInfo) GetGcpOfferDataSource() StructsGcpOfferDataSource`

GetGcpOfferDataSource returns the GcpOfferDataSource field if non-nil, zero value otherwise.

### GetGcpOfferDataSourceOk

`func (o *OfferInfo) GetGcpOfferDataSourceOk() (*StructsGcpOfferDataSource, bool)`

GetGcpOfferDataSourceOk returns a tuple with the GcpOfferDataSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpOfferDataSource

`func (o *OfferInfo) SetGcpOfferDataSource(v StructsGcpOfferDataSource)`

SetGcpOfferDataSource sets GcpOfferDataSource field to given value.

### HasGcpOfferDataSource

`func (o *OfferInfo) HasGcpOfferDataSource() bool`

HasGcpOfferDataSource returns a boolean if a field has been set.

### GetGcpOfferDealType

`func (o *OfferInfo) GetGcpOfferDealType() GcpMarketplaceOfferDealType`

GetGcpOfferDealType returns the GcpOfferDealType field if non-nil, zero value otherwise.

### GetGcpOfferDealTypeOk

`func (o *OfferInfo) GetGcpOfferDealTypeOk() (*GcpMarketplaceOfferDealType, bool)`

GetGcpOfferDealTypeOk returns a tuple with the GcpOfferDealType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpOfferDealType

`func (o *OfferInfo) SetGcpOfferDealType(v GcpMarketplaceOfferDealType)`

SetGcpOfferDealType sets GcpOfferDealType field to given value.

### HasGcpOfferDealType

`func (o *OfferInfo) HasGcpOfferDealType() bool`

HasGcpOfferDealType returns a boolean if a field has been set.

### GetGcpOfferEndTimeExclusive

`func (o *OfferInfo) GetGcpOfferEndTimeExclusive() time.Time`

GetGcpOfferEndTimeExclusive returns the GcpOfferEndTimeExclusive field if non-nil, zero value otherwise.

### GetGcpOfferEndTimeExclusiveOk

`func (o *OfferInfo) GetGcpOfferEndTimeExclusiveOk() (*time.Time, bool)`

GetGcpOfferEndTimeExclusiveOk returns a tuple with the GcpOfferEndTimeExclusive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpOfferEndTimeExclusive

`func (o *OfferInfo) SetGcpOfferEndTimeExclusive(v time.Time)`

SetGcpOfferEndTimeExclusive sets GcpOfferEndTimeExclusive field to given value.

### HasGcpOfferEndTimeExclusive

`func (o *OfferInfo) HasGcpOfferEndTimeExclusive() bool`

HasGcpOfferEndTimeExclusive returns a boolean if a field has been set.

### GetGcpPaymentRecurrence

`func (o *OfferInfo) GetGcpPaymentRecurrence() StructsGcpMarketplacePaymentRecurrence`

GetGcpPaymentRecurrence returns the GcpPaymentRecurrence field if non-nil, zero value otherwise.

### GetGcpPaymentRecurrenceOk

`func (o *OfferInfo) GetGcpPaymentRecurrenceOk() (*StructsGcpMarketplacePaymentRecurrence, bool)`

GetGcpPaymentRecurrenceOk returns a tuple with the GcpPaymentRecurrence field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpPaymentRecurrence

`func (o *OfferInfo) SetGcpPaymentRecurrence(v StructsGcpMarketplacePaymentRecurrence)`

SetGcpPaymentRecurrence sets GcpPaymentRecurrence field to given value.

### HasGcpPaymentRecurrence

`func (o *OfferInfo) HasGcpPaymentRecurrence() bool`

HasGcpPaymentRecurrence returns a boolean if a field has been set.

### GetGcpPaymentSchedule

`func (o *OfferInfo) GetGcpPaymentSchedule() PaymentScheduleType`

GetGcpPaymentSchedule returns the GcpPaymentSchedule field if non-nil, zero value otherwise.

### GetGcpPaymentScheduleOk

`func (o *OfferInfo) GetGcpPaymentScheduleOk() (*PaymentScheduleType, bool)`

GetGcpPaymentScheduleOk returns a tuple with the GcpPaymentSchedule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpPaymentSchedule

`func (o *OfferInfo) SetGcpPaymentSchedule(v PaymentScheduleType)`

SetGcpPaymentSchedule sets GcpPaymentSchedule field to given value.

### HasGcpPaymentSchedule

`func (o *OfferInfo) HasGcpPaymentSchedule() bool`

HasGcpPaymentSchedule returns a boolean if a field has been set.

### GetGcpPlans

`func (o *OfferInfo) GetGcpPlans() []GcpMarketplaceProductPurchaseOptionSpec`

GetGcpPlans returns the GcpPlans field if non-nil, zero value otherwise.

### GetGcpPlansOk

`func (o *OfferInfo) GetGcpPlansOk() (*[]GcpMarketplaceProductPurchaseOptionSpec, bool)`

GetGcpPlansOk returns a tuple with the GcpPlans field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpPlans

`func (o *OfferInfo) SetGcpPlans(v []GcpMarketplaceProductPurchaseOptionSpec)`

SetGcpPlans sets GcpPlans field to given value.

### HasGcpPlans

`func (o *OfferInfo) HasGcpPlans() bool`

HasGcpPlans returns a boolean if a field has been set.

### GetGcpPrivateOffer

`func (o *OfferInfo) GetGcpPrivateOffer() GcpMarketplacePrivateOffer`

GetGcpPrivateOffer returns the GcpPrivateOffer field if non-nil, zero value otherwise.

### GetGcpPrivateOfferOk

`func (o *OfferInfo) GetGcpPrivateOfferOk() (*GcpMarketplacePrivateOffer, bool)`

GetGcpPrivateOfferOk returns a tuple with the GcpPrivateOffer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpPrivateOffer

`func (o *OfferInfo) SetGcpPrivateOffer(v GcpMarketplacePrivateOffer)`

SetGcpPrivateOffer sets GcpPrivateOffer field to given value.

### HasGcpPrivateOffer

`func (o *OfferInfo) HasGcpPrivateOffer() bool`

HasGcpPrivateOffer returns a boolean if a field has been set.

### GetGcpProviderInfo

`func (o *OfferInfo) GetGcpProviderInfo() GcpMarketplacePrivateOfferProviderInfo`

GetGcpProviderInfo returns the GcpProviderInfo field if non-nil, zero value otherwise.

### GetGcpProviderInfoOk

`func (o *OfferInfo) GetGcpProviderInfoOk() (*GcpMarketplacePrivateOfferProviderInfo, bool)`

GetGcpProviderInfoOk returns a tuple with the GcpProviderInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpProviderInfo

`func (o *OfferInfo) SetGcpProviderInfo(v GcpMarketplacePrivateOfferProviderInfo)`

SetGcpProviderInfo sets GcpProviderInfo field to given value.

### HasGcpProviderInfo

`func (o *OfferInfo) HasGcpProviderInfo() bool`

HasGcpProviderInfo returns a boolean if a field has been set.

### GetGcpProviderInternalNote

`func (o *OfferInfo) GetGcpProviderInternalNote() string`

GetGcpProviderInternalNote returns the GcpProviderInternalNote field if non-nil, zero value otherwise.

### GetGcpProviderInternalNoteOk

`func (o *OfferInfo) GetGcpProviderInternalNoteOk() (*string, bool)`

GetGcpProviderInternalNoteOk returns a tuple with the GcpProviderInternalNote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpProviderInternalNote

`func (o *OfferInfo) SetGcpProviderInternalNote(v string)`

SetGcpProviderInternalNote sets GcpProviderInternalNote field to given value.

### HasGcpProviderInternalNote

`func (o *OfferInfo) HasGcpProviderInternalNote() bool`

HasGcpProviderInternalNote returns a boolean if a field has been set.

### GetGcpProviderPublicNote

`func (o *OfferInfo) GetGcpProviderPublicNote() string`

GetGcpProviderPublicNote returns the GcpProviderPublicNote field if non-nil, zero value otherwise.

### GetGcpProviderPublicNoteOk

`func (o *OfferInfo) GetGcpProviderPublicNoteOk() (*string, bool)`

GetGcpProviderPublicNoteOk returns a tuple with the GcpProviderPublicNote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpProviderPublicNote

`func (o *OfferInfo) SetGcpProviderPublicNote(v string)`

SetGcpProviderPublicNote sets GcpProviderPublicNote field to given value.

### HasGcpProviderPublicNote

`func (o *OfferInfo) HasGcpProviderPublicNote() bool`

HasGcpProviderPublicNote returns a boolean if a field has been set.

### GetGcpResellerPrivateOfferPlan

`func (o *OfferInfo) GetGcpResellerPrivateOfferPlan() GcpMarketplaceResellerPrivateOfferPlan`

GetGcpResellerPrivateOfferPlan returns the GcpResellerPrivateOfferPlan field if non-nil, zero value otherwise.

### GetGcpResellerPrivateOfferPlanOk

`func (o *OfferInfo) GetGcpResellerPrivateOfferPlanOk() (*GcpMarketplaceResellerPrivateOfferPlan, bool)`

GetGcpResellerPrivateOfferPlanOk returns a tuple with the GcpResellerPrivateOfferPlan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpResellerPrivateOfferPlan

`func (o *OfferInfo) SetGcpResellerPrivateOfferPlan(v GcpMarketplaceResellerPrivateOfferPlan)`

SetGcpResellerPrivateOfferPlan sets GcpResellerPrivateOfferPlan field to given value.

### HasGcpResellerPrivateOfferPlan

`func (o *OfferInfo) HasGcpResellerPrivateOfferPlan() bool`

HasGcpResellerPrivateOfferPlan returns a boolean if a field has been set.

### GetGcpSkuDiscounts

`func (o *OfferInfo) GetGcpSkuDiscounts() []GcpOfferSkuDiscount`

GetGcpSkuDiscounts returns the GcpSkuDiscounts field if non-nil, zero value otherwise.

### GetGcpSkuDiscountsOk

`func (o *OfferInfo) GetGcpSkuDiscountsOk() (*[]GcpOfferSkuDiscount, bool)`

GetGcpSkuDiscountsOk returns a tuple with the GcpSkuDiscounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpSkuDiscounts

`func (o *OfferInfo) SetGcpSkuDiscounts(v []GcpOfferSkuDiscount)`

SetGcpSkuDiscounts sets GcpSkuDiscounts field to given value.

### HasGcpSkuDiscounts

`func (o *OfferInfo) HasGcpSkuDiscounts() bool`

HasGcpSkuDiscounts returns a boolean if a field has been set.

### GetGcpSowAgreementDocument

`func (o *OfferInfo) GetGcpSowAgreementDocument() GcpAgreementDocument`

GetGcpSowAgreementDocument returns the GcpSowAgreementDocument field if non-nil, zero value otherwise.

### GetGcpSowAgreementDocumentOk

`func (o *OfferInfo) GetGcpSowAgreementDocumentOk() (*GcpAgreementDocument, bool)`

GetGcpSowAgreementDocumentOk returns a tuple with the GcpSowAgreementDocument field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpSowAgreementDocument

`func (o *OfferInfo) SetGcpSowAgreementDocument(v GcpAgreementDocument)`

SetGcpSowAgreementDocument sets GcpSowAgreementDocument field to given value.

### HasGcpSowAgreementDocument

`func (o *OfferInfo) HasGcpSowAgreementDocument() bool`

HasGcpSowAgreementDocument returns a boolean if a field has been set.

### GetGcpUsagePlanPriceModel

`func (o *OfferInfo) GetGcpUsagePlanPriceModel() GcpMarketplaceUsagePlanPriceModel`

GetGcpUsagePlanPriceModel returns the GcpUsagePlanPriceModel field if non-nil, zero value otherwise.

### GetGcpUsagePlanPriceModelOk

`func (o *OfferInfo) GetGcpUsagePlanPriceModelOk() (*GcpMarketplaceUsagePlanPriceModel, bool)`

GetGcpUsagePlanPriceModelOk returns a tuple with the GcpUsagePlanPriceModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpUsagePlanPriceModel

`func (o *OfferInfo) SetGcpUsagePlanPriceModel(v GcpMarketplaceUsagePlanPriceModel)`

SetGcpUsagePlanPriceModel sets GcpUsagePlanPriceModel field to given value.

### HasGcpUsagePlanPriceModel

`func (o *OfferInfo) HasGcpUsagePlanPriceModel() bool`

HasGcpUsagePlanPriceModel returns a boolean if a field has been set.

### GetGracePeriodInDays

`func (o *OfferInfo) GetGracePeriodInDays() int32`

GetGracePeriodInDays returns the GracePeriodInDays field if non-nil, zero value otherwise.

### GetGracePeriodInDaysOk

`func (o *OfferInfo) GetGracePeriodInDaysOk() (*int32, bool)`

GetGracePeriodInDaysOk returns a tuple with the GracePeriodInDays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGracePeriodInDays

`func (o *OfferInfo) SetGracePeriodInDays(v int32)`

SetGracePeriodInDays sets GracePeriodInDays field to given value.

### HasGracePeriodInDays

`func (o *OfferInfo) HasGracePeriodInDays() bool`

HasGracePeriodInDays returns a boolean if a field has been set.

### GetIsMeteringOverageCommit

`func (o *OfferInfo) GetIsMeteringOverageCommit() bool`

GetIsMeteringOverageCommit returns the IsMeteringOverageCommit field if non-nil, zero value otherwise.

### GetIsMeteringOverageCommitOk

`func (o *OfferInfo) GetIsMeteringOverageCommitOk() (*bool, bool)`

GetIsMeteringOverageCommitOk returns a tuple with the IsMeteringOverageCommit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsMeteringOverageCommit

`func (o *OfferInfo) SetIsMeteringOverageCommit(v bool)`

SetIsMeteringOverageCommit sets IsMeteringOverageCommit field to given value.

### HasIsMeteringOverageCommit

`func (o *OfferInfo) HasIsMeteringOverageCommit() bool`

HasIsMeteringOverageCommit returns a boolean if a field has been set.

### GetNetTermsInDays

`func (o *OfferInfo) GetNetTermsInDays() int32`

GetNetTermsInDays returns the NetTermsInDays field if non-nil, zero value otherwise.

### GetNetTermsInDaysOk

`func (o *OfferInfo) GetNetTermsInDaysOk() (*int32, bool)`

GetNetTermsInDaysOk returns a tuple with the NetTermsInDays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetTermsInDays

`func (o *OfferInfo) SetNetTermsInDays(v int32)`

SetNetTermsInDays sets NetTermsInDays field to given value.

### HasNetTermsInDays

`func (o *OfferInfo) HasNetTermsInDays() bool`

HasNetTermsInDays returns a boolean if a field has been set.

### GetOracleOffer

`func (o *OfferInfo) GetOracleOffer() OracleMarketplaceOffer`

GetOracleOffer returns the OracleOffer field if non-nil, zero value otherwise.

### GetOracleOfferOk

`func (o *OfferInfo) GetOracleOfferOk() (*OracleMarketplaceOffer, bool)`

GetOracleOfferOk returns a tuple with the OracleOffer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOracleOffer

`func (o *OfferInfo) SetOracleOffer(v OracleMarketplaceOffer)`

SetOracleOffer sets OracleOffer field to given value.

### HasOracleOffer

`func (o *OfferInfo) HasOracleOffer() bool`

HasOracleOffer returns a boolean if a field has been set.

### GetPaymentInstallments

`func (o *OfferInfo) GetPaymentInstallments() []PaymentInstallment`

GetPaymentInstallments returns the PaymentInstallments field if non-nil, zero value otherwise.

### GetPaymentInstallmentsOk

`func (o *OfferInfo) GetPaymentInstallmentsOk() (*[]PaymentInstallment, bool)`

GetPaymentInstallmentsOk returns a tuple with the PaymentInstallments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentInstallments

`func (o *OfferInfo) SetPaymentInstallments(v []PaymentInstallment)`

SetPaymentInstallments sets PaymentInstallments field to given value.

### HasPaymentInstallments

`func (o *OfferInfo) HasPaymentInstallments() bool`

HasPaymentInstallments returns a boolean if a field has been set.

### GetPaymentSchedule

`func (o *OfferInfo) GetPaymentSchedule() PaymentScheduleType`

GetPaymentSchedule returns the PaymentSchedule field if non-nil, zero value otherwise.

### GetPaymentScheduleOk

`func (o *OfferInfo) GetPaymentScheduleOk() (*PaymentScheduleType, bool)`

GetPaymentScheduleOk returns a tuple with the PaymentSchedule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentSchedule

`func (o *OfferInfo) SetPaymentSchedule(v PaymentScheduleType)`

SetPaymentSchedule sets PaymentSchedule field to given value.

### HasPaymentSchedule

`func (o *OfferInfo) HasPaymentSchedule() bool`

HasPaymentSchedule returns a boolean if a field has been set.

### GetPdfURL

`func (o *OfferInfo) GetPdfURL() string`

GetPdfURL returns the PdfURL field if non-nil, zero value otherwise.

### GetPdfURLOk

`func (o *OfferInfo) GetPdfURLOk() (*string, bool)`

GetPdfURLOk returns a tuple with the PdfURL field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPdfURL

`func (o *OfferInfo) SetPdfURL(v string)`

SetPdfURL sets PdfURL field to given value.

### HasPdfURL

`func (o *OfferInfo) HasPdfURL() bool`

HasPdfURL returns a boolean if a field has been set.

### GetPrivateOfferUrl

`func (o *OfferInfo) GetPrivateOfferUrl() string`

GetPrivateOfferUrl returns the PrivateOfferUrl field if non-nil, zero value otherwise.

### GetPrivateOfferUrlOk

`func (o *OfferInfo) GetPrivateOfferUrlOk() (*string, bool)`

GetPrivateOfferUrlOk returns a tuple with the PrivateOfferUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivateOfferUrl

`func (o *OfferInfo) SetPrivateOfferUrl(v string)`

SetPrivateOfferUrl sets PrivateOfferUrl field to given value.

### HasPrivateOfferUrl

`func (o *OfferInfo) HasPrivateOfferUrl() bool`

HasPrivateOfferUrl returns a boolean if a field has been set.

### GetProratedBilling

`func (o *OfferInfo) GetProratedBilling() bool`

GetProratedBilling returns the ProratedBilling field if non-nil, zero value otherwise.

### GetProratedBillingOk

`func (o *OfferInfo) GetProratedBillingOk() (*bool, bool)`

GetProratedBillingOk returns a tuple with the ProratedBilling field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProratedBilling

`func (o *OfferInfo) SetProratedBilling(v bool)`

SetProratedBilling sets ProratedBilling field to given value.

### HasProratedBilling

`func (o *OfferInfo) HasProratedBilling() bool`

HasProratedBilling returns a boolean if a field has been set.

### GetRefundCancellationPolicy

`func (o *OfferInfo) GetRefundCancellationPolicy() string`

GetRefundCancellationPolicy returns the RefundCancellationPolicy field if non-nil, zero value otherwise.

### GetRefundCancellationPolicyOk

`func (o *OfferInfo) GetRefundCancellationPolicyOk() (*string, bool)`

GetRefundCancellationPolicyOk returns a tuple with the RefundCancellationPolicy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefundCancellationPolicy

`func (o *OfferInfo) SetRefundCancellationPolicy(v string)`

SetRefundCancellationPolicy sets RefundCancellationPolicy field to given value.

### HasRefundCancellationPolicy

`func (o *OfferInfo) HasRefundCancellationPolicy() bool`

HasRefundCancellationPolicy returns a boolean if a field has been set.

### GetResellerAttachEulaType

`func (o *OfferInfo) GetResellerAttachEulaType() EulaType`

GetResellerAttachEulaType returns the ResellerAttachEulaType field if non-nil, zero value otherwise.

### GetResellerAttachEulaTypeOk

`func (o *OfferInfo) GetResellerAttachEulaTypeOk() (*EulaType, bool)`

GetResellerAttachEulaTypeOk returns a tuple with the ResellerAttachEulaType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResellerAttachEulaType

`func (o *OfferInfo) SetResellerAttachEulaType(v EulaType)`

SetResellerAttachEulaType sets ResellerAttachEulaType field to given value.

### HasResellerAttachEulaType

`func (o *OfferInfo) HasResellerAttachEulaType() bool`

HasResellerAttachEulaType returns a boolean if a field has been set.

### GetResellerEulaType

`func (o *OfferInfo) GetResellerEulaType() EulaType`

GetResellerEulaType returns the ResellerEulaType field if non-nil, zero value otherwise.

### GetResellerEulaTypeOk

`func (o *OfferInfo) GetResellerEulaTypeOk() (*EulaType, bool)`

GetResellerEulaTypeOk returns a tuple with the ResellerEulaType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResellerEulaType

`func (o *OfferInfo) SetResellerEulaType(v EulaType)`

SetResellerEulaType sets ResellerEulaType field to given value.

### HasResellerEulaType

`func (o *OfferInfo) HasResellerEulaType() bool`

HasResellerEulaType returns a boolean if a field has been set.

### GetResellerEulaUrl

`func (o *OfferInfo) GetResellerEulaUrl() string`

GetResellerEulaUrl returns the ResellerEulaUrl field if non-nil, zero value otherwise.

### GetResellerEulaUrlOk

`func (o *OfferInfo) GetResellerEulaUrlOk() (*string, bool)`

GetResellerEulaUrlOk returns a tuple with the ResellerEulaUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResellerEulaUrl

`func (o *OfferInfo) SetResellerEulaUrl(v string)`

SetResellerEulaUrl sets ResellerEulaUrl field to given value.

### HasResellerEulaUrl

`func (o *OfferInfo) HasResellerEulaUrl() bool`

HasResellerEulaUrl returns a boolean if a field has been set.

### GetSellerNotes

`func (o *OfferInfo) GetSellerNotes() string`

GetSellerNotes returns the SellerNotes field if non-nil, zero value otherwise.

### GetSellerNotesOk

`func (o *OfferInfo) GetSellerNotesOk() (*string, bool)`

GetSellerNotesOk returns a tuple with the SellerNotes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSellerNotes

`func (o *OfferInfo) SetSellerNotes(v string)`

SetSellerNotes sets SellerNotes field to given value.

### HasSellerNotes

`func (o *OfferInfo) HasSellerNotes() bool`

HasSellerNotes returns a boolean if a field has been set.

### GetSnowflakeOffer

`func (o *OfferInfo) GetSnowflakeOffer() SnowflakeMarketplaceOffer`

GetSnowflakeOffer returns the SnowflakeOffer field if non-nil, zero value otherwise.

### GetSnowflakeOfferOk

`func (o *OfferInfo) GetSnowflakeOfferOk() (*SnowflakeMarketplaceOffer, bool)`

GetSnowflakeOfferOk returns a tuple with the SnowflakeOffer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSnowflakeOffer

`func (o *OfferInfo) SetSnowflakeOffer(v SnowflakeMarketplaceOffer)`

SetSnowflakeOffer sets SnowflakeOffer field to given value.

### HasSnowflakeOffer

`func (o *OfferInfo) HasSnowflakeOffer() bool`

HasSnowflakeOffer returns a boolean if a field has been set.

### GetStartTime

`func (o *OfferInfo) GetStartTime() time.Time`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *OfferInfo) GetStartTimeOk() (*time.Time, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *OfferInfo) SetStartTime(v time.Time)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *OfferInfo) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.

### GetTaxIds

`func (o *OfferInfo) GetTaxIds() []string`

GetTaxIds returns the TaxIds field if non-nil, zero value otherwise.

### GetTaxIdsOk

`func (o *OfferInfo) GetTaxIdsOk() (*[]string, bool)`

GetTaxIdsOk returns a tuple with the TaxIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaxIds

`func (o *OfferInfo) SetTaxIds(v []string)`

SetTaxIds sets TaxIds field to given value.

### HasTaxIds

`func (o *OfferInfo) HasTaxIds() bool`

HasTaxIds returns a boolean if a field has been set.

### GetTrialConfig

`func (o *OfferInfo) GetTrialConfig() TrialConfig`

GetTrialConfig returns the TrialConfig field if non-nil, zero value otherwise.

### GetTrialConfigOk

`func (o *OfferInfo) GetTrialConfigOk() (*TrialConfig, bool)`

GetTrialConfigOk returns a tuple with the TrialConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrialConfig

`func (o *OfferInfo) SetTrialConfig(v TrialConfig)`

SetTrialConfig sets TrialConfig field to given value.

### HasTrialConfig

`func (o *OfferInfo) HasTrialConfig() bool`

HasTrialConfig returns a boolean if a field has been set.

### GetUsageBillingIntervalInMonths

`func (o *OfferInfo) GetUsageBillingIntervalInMonths() int32`

GetUsageBillingIntervalInMonths returns the UsageBillingIntervalInMonths field if non-nil, zero value otherwise.

### GetUsageBillingIntervalInMonthsOk

`func (o *OfferInfo) GetUsageBillingIntervalInMonthsOk() (*int32, bool)`

GetUsageBillingIntervalInMonthsOk returns a tuple with the UsageBillingIntervalInMonths field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageBillingIntervalInMonths

`func (o *OfferInfo) SetUsageBillingIntervalInMonths(v int32)`

SetUsageBillingIntervalInMonths sets UsageBillingIntervalInMonths field to given value.

### HasUsageBillingIntervalInMonths

`func (o *OfferInfo) HasUsageBillingIntervalInMonths() bool`

HasUsageBillingIntervalInMonths returns a boolean if a field has been set.

### GetVisibility

`func (o *OfferInfo) GetVisibility() string`

GetVisibility returns the Visibility field if non-nil, zero value otherwise.

### GetVisibilityOk

`func (o *OfferInfo) GetVisibilityOk() (*string, bool)`

GetVisibilityOk returns a tuple with the Visibility field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisibility

`func (o *OfferInfo) SetVisibility(v string)`

SetVisibility sets Visibility field to given value.

### HasVisibility

`func (o *OfferInfo) HasVisibility() bool`

HasVisibility returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


