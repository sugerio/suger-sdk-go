# CosellAgentFundRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AwsBenefitApplication** | [**TypesBenefitApplication**](TypesBenefitApplication.md) |  | 
**CreditConfirmationRequired** | Pointer to **bool** | CreditConfirmationRequired is set by Suger, never the caller, on a deal over $1M: the credit is prefilled at 1% of the total contract value, the request never files itself in Auto, and the person approving it confirms the amount with fundRequest.creditAmount on the decision. | [optional] 
**FundingApplicationId** | Pointer to **string** | FundingApplicationID is the funding application filed from this request; empty until filed. | [optional] 
**HubspotDealId** | Pointer to **string** |  | [optional] 
**SalesforceOpportunityId** | Pointer to **string** | SalesforceOpportunityID and HubspotDealID link the application to the CRM deal, when known. | [optional] 
**Summary** | Pointer to **string** | Summary is one sentence for the approval card, e.g. \&quot;$12,000 MPOPP Activate credit for the Acme private offer\&quot;. | [optional] 

## Methods

### NewCosellAgentFundRequest

`func NewCosellAgentFundRequest(awsBenefitApplication TypesBenefitApplication, ) *CosellAgentFundRequest`

NewCosellAgentFundRequest instantiates a new CosellAgentFundRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCosellAgentFundRequestWithDefaults

`func NewCosellAgentFundRequestWithDefaults() *CosellAgentFundRequest`

NewCosellAgentFundRequestWithDefaults instantiates a new CosellAgentFundRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAwsBenefitApplication

`func (o *CosellAgentFundRequest) GetAwsBenefitApplication() TypesBenefitApplication`

GetAwsBenefitApplication returns the AwsBenefitApplication field if non-nil, zero value otherwise.

### GetAwsBenefitApplicationOk

`func (o *CosellAgentFundRequest) GetAwsBenefitApplicationOk() (*TypesBenefitApplication, bool)`

GetAwsBenefitApplicationOk returns a tuple with the AwsBenefitApplication field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsBenefitApplication

`func (o *CosellAgentFundRequest) SetAwsBenefitApplication(v TypesBenefitApplication)`

SetAwsBenefitApplication sets AwsBenefitApplication field to given value.


### GetCreditConfirmationRequired

`func (o *CosellAgentFundRequest) GetCreditConfirmationRequired() bool`

GetCreditConfirmationRequired returns the CreditConfirmationRequired field if non-nil, zero value otherwise.

### GetCreditConfirmationRequiredOk

`func (o *CosellAgentFundRequest) GetCreditConfirmationRequiredOk() (*bool, bool)`

GetCreditConfirmationRequiredOk returns a tuple with the CreditConfirmationRequired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreditConfirmationRequired

`func (o *CosellAgentFundRequest) SetCreditConfirmationRequired(v bool)`

SetCreditConfirmationRequired sets CreditConfirmationRequired field to given value.

### HasCreditConfirmationRequired

`func (o *CosellAgentFundRequest) HasCreditConfirmationRequired() bool`

HasCreditConfirmationRequired returns a boolean if a field has been set.

### GetFundingApplicationId

`func (o *CosellAgentFundRequest) GetFundingApplicationId() string`

GetFundingApplicationId returns the FundingApplicationId field if non-nil, zero value otherwise.

### GetFundingApplicationIdOk

`func (o *CosellAgentFundRequest) GetFundingApplicationIdOk() (*string, bool)`

GetFundingApplicationIdOk returns a tuple with the FundingApplicationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFundingApplicationId

`func (o *CosellAgentFundRequest) SetFundingApplicationId(v string)`

SetFundingApplicationId sets FundingApplicationId field to given value.

### HasFundingApplicationId

`func (o *CosellAgentFundRequest) HasFundingApplicationId() bool`

HasFundingApplicationId returns a boolean if a field has been set.

### GetHubspotDealId

`func (o *CosellAgentFundRequest) GetHubspotDealId() string`

GetHubspotDealId returns the HubspotDealId field if non-nil, zero value otherwise.

### GetHubspotDealIdOk

`func (o *CosellAgentFundRequest) GetHubspotDealIdOk() (*string, bool)`

GetHubspotDealIdOk returns a tuple with the HubspotDealId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHubspotDealId

`func (o *CosellAgentFundRequest) SetHubspotDealId(v string)`

SetHubspotDealId sets HubspotDealId field to given value.

### HasHubspotDealId

`func (o *CosellAgentFundRequest) HasHubspotDealId() bool`

HasHubspotDealId returns a boolean if a field has been set.

### GetSalesforceOpportunityId

`func (o *CosellAgentFundRequest) GetSalesforceOpportunityId() string`

GetSalesforceOpportunityId returns the SalesforceOpportunityId field if non-nil, zero value otherwise.

### GetSalesforceOpportunityIdOk

`func (o *CosellAgentFundRequest) GetSalesforceOpportunityIdOk() (*string, bool)`

GetSalesforceOpportunityIdOk returns a tuple with the SalesforceOpportunityId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesforceOpportunityId

`func (o *CosellAgentFundRequest) SetSalesforceOpportunityId(v string)`

SetSalesforceOpportunityId sets SalesforceOpportunityId field to given value.

### HasSalesforceOpportunityId

`func (o *CosellAgentFundRequest) HasSalesforceOpportunityId() bool`

HasSalesforceOpportunityId returns a boolean if a field has been set.

### GetSummary

`func (o *CosellAgentFundRequest) GetSummary() string`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *CosellAgentFundRequest) GetSummaryOk() (*string, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *CosellAgentFundRequest) SetSummary(v string)`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *CosellAgentFundRequest) HasSummary() bool`

HasSummary returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


