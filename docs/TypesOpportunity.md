# TypesOpportunity

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreateTime** | Pointer to **string** | Output only. CreateTime is the time when the Opportunity was created. | [optional] 
**CreationDate** | Pointer to [**TypesGcpCosellDate**](TypesGcpCosellDate.md) | Deprecated: Use CreateTime instead. Output only. CreationDate is the date when the Opportunity was created. | [optional] 
**CreatorEmail** | Pointer to **string** | Output only. CreatorEmail is the email of the user who created the Opportunity. | [optional] 
**CustomerContacts** | Pointer to [**[]TypesCustomerContact**](TypesCustomerContact.md) | List of Customer contacts for the Opportunity, present after approval. Present only after the Opportunity is approved. Unset otherwise. Cannot be edited. Output only. | [optional] 
**CustomerDisplayName** | Pointer to **string** | Output only. CustomerDisplayName is the display name of the customer associated with the Opportunity. | [optional] 
**CustomerInfo** | Pointer to [**TypesCustomerInfo**](TypesCustomerInfo.md) | CustomerInfo holds information of the end customer. Information of the end customer used for matching to an existing customer account or for creating a new one. Required for Creating an Opportunity. Cannot be edited after the Opportunity is Approved. | [optional] 
**IsvSolutionConnectInfo** | Pointer to [**TypesIsvSolutionConnectInfo**](TypesIsvSolutionConnectInfo.md) | Optional information that can be provided for ISV deals during Create Opportunity. Cannot be edited after the Opportunity is Approved. | [optional] 
**Name** | Pointer to **string** | Name is the identifier for the Opportunity in the format: opportunities/{opportunity_id}. | [optional] 
**OpportunityInfo** | Pointer to [**TypesOpportunityInfo**](TypesOpportunityInfo.md) | Required. OpportunityInfo provides details about the Opportunity during deal submission. | [optional] 
**OpportunityLines** | Pointer to [**[]TypesOpportunityLine**](TypesOpportunityLine.md) | Information about the products added to the Opportunity Present only after the Opportunity is approved. Unset otherwise. Cannot be edited. Output only. | [optional] 
**OpportunityTeamMembers** | Pointer to [**[]TypesOpportunityTeamMember**](TypesOpportunityTeamMember.md) | Information on the Partner users with access to the Opportunity Present only after the Opportunity is approved. Unset otherwise. Cannot be edited. Output only. | [optional] 
**OpportunityType** | Pointer to **string** | Optional. Indicates if the opportunity is a Regular/Independent Software Vendor/2-tier deal. If not specified, it will be treated as a Regular. Can&#39;t be edited after the Opportunity is Accepted. | [optional] 
**Owner** | Pointer to **string** | Output only. Owner is the name of the Google FSR (Field Sales Representative) who owns the Opportunity. | [optional] 
**OwnerEmail** | Pointer to **string** | Output only. OwnerEmail is the email of the Google FSR who owns the Opportunity. | [optional] 
**PartnerInfo** | Pointer to [**TypesPartnerInfo**](TypesPartnerInfo.md) | Optional. Opportunity information related to the sourcing Partner. Present only after the Opportunity is approved. Unset otherwise. Can be edited. | [optional] 
**QualificationInfo** | Pointer to [**TypesQualificationInfo**](TypesQualificationInfo.md) | QualificationInfo contains information used to qualify the Opportunity for approval and incentive eligibility. Required for Creating an Opportunity. | [optional] 
**RebateExtensions** | Pointer to [**[]TypesRebateExtension**](TypesRebateExtension.md) | Information about rebate extensions requested on the Opportunity. Present only after the Opportunity is approved. Unset otherwise. Cannot be edited. Output only. | [optional] 
**SalesCycle** | Pointer to [**TypesSalesCycle**](TypesSalesCycle.md) | Optional. Information related to the Sales cycle. Present only after the Opportunity is approved. Unset otherwise. Can be edited. | [optional] 
**Source** | Pointer to **string** | Output only. Source indicates if the Opportunity was created by Google or a Partner. | [optional] 
**Stage** | Pointer to [**TypesGCPOppoStage**](TypesGCPOppoStage.md) | Stage represents the sales stage of the Opportunity. New Opportunities are created in Stage 0. Can only be updated after the Opportunity is APPROVED state. Cannot be updated to CLOSED. | [optional] 
**State** | Pointer to [**TypesGCPOppoState**](TypesGCPOppoState.md) | State represents the approval state of the Opportunity. Client can only set the state to DRAFT or SUBMITTED. Default: DRAFT | [optional] 
**StateDescription** | Pointer to **string** | Output only. StateDescription contains the reason if the Opportunity was not accepted. | [optional] 
**UpdateTime** | Pointer to **string** | Output only. CreateTime is the time when the Opportunity was updated. | [optional] 
**WinLossInfo** | Pointer to [**TypesWinLossInfo**](TypesWinLossInfo.md) | Information about the sales cycle, present only after the Opportunity is closed. Output only | [optional] 

## Methods

### NewTypesOpportunity

`func NewTypesOpportunity() *TypesOpportunity`

NewTypesOpportunity instantiates a new TypesOpportunity object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTypesOpportunityWithDefaults

`func NewTypesOpportunityWithDefaults() *TypesOpportunity`

NewTypesOpportunityWithDefaults instantiates a new TypesOpportunity object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreateTime

`func (o *TypesOpportunity) GetCreateTime() string`

GetCreateTime returns the CreateTime field if non-nil, zero value otherwise.

### GetCreateTimeOk

`func (o *TypesOpportunity) GetCreateTimeOk() (*string, bool)`

GetCreateTimeOk returns a tuple with the CreateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreateTime

`func (o *TypesOpportunity) SetCreateTime(v string)`

SetCreateTime sets CreateTime field to given value.

### HasCreateTime

`func (o *TypesOpportunity) HasCreateTime() bool`

HasCreateTime returns a boolean if a field has been set.

### GetCreationDate

`func (o *TypesOpportunity) GetCreationDate() TypesGcpCosellDate`

GetCreationDate returns the CreationDate field if non-nil, zero value otherwise.

### GetCreationDateOk

`func (o *TypesOpportunity) GetCreationDateOk() (*TypesGcpCosellDate, bool)`

GetCreationDateOk returns a tuple with the CreationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationDate

`func (o *TypesOpportunity) SetCreationDate(v TypesGcpCosellDate)`

SetCreationDate sets CreationDate field to given value.

### HasCreationDate

`func (o *TypesOpportunity) HasCreationDate() bool`

HasCreationDate returns a boolean if a field has been set.

### GetCreatorEmail

`func (o *TypesOpportunity) GetCreatorEmail() string`

GetCreatorEmail returns the CreatorEmail field if non-nil, zero value otherwise.

### GetCreatorEmailOk

`func (o *TypesOpportunity) GetCreatorEmailOk() (*string, bool)`

GetCreatorEmailOk returns a tuple with the CreatorEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatorEmail

`func (o *TypesOpportunity) SetCreatorEmail(v string)`

SetCreatorEmail sets CreatorEmail field to given value.

### HasCreatorEmail

`func (o *TypesOpportunity) HasCreatorEmail() bool`

HasCreatorEmail returns a boolean if a field has been set.

### GetCustomerContacts

`func (o *TypesOpportunity) GetCustomerContacts() []TypesCustomerContact`

GetCustomerContacts returns the CustomerContacts field if non-nil, zero value otherwise.

### GetCustomerContactsOk

`func (o *TypesOpportunity) GetCustomerContactsOk() (*[]TypesCustomerContact, bool)`

GetCustomerContactsOk returns a tuple with the CustomerContacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerContacts

`func (o *TypesOpportunity) SetCustomerContacts(v []TypesCustomerContact)`

SetCustomerContacts sets CustomerContacts field to given value.

### HasCustomerContacts

`func (o *TypesOpportunity) HasCustomerContacts() bool`

HasCustomerContacts returns a boolean if a field has been set.

### GetCustomerDisplayName

`func (o *TypesOpportunity) GetCustomerDisplayName() string`

GetCustomerDisplayName returns the CustomerDisplayName field if non-nil, zero value otherwise.

### GetCustomerDisplayNameOk

`func (o *TypesOpportunity) GetCustomerDisplayNameOk() (*string, bool)`

GetCustomerDisplayNameOk returns a tuple with the CustomerDisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerDisplayName

`func (o *TypesOpportunity) SetCustomerDisplayName(v string)`

SetCustomerDisplayName sets CustomerDisplayName field to given value.

### HasCustomerDisplayName

`func (o *TypesOpportunity) HasCustomerDisplayName() bool`

HasCustomerDisplayName returns a boolean if a field has been set.

### GetCustomerInfo

`func (o *TypesOpportunity) GetCustomerInfo() TypesCustomerInfo`

GetCustomerInfo returns the CustomerInfo field if non-nil, zero value otherwise.

### GetCustomerInfoOk

`func (o *TypesOpportunity) GetCustomerInfoOk() (*TypesCustomerInfo, bool)`

GetCustomerInfoOk returns a tuple with the CustomerInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerInfo

`func (o *TypesOpportunity) SetCustomerInfo(v TypesCustomerInfo)`

SetCustomerInfo sets CustomerInfo field to given value.

### HasCustomerInfo

`func (o *TypesOpportunity) HasCustomerInfo() bool`

HasCustomerInfo returns a boolean if a field has been set.

### GetIsvSolutionConnectInfo

`func (o *TypesOpportunity) GetIsvSolutionConnectInfo() TypesIsvSolutionConnectInfo`

GetIsvSolutionConnectInfo returns the IsvSolutionConnectInfo field if non-nil, zero value otherwise.

### GetIsvSolutionConnectInfoOk

`func (o *TypesOpportunity) GetIsvSolutionConnectInfoOk() (*TypesIsvSolutionConnectInfo, bool)`

GetIsvSolutionConnectInfoOk returns a tuple with the IsvSolutionConnectInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsvSolutionConnectInfo

`func (o *TypesOpportunity) SetIsvSolutionConnectInfo(v TypesIsvSolutionConnectInfo)`

SetIsvSolutionConnectInfo sets IsvSolutionConnectInfo field to given value.

### HasIsvSolutionConnectInfo

`func (o *TypesOpportunity) HasIsvSolutionConnectInfo() bool`

HasIsvSolutionConnectInfo returns a boolean if a field has been set.

### GetName

`func (o *TypesOpportunity) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *TypesOpportunity) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *TypesOpportunity) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *TypesOpportunity) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOpportunityInfo

`func (o *TypesOpportunity) GetOpportunityInfo() TypesOpportunityInfo`

GetOpportunityInfo returns the OpportunityInfo field if non-nil, zero value otherwise.

### GetOpportunityInfoOk

`func (o *TypesOpportunity) GetOpportunityInfoOk() (*TypesOpportunityInfo, bool)`

GetOpportunityInfoOk returns a tuple with the OpportunityInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpportunityInfo

`func (o *TypesOpportunity) SetOpportunityInfo(v TypesOpportunityInfo)`

SetOpportunityInfo sets OpportunityInfo field to given value.

### HasOpportunityInfo

`func (o *TypesOpportunity) HasOpportunityInfo() bool`

HasOpportunityInfo returns a boolean if a field has been set.

### GetOpportunityLines

`func (o *TypesOpportunity) GetOpportunityLines() []TypesOpportunityLine`

GetOpportunityLines returns the OpportunityLines field if non-nil, zero value otherwise.

### GetOpportunityLinesOk

`func (o *TypesOpportunity) GetOpportunityLinesOk() (*[]TypesOpportunityLine, bool)`

GetOpportunityLinesOk returns a tuple with the OpportunityLines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpportunityLines

`func (o *TypesOpportunity) SetOpportunityLines(v []TypesOpportunityLine)`

SetOpportunityLines sets OpportunityLines field to given value.

### HasOpportunityLines

`func (o *TypesOpportunity) HasOpportunityLines() bool`

HasOpportunityLines returns a boolean if a field has been set.

### GetOpportunityTeamMembers

`func (o *TypesOpportunity) GetOpportunityTeamMembers() []TypesOpportunityTeamMember`

GetOpportunityTeamMembers returns the OpportunityTeamMembers field if non-nil, zero value otherwise.

### GetOpportunityTeamMembersOk

`func (o *TypesOpportunity) GetOpportunityTeamMembersOk() (*[]TypesOpportunityTeamMember, bool)`

GetOpportunityTeamMembersOk returns a tuple with the OpportunityTeamMembers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpportunityTeamMembers

`func (o *TypesOpportunity) SetOpportunityTeamMembers(v []TypesOpportunityTeamMember)`

SetOpportunityTeamMembers sets OpportunityTeamMembers field to given value.

### HasOpportunityTeamMembers

`func (o *TypesOpportunity) HasOpportunityTeamMembers() bool`

HasOpportunityTeamMembers returns a boolean if a field has been set.

### GetOpportunityType

`func (o *TypesOpportunity) GetOpportunityType() string`

GetOpportunityType returns the OpportunityType field if non-nil, zero value otherwise.

### GetOpportunityTypeOk

`func (o *TypesOpportunity) GetOpportunityTypeOk() (*string, bool)`

GetOpportunityTypeOk returns a tuple with the OpportunityType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpportunityType

`func (o *TypesOpportunity) SetOpportunityType(v string)`

SetOpportunityType sets OpportunityType field to given value.

### HasOpportunityType

`func (o *TypesOpportunity) HasOpportunityType() bool`

HasOpportunityType returns a boolean if a field has been set.

### GetOwner

`func (o *TypesOpportunity) GetOwner() string`

GetOwner returns the Owner field if non-nil, zero value otherwise.

### GetOwnerOk

`func (o *TypesOpportunity) GetOwnerOk() (*string, bool)`

GetOwnerOk returns a tuple with the Owner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwner

`func (o *TypesOpportunity) SetOwner(v string)`

SetOwner sets Owner field to given value.

### HasOwner

`func (o *TypesOpportunity) HasOwner() bool`

HasOwner returns a boolean if a field has been set.

### GetOwnerEmail

`func (o *TypesOpportunity) GetOwnerEmail() string`

GetOwnerEmail returns the OwnerEmail field if non-nil, zero value otherwise.

### GetOwnerEmailOk

`func (o *TypesOpportunity) GetOwnerEmailOk() (*string, bool)`

GetOwnerEmailOk returns a tuple with the OwnerEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwnerEmail

`func (o *TypesOpportunity) SetOwnerEmail(v string)`

SetOwnerEmail sets OwnerEmail field to given value.

### HasOwnerEmail

`func (o *TypesOpportunity) HasOwnerEmail() bool`

HasOwnerEmail returns a boolean if a field has been set.

### GetPartnerInfo

`func (o *TypesOpportunity) GetPartnerInfo() TypesPartnerInfo`

GetPartnerInfo returns the PartnerInfo field if non-nil, zero value otherwise.

### GetPartnerInfoOk

`func (o *TypesOpportunity) GetPartnerInfoOk() (*TypesPartnerInfo, bool)`

GetPartnerInfoOk returns a tuple with the PartnerInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerInfo

`func (o *TypesOpportunity) SetPartnerInfo(v TypesPartnerInfo)`

SetPartnerInfo sets PartnerInfo field to given value.

### HasPartnerInfo

`func (o *TypesOpportunity) HasPartnerInfo() bool`

HasPartnerInfo returns a boolean if a field has been set.

### GetQualificationInfo

`func (o *TypesOpportunity) GetQualificationInfo() TypesQualificationInfo`

GetQualificationInfo returns the QualificationInfo field if non-nil, zero value otherwise.

### GetQualificationInfoOk

`func (o *TypesOpportunity) GetQualificationInfoOk() (*TypesQualificationInfo, bool)`

GetQualificationInfoOk returns a tuple with the QualificationInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQualificationInfo

`func (o *TypesOpportunity) SetQualificationInfo(v TypesQualificationInfo)`

SetQualificationInfo sets QualificationInfo field to given value.

### HasQualificationInfo

`func (o *TypesOpportunity) HasQualificationInfo() bool`

HasQualificationInfo returns a boolean if a field has been set.

### GetRebateExtensions

`func (o *TypesOpportunity) GetRebateExtensions() []TypesRebateExtension`

GetRebateExtensions returns the RebateExtensions field if non-nil, zero value otherwise.

### GetRebateExtensionsOk

`func (o *TypesOpportunity) GetRebateExtensionsOk() (*[]TypesRebateExtension, bool)`

GetRebateExtensionsOk returns a tuple with the RebateExtensions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRebateExtensions

`func (o *TypesOpportunity) SetRebateExtensions(v []TypesRebateExtension)`

SetRebateExtensions sets RebateExtensions field to given value.

### HasRebateExtensions

`func (o *TypesOpportunity) HasRebateExtensions() bool`

HasRebateExtensions returns a boolean if a field has been set.

### GetSalesCycle

`func (o *TypesOpportunity) GetSalesCycle() TypesSalesCycle`

GetSalesCycle returns the SalesCycle field if non-nil, zero value otherwise.

### GetSalesCycleOk

`func (o *TypesOpportunity) GetSalesCycleOk() (*TypesSalesCycle, bool)`

GetSalesCycleOk returns a tuple with the SalesCycle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesCycle

`func (o *TypesOpportunity) SetSalesCycle(v TypesSalesCycle)`

SetSalesCycle sets SalesCycle field to given value.

### HasSalesCycle

`func (o *TypesOpportunity) HasSalesCycle() bool`

HasSalesCycle returns a boolean if a field has been set.

### GetSource

`func (o *TypesOpportunity) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *TypesOpportunity) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *TypesOpportunity) SetSource(v string)`

SetSource sets Source field to given value.

### HasSource

`func (o *TypesOpportunity) HasSource() bool`

HasSource returns a boolean if a field has been set.

### GetStage

`func (o *TypesOpportunity) GetStage() TypesGCPOppoStage`

GetStage returns the Stage field if non-nil, zero value otherwise.

### GetStageOk

`func (o *TypesOpportunity) GetStageOk() (*TypesGCPOppoStage, bool)`

GetStageOk returns a tuple with the Stage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStage

`func (o *TypesOpportunity) SetStage(v TypesGCPOppoStage)`

SetStage sets Stage field to given value.

### HasStage

`func (o *TypesOpportunity) HasStage() bool`

HasStage returns a boolean if a field has been set.

### GetState

`func (o *TypesOpportunity) GetState() TypesGCPOppoState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *TypesOpportunity) GetStateOk() (*TypesGCPOppoState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *TypesOpportunity) SetState(v TypesGCPOppoState)`

SetState sets State field to given value.

### HasState

`func (o *TypesOpportunity) HasState() bool`

HasState returns a boolean if a field has been set.

### GetStateDescription

`func (o *TypesOpportunity) GetStateDescription() string`

GetStateDescription returns the StateDescription field if non-nil, zero value otherwise.

### GetStateDescriptionOk

`func (o *TypesOpportunity) GetStateDescriptionOk() (*string, bool)`

GetStateDescriptionOk returns a tuple with the StateDescription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStateDescription

`func (o *TypesOpportunity) SetStateDescription(v string)`

SetStateDescription sets StateDescription field to given value.

### HasStateDescription

`func (o *TypesOpportunity) HasStateDescription() bool`

HasStateDescription returns a boolean if a field has been set.

### GetUpdateTime

`func (o *TypesOpportunity) GetUpdateTime() string`

GetUpdateTime returns the UpdateTime field if non-nil, zero value otherwise.

### GetUpdateTimeOk

`func (o *TypesOpportunity) GetUpdateTimeOk() (*string, bool)`

GetUpdateTimeOk returns a tuple with the UpdateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdateTime

`func (o *TypesOpportunity) SetUpdateTime(v string)`

SetUpdateTime sets UpdateTime field to given value.

### HasUpdateTime

`func (o *TypesOpportunity) HasUpdateTime() bool`

HasUpdateTime returns a boolean if a field has been set.

### GetWinLossInfo

`func (o *TypesOpportunity) GetWinLossInfo() TypesWinLossInfo`

GetWinLossInfo returns the WinLossInfo field if non-nil, zero value otherwise.

### GetWinLossInfoOk

`func (o *TypesOpportunity) GetWinLossInfoOk() (*TypesWinLossInfo, bool)`

GetWinLossInfoOk returns a tuple with the WinLossInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWinLossInfo

`func (o *TypesOpportunity) SetWinLossInfo(v TypesWinLossInfo)`

SetWinLossInfo sets WinLossInfo field to given value.

### HasWinLossInfo

`func (o *TypesOpportunity) HasWinLossInfo() bool`

HasWinLossInfo returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


