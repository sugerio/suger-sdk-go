# InvitePartnerCollaborationRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AssistanceRequestCode** | **string** | Help type | 
**Currency** | **string** |  | 
**DealValue** | **float32** |  | 
**EstimatedCloseDate** | **string** | Deal details for partner | 
**Notes** | **string** |  | 
**PartnerOrganizationId** | **string** | Partner info | 
**PartnerOrganizationName** | **string** |  | 
**Solutions** | [**[]MicrosoftPartnerReferralSolution**](MicrosoftPartnerReferralSolution.md) |  | 
**Team** | [**[]MicrosoftPartnerReferralPerson**](MicrosoftPartnerReferralPerson.md) | Team and Solutions | 

## Methods

### NewInvitePartnerCollaborationRequest

`func NewInvitePartnerCollaborationRequest(assistanceRequestCode string, currency string, dealValue float32, estimatedCloseDate string, notes string, partnerOrganizationId string, partnerOrganizationName string, solutions []MicrosoftPartnerReferralSolution, team []MicrosoftPartnerReferralPerson, ) *InvitePartnerCollaborationRequest`

NewInvitePartnerCollaborationRequest instantiates a new InvitePartnerCollaborationRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInvitePartnerCollaborationRequestWithDefaults

`func NewInvitePartnerCollaborationRequestWithDefaults() *InvitePartnerCollaborationRequest`

NewInvitePartnerCollaborationRequestWithDefaults instantiates a new InvitePartnerCollaborationRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAssistanceRequestCode

`func (o *InvitePartnerCollaborationRequest) GetAssistanceRequestCode() string`

GetAssistanceRequestCode returns the AssistanceRequestCode field if non-nil, zero value otherwise.

### GetAssistanceRequestCodeOk

`func (o *InvitePartnerCollaborationRequest) GetAssistanceRequestCodeOk() (*string, bool)`

GetAssistanceRequestCodeOk returns a tuple with the AssistanceRequestCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssistanceRequestCode

`func (o *InvitePartnerCollaborationRequest) SetAssistanceRequestCode(v string)`

SetAssistanceRequestCode sets AssistanceRequestCode field to given value.


### GetCurrency

`func (o *InvitePartnerCollaborationRequest) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *InvitePartnerCollaborationRequest) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *InvitePartnerCollaborationRequest) SetCurrency(v string)`

SetCurrency sets Currency field to given value.


### GetDealValue

`func (o *InvitePartnerCollaborationRequest) GetDealValue() float32`

GetDealValue returns the DealValue field if non-nil, zero value otherwise.

### GetDealValueOk

`func (o *InvitePartnerCollaborationRequest) GetDealValueOk() (*float32, bool)`

GetDealValueOk returns a tuple with the DealValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDealValue

`func (o *InvitePartnerCollaborationRequest) SetDealValue(v float32)`

SetDealValue sets DealValue field to given value.


### GetEstimatedCloseDate

`func (o *InvitePartnerCollaborationRequest) GetEstimatedCloseDate() string`

GetEstimatedCloseDate returns the EstimatedCloseDate field if non-nil, zero value otherwise.

### GetEstimatedCloseDateOk

`func (o *InvitePartnerCollaborationRequest) GetEstimatedCloseDateOk() (*string, bool)`

GetEstimatedCloseDateOk returns a tuple with the EstimatedCloseDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimatedCloseDate

`func (o *InvitePartnerCollaborationRequest) SetEstimatedCloseDate(v string)`

SetEstimatedCloseDate sets EstimatedCloseDate field to given value.


### GetNotes

`func (o *InvitePartnerCollaborationRequest) GetNotes() string`

GetNotes returns the Notes field if non-nil, zero value otherwise.

### GetNotesOk

`func (o *InvitePartnerCollaborationRequest) GetNotesOk() (*string, bool)`

GetNotesOk returns a tuple with the Notes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotes

`func (o *InvitePartnerCollaborationRequest) SetNotes(v string)`

SetNotes sets Notes field to given value.


### GetPartnerOrganizationId

`func (o *InvitePartnerCollaborationRequest) GetPartnerOrganizationId() string`

GetPartnerOrganizationId returns the PartnerOrganizationId field if non-nil, zero value otherwise.

### GetPartnerOrganizationIdOk

`func (o *InvitePartnerCollaborationRequest) GetPartnerOrganizationIdOk() (*string, bool)`

GetPartnerOrganizationIdOk returns a tuple with the PartnerOrganizationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerOrganizationId

`func (o *InvitePartnerCollaborationRequest) SetPartnerOrganizationId(v string)`

SetPartnerOrganizationId sets PartnerOrganizationId field to given value.


### GetPartnerOrganizationName

`func (o *InvitePartnerCollaborationRequest) GetPartnerOrganizationName() string`

GetPartnerOrganizationName returns the PartnerOrganizationName field if non-nil, zero value otherwise.

### GetPartnerOrganizationNameOk

`func (o *InvitePartnerCollaborationRequest) GetPartnerOrganizationNameOk() (*string, bool)`

GetPartnerOrganizationNameOk returns a tuple with the PartnerOrganizationName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerOrganizationName

`func (o *InvitePartnerCollaborationRequest) SetPartnerOrganizationName(v string)`

SetPartnerOrganizationName sets PartnerOrganizationName field to given value.


### GetSolutions

`func (o *InvitePartnerCollaborationRequest) GetSolutions() []MicrosoftPartnerReferralSolution`

GetSolutions returns the Solutions field if non-nil, zero value otherwise.

### GetSolutionsOk

`func (o *InvitePartnerCollaborationRequest) GetSolutionsOk() (*[]MicrosoftPartnerReferralSolution, bool)`

GetSolutionsOk returns a tuple with the Solutions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSolutions

`func (o *InvitePartnerCollaborationRequest) SetSolutions(v []MicrosoftPartnerReferralSolution)`

SetSolutions sets Solutions field to given value.


### GetTeam

`func (o *InvitePartnerCollaborationRequest) GetTeam() []MicrosoftPartnerReferralPerson`

GetTeam returns the Team field if non-nil, zero value otherwise.

### GetTeamOk

`func (o *InvitePartnerCollaborationRequest) GetTeamOk() (*[]MicrosoftPartnerReferralPerson, bool)`

GetTeamOk returns a tuple with the Team field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeam

`func (o *InvitePartnerCollaborationRequest) SetTeam(v []MicrosoftPartnerReferralPerson)`

SetTeam sets Team field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


