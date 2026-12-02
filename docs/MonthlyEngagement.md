# MonthlyEngagement

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CosellDeals** | Pointer to **int32** | CosellDeals is the number of referrals created in this month. | [optional] 
**OpportunityActivity** | Pointer to **int32** | OpportunityActivity is the number of opportunities with activity in this month. | [optional] 
**Period** | Pointer to **string** | Period is the month in YYYY-MM format (e.g., \&quot;2024-01\&quot;). | [optional] 

## Methods

### NewMonthlyEngagement

`func NewMonthlyEngagement() *MonthlyEngagement`

NewMonthlyEngagement instantiates a new MonthlyEngagement object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonthlyEngagementWithDefaults

`func NewMonthlyEngagementWithDefaults() *MonthlyEngagement`

NewMonthlyEngagementWithDefaults instantiates a new MonthlyEngagement object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCosellDeals

`func (o *MonthlyEngagement) GetCosellDeals() int32`

GetCosellDeals returns the CosellDeals field if non-nil, zero value otherwise.

### GetCosellDealsOk

`func (o *MonthlyEngagement) GetCosellDealsOk() (*int32, bool)`

GetCosellDealsOk returns a tuple with the CosellDeals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCosellDeals

`func (o *MonthlyEngagement) SetCosellDeals(v int32)`

SetCosellDeals sets CosellDeals field to given value.

### HasCosellDeals

`func (o *MonthlyEngagement) HasCosellDeals() bool`

HasCosellDeals returns a boolean if a field has been set.

### GetOpportunityActivity

`func (o *MonthlyEngagement) GetOpportunityActivity() int32`

GetOpportunityActivity returns the OpportunityActivity field if non-nil, zero value otherwise.

### GetOpportunityActivityOk

`func (o *MonthlyEngagement) GetOpportunityActivityOk() (*int32, bool)`

GetOpportunityActivityOk returns a tuple with the OpportunityActivity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpportunityActivity

`func (o *MonthlyEngagement) SetOpportunityActivity(v int32)`

SetOpportunityActivity sets OpportunityActivity field to given value.

### HasOpportunityActivity

`func (o *MonthlyEngagement) HasOpportunityActivity() bool`

HasOpportunityActivity returns a boolean if a field has been set.

### GetPeriod

`func (o *MonthlyEngagement) GetPeriod() string`

GetPeriod returns the Period field if non-nil, zero value otherwise.

### GetPeriodOk

`func (o *MonthlyEngagement) GetPeriodOk() (*string, bool)`

GetPeriodOk returns a tuple with the Period field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPeriod

`func (o *MonthlyEngagement) SetPeriod(v string)`

SetPeriod sets Period field to given value.

### HasPeriod

`func (o *MonthlyEngagement) HasPeriod() bool`

HasPeriod returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


