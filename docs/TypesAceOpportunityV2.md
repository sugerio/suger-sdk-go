# TypesAceOpportunityV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AWSLifeCycle** | Pointer to [**GithubComSugerioMarketplaceServicePkgIntegrationAceTypesLifeCycle**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesLifeCycle.md) | AWSLifeCycle tracks the lifecycle of the AWS opportunity, including stages such as qualification, validation, and closure. This field helps partners understand the current status and progression of the opportunity. | [optional] 
**AWSOpportunityTeam** | Pointer to [**[]GithubComSugerioMarketplaceServicePkgIntegrationAceTypesContact**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesContact.md) | AWSOpportunityTeam details the AWS opportunity team, including members involved. This information helps partners know who from AWS is engaged and what their role is. | [optional] 
**Arn** | Pointer to **string** | Arn, The Amazon Resource Name (ARN) that uniquely identifies the opportunity. Type: String Pattern: ^arn:.*$ | [optional] 
**Catalog** | Pointer to **string** | Specifies the catalog associated with the request. This field takes a string value from a predefined list: AWS or Sandbox. The catalog determines which environment the opportunity is created in. Use AWS to create opportunities in the AWS catalog, and Sandbox to test in a secure and isolated environment. Type: String Pattern: ^[a-zA-Z]+$ Required: Yes | [optional] 
**CosellMotion** | Pointer to **string** | CosellMotion classifies how AWS is engaging with this opportunity. Operational classification produced by AWS&#39;s routing model — not an analytical insight. Populated asynchronously after submission; empty string until classified. Values are extensible — new motions may be added without notice. Type: String Known Values: AWS Field-engaged | Agent-engaged | Partner-led | [optional] 
**CreatedDate** | Pointer to **string** | DateTime when the Opportunity was last created. | [optional] 
**Customer** | Pointer to [**GithubComSugerioMarketplaceServicePkgIntegrationAceTypesCustomer**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesCustomer.md) | Specifies customer details associated with the Opportunity. | [optional] 
**Id** | Pointer to **string** | ID Read-only, system generated Opportunity unique identifier. Type: String Pattern: ^O[0-9]{1,19}$ | [optional] 
**Insights** | Pointer to [**TypesInsights**](TypesInsights.md) | Insights provides insights into the AWS Opportunity, including engagement score and recommended actions that AWS suggests for the partner. | [optional] 
**InvolvementType** | Pointer to **string** | InvolvementType specifies the type of involvement AWS has in the opportunity, such as direct cosell or advisory support. This field helps partners understand the role AWS plays in advancing the opportunity. Type: String Valid Values: For Visibility Only | Co-Sell | [optional] 
**InvolvementTypeChangeReason** | Pointer to **string** | InvolvementTypeChangeReason provides a reason for any changes in the involvement type of AWS in the opportunity. This field is used to track why the level of AWS engagement has changed from For Visibility Only to Co-sell offering transparency into the partnership dynamics. Type: String Valid Values: Expansion Opportunity |               Change in Deal Information |               Customer Requested |               Technical Complexity |               Risk Mitigation | [optional] 
**LastModifiedDate** | Pointer to **string** | DateTime when the opportunity was last modified. | [optional] 
**LifeCycle** | Pointer to [**GithubComSugerioMarketplaceServicePkgIntegrationAceTypesLifeCycle**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesLifeCycle.md) | An object that contains lifecycle details for the Opportunity. | [optional] 
**Marketing** | Pointer to [**GithubComSugerioMarketplaceServicePkgIntegrationAceTypesMarketing**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesMarketing.md) | This object contains marketing details and is optional for an opportunity. | [optional] 
**NationalSecurity** | Pointer to **string** | Indicates whether the Opportunity pertains to a national security project. This field must be set to true only when the customer&#39;s industry is Government. Additional privacy and security measures apply during the review and management process for opportunities marked as NationalSecurity. Type: String Valid Values: Yes | No Required: No | [optional] 
**OpportunityTeam** | Pointer to [**[]GithubComSugerioMarketplaceServicePkgIntegrationAceTypesContact**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesContact.md) | Represents the internal team handling the opportunity. Specify the members involved in collaborating on this opportunity within the partner&#39;s organization. Type: Array of Contact objects Array Members: Minimum number of 0 items. Maximum number of 1 item. Required: No | [optional] 
**OpportunityType** | Pointer to **string** | Specifies the opportunity type as a renewal, new, or expansion. Opportunity types:  New opportunity: Represents a new business opportunity with a potential customer                   that&#39;s not previously engaged with your solutions or services.  Renewal opportunity: Represents an opportunity to renew an existing contract or subscription with                       a current customer, ensuring continuity of service.  Expansion opportunity: Represents an opportunity to expand the scope of an existing contract or subscription,                         either by adding new services or increasing the volume of existing services for a current customer. Type: String Valid Values: Net New Business | Flat Renewal | Expansion Required: No | [optional] 
**Origin** | Pointer to **string** | Specifies the origin of the opportunity, indicating if it was sourced from AWS or the partner. For all opportunities created with Catalog: AWS, this field must only be Partner Referral. However, when using Catalog: Sandbox, you can set this field to AWS Referral to simulate AWS referral creation. This allows AWS-originated flows testing in the sandbox catalog. Type: String Valid Values: AWS Referral | Partner Referral Required: No | [optional] 
**PartnerOpportunityIdentifier** | Pointer to **string** | Specifies the opportunity&#39;s unique identifier in the partner&#39;s CRM system. This value is essential to track and reconcile because it&#39;s included in the outbound payload sent back to the partner. This field allows partners to link an opportunity to their CRM, to ensure seamless integration and accurate synchronization between the Partner Central API and the partner&#39;s internal systems. Type: String Length Constraints: Minimum length of 0. Maximum length of 64. Required: No | [optional] 
**PrimaryNeedsFromAws** | Pointer to **[]string** | Identifies the type of support the partner needs from AWS. Valid values:  Co-Sell - Architectural Validation: Confirmation from AWS that the partner&#39;s proposed solution architecture is            aligned with AWS best practices and poses minimal architectural risks.  Co-Sell - Business Presentation: Request AWS seller&#39;s participation in a joint customer presentation.  Co-Sell - Competitive Information: Access to AWS competitive resources and support for the partner&#39;s proposed solution.  Co-Sell - Pricing Assistance: Connect with an AWS seller for support situations where a partner may be receiving            an upfront discount on a service (for example: EDP deals).  Co-Sell - Technical Consultation: Connect with an AWS Solutions Architect to address the partner&#39;s questions            about the proposed solution.  Co-Sell - Total Cost of Ownership Evaluation: Assistance with quoting different cost savings of proposed            solutions on AWS versus on-premises or a traditional hosting environment.  Co-Sell - Deal Support: Request AWS seller&#39;s support to progress the opportunity            (for example: joint customer call, strategic positioning).  Co-Sell - Support for Public Tender / RFx: Opportunity related to the public sector            where the partner needs AWS RFx support.  Do Not Need Support from AWS Sales Rep: Indicates that a partner doesn&#39;t need support from an AWS sales            representative, and the partner solely manages the opportunity. It&#39;s possible to request co-selling            support on these opportunities at any stage during their lifecycle.            Also known as, for-visibility-only (FVO) opportunity. Type: Array of strings Valid Values: Co-Sell - Architectural Validation | Co-Sell - Business Presentation | Co-Sell - Competitive Information | Co-Sell - Pricing Assistance | Co-Sell - Technical Consultation | Co-Sell - Total Cost of Ownership Evaluation | Co-Sell - Deal Support | Co-Sell - Support for Public Tender / RFx Required: No | [optional] 
**Project** | Pointer to [**GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProject**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProject.md) | An object that contains project details for the Opportunity. | [optional] 
**RelatedEntityIdentifiers** | Pointer to [**GithubComSugerioMarketplaceServicePkgIntegrationAceTypesRelatedEntityIdentifiers**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesRelatedEntityIdentifiers.md) | Provides information about the associations of other entities with the opportunity. These entities include identifiers for AWSProducts, Partner Solutions, and AWSMarketplaceOffers. | [optional] 
**SoftwareRevenue** | Pointer to [**GithubComSugerioMarketplaceServicePkgIntegrationAceTypesSoftwareRevenue**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesSoftwareRevenue.md) | Specifies details of a customer&#39;s procurement terms. Required only for partners in eligible programs. | [optional] 
**Visibility** | Pointer to **string** | Visibility defines the visibility level for the AWS Opportunity. Use Full visibility for most cases, while Limited visibility is reserved for special programs or sensitive opportunities. Type: String Valid Values: Full | Limited | [optional] 

## Methods

### NewTypesAceOpportunityV2

`func NewTypesAceOpportunityV2() *TypesAceOpportunityV2`

NewTypesAceOpportunityV2 instantiates a new TypesAceOpportunityV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTypesAceOpportunityV2WithDefaults

`func NewTypesAceOpportunityV2WithDefaults() *TypesAceOpportunityV2`

NewTypesAceOpportunityV2WithDefaults instantiates a new TypesAceOpportunityV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAWSLifeCycle

`func (o *TypesAceOpportunityV2) GetAWSLifeCycle() GithubComSugerioMarketplaceServicePkgIntegrationAceTypesLifeCycle`

GetAWSLifeCycle returns the AWSLifeCycle field if non-nil, zero value otherwise.

### GetAWSLifeCycleOk

`func (o *TypesAceOpportunityV2) GetAWSLifeCycleOk() (*GithubComSugerioMarketplaceServicePkgIntegrationAceTypesLifeCycle, bool)`

GetAWSLifeCycleOk returns a tuple with the AWSLifeCycle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAWSLifeCycle

`func (o *TypesAceOpportunityV2) SetAWSLifeCycle(v GithubComSugerioMarketplaceServicePkgIntegrationAceTypesLifeCycle)`

SetAWSLifeCycle sets AWSLifeCycle field to given value.

### HasAWSLifeCycle

`func (o *TypesAceOpportunityV2) HasAWSLifeCycle() bool`

HasAWSLifeCycle returns a boolean if a field has been set.

### GetAWSOpportunityTeam

`func (o *TypesAceOpportunityV2) GetAWSOpportunityTeam() []GithubComSugerioMarketplaceServicePkgIntegrationAceTypesContact`

GetAWSOpportunityTeam returns the AWSOpportunityTeam field if non-nil, zero value otherwise.

### GetAWSOpportunityTeamOk

`func (o *TypesAceOpportunityV2) GetAWSOpportunityTeamOk() (*[]GithubComSugerioMarketplaceServicePkgIntegrationAceTypesContact, bool)`

GetAWSOpportunityTeamOk returns a tuple with the AWSOpportunityTeam field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAWSOpportunityTeam

`func (o *TypesAceOpportunityV2) SetAWSOpportunityTeam(v []GithubComSugerioMarketplaceServicePkgIntegrationAceTypesContact)`

SetAWSOpportunityTeam sets AWSOpportunityTeam field to given value.

### HasAWSOpportunityTeam

`func (o *TypesAceOpportunityV2) HasAWSOpportunityTeam() bool`

HasAWSOpportunityTeam returns a boolean if a field has been set.

### GetArn

`func (o *TypesAceOpportunityV2) GetArn() string`

GetArn returns the Arn field if non-nil, zero value otherwise.

### GetArnOk

`func (o *TypesAceOpportunityV2) GetArnOk() (*string, bool)`

GetArnOk returns a tuple with the Arn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArn

`func (o *TypesAceOpportunityV2) SetArn(v string)`

SetArn sets Arn field to given value.

### HasArn

`func (o *TypesAceOpportunityV2) HasArn() bool`

HasArn returns a boolean if a field has been set.

### GetCatalog

`func (o *TypesAceOpportunityV2) GetCatalog() string`

GetCatalog returns the Catalog field if non-nil, zero value otherwise.

### GetCatalogOk

`func (o *TypesAceOpportunityV2) GetCatalogOk() (*string, bool)`

GetCatalogOk returns a tuple with the Catalog field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCatalog

`func (o *TypesAceOpportunityV2) SetCatalog(v string)`

SetCatalog sets Catalog field to given value.

### HasCatalog

`func (o *TypesAceOpportunityV2) HasCatalog() bool`

HasCatalog returns a boolean if a field has been set.

### GetCosellMotion

`func (o *TypesAceOpportunityV2) GetCosellMotion() string`

GetCosellMotion returns the CosellMotion field if non-nil, zero value otherwise.

### GetCosellMotionOk

`func (o *TypesAceOpportunityV2) GetCosellMotionOk() (*string, bool)`

GetCosellMotionOk returns a tuple with the CosellMotion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCosellMotion

`func (o *TypesAceOpportunityV2) SetCosellMotion(v string)`

SetCosellMotion sets CosellMotion field to given value.

### HasCosellMotion

`func (o *TypesAceOpportunityV2) HasCosellMotion() bool`

HasCosellMotion returns a boolean if a field has been set.

### GetCreatedDate

`func (o *TypesAceOpportunityV2) GetCreatedDate() string`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *TypesAceOpportunityV2) GetCreatedDateOk() (*string, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *TypesAceOpportunityV2) SetCreatedDate(v string)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *TypesAceOpportunityV2) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.

### GetCustomer

`func (o *TypesAceOpportunityV2) GetCustomer() GithubComSugerioMarketplaceServicePkgIntegrationAceTypesCustomer`

GetCustomer returns the Customer field if non-nil, zero value otherwise.

### GetCustomerOk

`func (o *TypesAceOpportunityV2) GetCustomerOk() (*GithubComSugerioMarketplaceServicePkgIntegrationAceTypesCustomer, bool)`

GetCustomerOk returns a tuple with the Customer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomer

`func (o *TypesAceOpportunityV2) SetCustomer(v GithubComSugerioMarketplaceServicePkgIntegrationAceTypesCustomer)`

SetCustomer sets Customer field to given value.

### HasCustomer

`func (o *TypesAceOpportunityV2) HasCustomer() bool`

HasCustomer returns a boolean if a field has been set.

### GetId

`func (o *TypesAceOpportunityV2) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *TypesAceOpportunityV2) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *TypesAceOpportunityV2) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *TypesAceOpportunityV2) HasId() bool`

HasId returns a boolean if a field has been set.

### GetInsights

`func (o *TypesAceOpportunityV2) GetInsights() TypesInsights`

GetInsights returns the Insights field if non-nil, zero value otherwise.

### GetInsightsOk

`func (o *TypesAceOpportunityV2) GetInsightsOk() (*TypesInsights, bool)`

GetInsightsOk returns a tuple with the Insights field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInsights

`func (o *TypesAceOpportunityV2) SetInsights(v TypesInsights)`

SetInsights sets Insights field to given value.

### HasInsights

`func (o *TypesAceOpportunityV2) HasInsights() bool`

HasInsights returns a boolean if a field has been set.

### GetInvolvementType

`func (o *TypesAceOpportunityV2) GetInvolvementType() string`

GetInvolvementType returns the InvolvementType field if non-nil, zero value otherwise.

### GetInvolvementTypeOk

`func (o *TypesAceOpportunityV2) GetInvolvementTypeOk() (*string, bool)`

GetInvolvementTypeOk returns a tuple with the InvolvementType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvolvementType

`func (o *TypesAceOpportunityV2) SetInvolvementType(v string)`

SetInvolvementType sets InvolvementType field to given value.

### HasInvolvementType

`func (o *TypesAceOpportunityV2) HasInvolvementType() bool`

HasInvolvementType returns a boolean if a field has been set.

### GetInvolvementTypeChangeReason

`func (o *TypesAceOpportunityV2) GetInvolvementTypeChangeReason() string`

GetInvolvementTypeChangeReason returns the InvolvementTypeChangeReason field if non-nil, zero value otherwise.

### GetInvolvementTypeChangeReasonOk

`func (o *TypesAceOpportunityV2) GetInvolvementTypeChangeReasonOk() (*string, bool)`

GetInvolvementTypeChangeReasonOk returns a tuple with the InvolvementTypeChangeReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvolvementTypeChangeReason

`func (o *TypesAceOpportunityV2) SetInvolvementTypeChangeReason(v string)`

SetInvolvementTypeChangeReason sets InvolvementTypeChangeReason field to given value.

### HasInvolvementTypeChangeReason

`func (o *TypesAceOpportunityV2) HasInvolvementTypeChangeReason() bool`

HasInvolvementTypeChangeReason returns a boolean if a field has been set.

### GetLastModifiedDate

`func (o *TypesAceOpportunityV2) GetLastModifiedDate() string`

GetLastModifiedDate returns the LastModifiedDate field if non-nil, zero value otherwise.

### GetLastModifiedDateOk

`func (o *TypesAceOpportunityV2) GetLastModifiedDateOk() (*string, bool)`

GetLastModifiedDateOk returns a tuple with the LastModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastModifiedDate

`func (o *TypesAceOpportunityV2) SetLastModifiedDate(v string)`

SetLastModifiedDate sets LastModifiedDate field to given value.

### HasLastModifiedDate

`func (o *TypesAceOpportunityV2) HasLastModifiedDate() bool`

HasLastModifiedDate returns a boolean if a field has been set.

### GetLifeCycle

`func (o *TypesAceOpportunityV2) GetLifeCycle() GithubComSugerioMarketplaceServicePkgIntegrationAceTypesLifeCycle`

GetLifeCycle returns the LifeCycle field if non-nil, zero value otherwise.

### GetLifeCycleOk

`func (o *TypesAceOpportunityV2) GetLifeCycleOk() (*GithubComSugerioMarketplaceServicePkgIntegrationAceTypesLifeCycle, bool)`

GetLifeCycleOk returns a tuple with the LifeCycle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLifeCycle

`func (o *TypesAceOpportunityV2) SetLifeCycle(v GithubComSugerioMarketplaceServicePkgIntegrationAceTypesLifeCycle)`

SetLifeCycle sets LifeCycle field to given value.

### HasLifeCycle

`func (o *TypesAceOpportunityV2) HasLifeCycle() bool`

HasLifeCycle returns a boolean if a field has been set.

### GetMarketing

`func (o *TypesAceOpportunityV2) GetMarketing() GithubComSugerioMarketplaceServicePkgIntegrationAceTypesMarketing`

GetMarketing returns the Marketing field if non-nil, zero value otherwise.

### GetMarketingOk

`func (o *TypesAceOpportunityV2) GetMarketingOk() (*GithubComSugerioMarketplaceServicePkgIntegrationAceTypesMarketing, bool)`

GetMarketingOk returns a tuple with the Marketing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMarketing

`func (o *TypesAceOpportunityV2) SetMarketing(v GithubComSugerioMarketplaceServicePkgIntegrationAceTypesMarketing)`

SetMarketing sets Marketing field to given value.

### HasMarketing

`func (o *TypesAceOpportunityV2) HasMarketing() bool`

HasMarketing returns a boolean if a field has been set.

### GetNationalSecurity

`func (o *TypesAceOpportunityV2) GetNationalSecurity() string`

GetNationalSecurity returns the NationalSecurity field if non-nil, zero value otherwise.

### GetNationalSecurityOk

`func (o *TypesAceOpportunityV2) GetNationalSecurityOk() (*string, bool)`

GetNationalSecurityOk returns a tuple with the NationalSecurity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNationalSecurity

`func (o *TypesAceOpportunityV2) SetNationalSecurity(v string)`

SetNationalSecurity sets NationalSecurity field to given value.

### HasNationalSecurity

`func (o *TypesAceOpportunityV2) HasNationalSecurity() bool`

HasNationalSecurity returns a boolean if a field has been set.

### GetOpportunityTeam

`func (o *TypesAceOpportunityV2) GetOpportunityTeam() []GithubComSugerioMarketplaceServicePkgIntegrationAceTypesContact`

GetOpportunityTeam returns the OpportunityTeam field if non-nil, zero value otherwise.

### GetOpportunityTeamOk

`func (o *TypesAceOpportunityV2) GetOpportunityTeamOk() (*[]GithubComSugerioMarketplaceServicePkgIntegrationAceTypesContact, bool)`

GetOpportunityTeamOk returns a tuple with the OpportunityTeam field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpportunityTeam

`func (o *TypesAceOpportunityV2) SetOpportunityTeam(v []GithubComSugerioMarketplaceServicePkgIntegrationAceTypesContact)`

SetOpportunityTeam sets OpportunityTeam field to given value.

### HasOpportunityTeam

`func (o *TypesAceOpportunityV2) HasOpportunityTeam() bool`

HasOpportunityTeam returns a boolean if a field has been set.

### GetOpportunityType

`func (o *TypesAceOpportunityV2) GetOpportunityType() string`

GetOpportunityType returns the OpportunityType field if non-nil, zero value otherwise.

### GetOpportunityTypeOk

`func (o *TypesAceOpportunityV2) GetOpportunityTypeOk() (*string, bool)`

GetOpportunityTypeOk returns a tuple with the OpportunityType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpportunityType

`func (o *TypesAceOpportunityV2) SetOpportunityType(v string)`

SetOpportunityType sets OpportunityType field to given value.

### HasOpportunityType

`func (o *TypesAceOpportunityV2) HasOpportunityType() bool`

HasOpportunityType returns a boolean if a field has been set.

### GetOrigin

`func (o *TypesAceOpportunityV2) GetOrigin() string`

GetOrigin returns the Origin field if non-nil, zero value otherwise.

### GetOriginOk

`func (o *TypesAceOpportunityV2) GetOriginOk() (*string, bool)`

GetOriginOk returns a tuple with the Origin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrigin

`func (o *TypesAceOpportunityV2) SetOrigin(v string)`

SetOrigin sets Origin field to given value.

### HasOrigin

`func (o *TypesAceOpportunityV2) HasOrigin() bool`

HasOrigin returns a boolean if a field has been set.

### GetPartnerOpportunityIdentifier

`func (o *TypesAceOpportunityV2) GetPartnerOpportunityIdentifier() string`

GetPartnerOpportunityIdentifier returns the PartnerOpportunityIdentifier field if non-nil, zero value otherwise.

### GetPartnerOpportunityIdentifierOk

`func (o *TypesAceOpportunityV2) GetPartnerOpportunityIdentifierOk() (*string, bool)`

GetPartnerOpportunityIdentifierOk returns a tuple with the PartnerOpportunityIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerOpportunityIdentifier

`func (o *TypesAceOpportunityV2) SetPartnerOpportunityIdentifier(v string)`

SetPartnerOpportunityIdentifier sets PartnerOpportunityIdentifier field to given value.

### HasPartnerOpportunityIdentifier

`func (o *TypesAceOpportunityV2) HasPartnerOpportunityIdentifier() bool`

HasPartnerOpportunityIdentifier returns a boolean if a field has been set.

### GetPrimaryNeedsFromAws

`func (o *TypesAceOpportunityV2) GetPrimaryNeedsFromAws() []string`

GetPrimaryNeedsFromAws returns the PrimaryNeedsFromAws field if non-nil, zero value otherwise.

### GetPrimaryNeedsFromAwsOk

`func (o *TypesAceOpportunityV2) GetPrimaryNeedsFromAwsOk() (*[]string, bool)`

GetPrimaryNeedsFromAwsOk returns a tuple with the PrimaryNeedsFromAws field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrimaryNeedsFromAws

`func (o *TypesAceOpportunityV2) SetPrimaryNeedsFromAws(v []string)`

SetPrimaryNeedsFromAws sets PrimaryNeedsFromAws field to given value.

### HasPrimaryNeedsFromAws

`func (o *TypesAceOpportunityV2) HasPrimaryNeedsFromAws() bool`

HasPrimaryNeedsFromAws returns a boolean if a field has been set.

### GetProject

`func (o *TypesAceOpportunityV2) GetProject() GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProject`

GetProject returns the Project field if non-nil, zero value otherwise.

### GetProjectOk

`func (o *TypesAceOpportunityV2) GetProjectOk() (*GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProject, bool)`

GetProjectOk returns a tuple with the Project field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProject

`func (o *TypesAceOpportunityV2) SetProject(v GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProject)`

SetProject sets Project field to given value.

### HasProject

`func (o *TypesAceOpportunityV2) HasProject() bool`

HasProject returns a boolean if a field has been set.

### GetRelatedEntityIdentifiers

`func (o *TypesAceOpportunityV2) GetRelatedEntityIdentifiers() GithubComSugerioMarketplaceServicePkgIntegrationAceTypesRelatedEntityIdentifiers`

GetRelatedEntityIdentifiers returns the RelatedEntityIdentifiers field if non-nil, zero value otherwise.

### GetRelatedEntityIdentifiersOk

`func (o *TypesAceOpportunityV2) GetRelatedEntityIdentifiersOk() (*GithubComSugerioMarketplaceServicePkgIntegrationAceTypesRelatedEntityIdentifiers, bool)`

GetRelatedEntityIdentifiersOk returns a tuple with the RelatedEntityIdentifiers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelatedEntityIdentifiers

`func (o *TypesAceOpportunityV2) SetRelatedEntityIdentifiers(v GithubComSugerioMarketplaceServicePkgIntegrationAceTypesRelatedEntityIdentifiers)`

SetRelatedEntityIdentifiers sets RelatedEntityIdentifiers field to given value.

### HasRelatedEntityIdentifiers

`func (o *TypesAceOpportunityV2) HasRelatedEntityIdentifiers() bool`

HasRelatedEntityIdentifiers returns a boolean if a field has been set.

### GetSoftwareRevenue

`func (o *TypesAceOpportunityV2) GetSoftwareRevenue() GithubComSugerioMarketplaceServicePkgIntegrationAceTypesSoftwareRevenue`

GetSoftwareRevenue returns the SoftwareRevenue field if non-nil, zero value otherwise.

### GetSoftwareRevenueOk

`func (o *TypesAceOpportunityV2) GetSoftwareRevenueOk() (*GithubComSugerioMarketplaceServicePkgIntegrationAceTypesSoftwareRevenue, bool)`

GetSoftwareRevenueOk returns a tuple with the SoftwareRevenue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSoftwareRevenue

`func (o *TypesAceOpportunityV2) SetSoftwareRevenue(v GithubComSugerioMarketplaceServicePkgIntegrationAceTypesSoftwareRevenue)`

SetSoftwareRevenue sets SoftwareRevenue field to given value.

### HasSoftwareRevenue

`func (o *TypesAceOpportunityV2) HasSoftwareRevenue() bool`

HasSoftwareRevenue returns a boolean if a field has been set.

### GetVisibility

`func (o *TypesAceOpportunityV2) GetVisibility() string`

GetVisibility returns the Visibility field if non-nil, zero value otherwise.

### GetVisibilityOk

`func (o *TypesAceOpportunityV2) GetVisibilityOk() (*string, bool)`

GetVisibilityOk returns a tuple with the Visibility field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisibility

`func (o *TypesAceOpportunityV2) SetVisibility(v string)`

SetVisibility sets Visibility field to given value.

### HasVisibility

`func (o *TypesAceOpportunityV2) HasVisibility() bool`

HasVisibility returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


