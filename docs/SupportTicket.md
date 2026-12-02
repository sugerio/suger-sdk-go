# SupportTicket

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Assignee** | Pointer to **string** | Assignee is the Suger identity.user id assigned by staff (cs-github-issues US4). Additive to the response; empty when unassigned. | [optional] 
**AssigneeName** | Pointer to **string** | AssigneeName is Assignee resolved to a person — \&quot;First Last\&quot;, else the email, else the raw id. Read-only, filled by the staff list/detail handlers: the cockpit lists tickets across every org, and an assignee is a SUGER staffer who is frequently not a member of the org whose ticket they hold, so the console cannot resolve the id from any one org&#39;s directory. | [optional] 
**Attachments** | Pointer to [**[]SupportTicketAttachment**](SupportTicketAttachment.md) |  | [optional] 
**CloseTime** | Pointer to **time.Time** |  | [optional] 
**Comments** | Pointer to [**[]SupportTicketComment**](SupportTicketComment.md) |  | [optional] 
**ContentErrorCode** | Pointer to **string** |  | [optional] 
**ContentOperation** | Pointer to [**StructsSupportContentOperation**](StructsSupportContentOperation.md) |  | [optional] 
**ContentState** | Pointer to **string** |  | [optional] 
**CreationTime** | Pointer to **time.Time** |  | [optional] 
**Creator** | Pointer to **string** |  | [optional] 
**CreatorName** | Pointer to **string** | CreatorName is Creator resolved to a person — \&quot;First Last\&quot;, else the email, else the raw id. Read-only, filled by the staff list/detail handlers so the cockpit shows who opened the ticket rather than an opaque identity.user id. | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**DueTime** | Pointer to **time.Time** |  | [optional] 
**GithubIssueNumber** | Pointer to **int32** | GithubIssueNumber is the number of the GitHub issue behind the ticket, which the internal console shows in place of the ticket&#39;s UUID. Staff responses only; absent until the issue exists. | [optional] 
**Id** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**OrganizationId** | Pointer to **string** |  | [optional] 
**OrganizationName** | Pointer to **string** | OrganizationName is OrganizationID resolved to the customer&#39;s name, for the same reason: the cross-org cockpit would otherwise render an opaque id per row. | [optional] 
**Priority** | Pointer to [**SupportTicketPriority**](SupportTicketPriority.md) |  | [optional] 
**ProductManagerId** | Pointer to **NullableString** |  | [optional] 
**ProductManagerName** | Pointer to **NullableString** |  | [optional] 
**SprintNumber** | Pointer to **NullableInt32** |  | [optional] 
**Status** | Pointer to [**SupportTicketStatus**](SupportTicketStatus.md) |  | [optional] 
**SyncState** | Pointer to **string** |  | [optional] 
**Tags** | Pointer to **[]string** | Tags are the ticket&#39;s lowercase labels ([a-z0-9-]), mirrored from/to the GitHub issue&#39;s labels and cached on the index for filtering. Nil/empty when the ticket has no tags. | [optional] 
**TaskType** | Pointer to [**SupportTicketTaskType**](SupportTicketTaskType.md) |  | [optional] 
**WatcherNames** | Pointer to **[]string** | WatcherNames is Watchers resolved to people, positionally aligned with Watchers — each entry is \&quot;First Last\&quot;, else the email, else the raw id when it resolves to nobody. Read-only, filled by the same staff list/detail name batch as AssigneeName so the cockpit&#39;s Watcher column renders people rather than opaque user ids. Nil/empty when the ticket has no watchers. | [optional] 
**Watchers** | Pointer to **[]string** |  | [optional] 

## Methods

### NewSupportTicket

`func NewSupportTicket() *SupportTicket`

NewSupportTicket instantiates a new SupportTicket object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSupportTicketWithDefaults

`func NewSupportTicketWithDefaults() *SupportTicket`

NewSupportTicketWithDefaults instantiates a new SupportTicket object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAssignee

`func (o *SupportTicket) GetAssignee() string`

GetAssignee returns the Assignee field if non-nil, zero value otherwise.

### GetAssigneeOk

`func (o *SupportTicket) GetAssigneeOk() (*string, bool)`

GetAssigneeOk returns a tuple with the Assignee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssignee

`func (o *SupportTicket) SetAssignee(v string)`

SetAssignee sets Assignee field to given value.

### HasAssignee

`func (o *SupportTicket) HasAssignee() bool`

HasAssignee returns a boolean if a field has been set.

### GetAssigneeName

`func (o *SupportTicket) GetAssigneeName() string`

GetAssigneeName returns the AssigneeName field if non-nil, zero value otherwise.

### GetAssigneeNameOk

`func (o *SupportTicket) GetAssigneeNameOk() (*string, bool)`

GetAssigneeNameOk returns a tuple with the AssigneeName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssigneeName

`func (o *SupportTicket) SetAssigneeName(v string)`

SetAssigneeName sets AssigneeName field to given value.

### HasAssigneeName

`func (o *SupportTicket) HasAssigneeName() bool`

HasAssigneeName returns a boolean if a field has been set.

### GetAttachments

`func (o *SupportTicket) GetAttachments() []SupportTicketAttachment`

GetAttachments returns the Attachments field if non-nil, zero value otherwise.

### GetAttachmentsOk

`func (o *SupportTicket) GetAttachmentsOk() (*[]SupportTicketAttachment, bool)`

GetAttachmentsOk returns a tuple with the Attachments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttachments

`func (o *SupportTicket) SetAttachments(v []SupportTicketAttachment)`

SetAttachments sets Attachments field to given value.

### HasAttachments

`func (o *SupportTicket) HasAttachments() bool`

HasAttachments returns a boolean if a field has been set.

### GetCloseTime

`func (o *SupportTicket) GetCloseTime() time.Time`

GetCloseTime returns the CloseTime field if non-nil, zero value otherwise.

### GetCloseTimeOk

`func (o *SupportTicket) GetCloseTimeOk() (*time.Time, bool)`

GetCloseTimeOk returns a tuple with the CloseTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloseTime

`func (o *SupportTicket) SetCloseTime(v time.Time)`

SetCloseTime sets CloseTime field to given value.

### HasCloseTime

`func (o *SupportTicket) HasCloseTime() bool`

HasCloseTime returns a boolean if a field has been set.

### GetComments

`func (o *SupportTicket) GetComments() []SupportTicketComment`

GetComments returns the Comments field if non-nil, zero value otherwise.

### GetCommentsOk

`func (o *SupportTicket) GetCommentsOk() (*[]SupportTicketComment, bool)`

GetCommentsOk returns a tuple with the Comments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComments

`func (o *SupportTicket) SetComments(v []SupportTicketComment)`

SetComments sets Comments field to given value.

### HasComments

`func (o *SupportTicket) HasComments() bool`

HasComments returns a boolean if a field has been set.

### GetContentErrorCode

`func (o *SupportTicket) GetContentErrorCode() string`

GetContentErrorCode returns the ContentErrorCode field if non-nil, zero value otherwise.

### GetContentErrorCodeOk

`func (o *SupportTicket) GetContentErrorCodeOk() (*string, bool)`

GetContentErrorCodeOk returns a tuple with the ContentErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentErrorCode

`func (o *SupportTicket) SetContentErrorCode(v string)`

SetContentErrorCode sets ContentErrorCode field to given value.

### HasContentErrorCode

`func (o *SupportTicket) HasContentErrorCode() bool`

HasContentErrorCode returns a boolean if a field has been set.

### GetContentOperation

`func (o *SupportTicket) GetContentOperation() StructsSupportContentOperation`

GetContentOperation returns the ContentOperation field if non-nil, zero value otherwise.

### GetContentOperationOk

`func (o *SupportTicket) GetContentOperationOk() (*StructsSupportContentOperation, bool)`

GetContentOperationOk returns a tuple with the ContentOperation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentOperation

`func (o *SupportTicket) SetContentOperation(v StructsSupportContentOperation)`

SetContentOperation sets ContentOperation field to given value.

### HasContentOperation

`func (o *SupportTicket) HasContentOperation() bool`

HasContentOperation returns a boolean if a field has been set.

### GetContentState

`func (o *SupportTicket) GetContentState() string`

GetContentState returns the ContentState field if non-nil, zero value otherwise.

### GetContentStateOk

`func (o *SupportTicket) GetContentStateOk() (*string, bool)`

GetContentStateOk returns a tuple with the ContentState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentState

`func (o *SupportTicket) SetContentState(v string)`

SetContentState sets ContentState field to given value.

### HasContentState

`func (o *SupportTicket) HasContentState() bool`

HasContentState returns a boolean if a field has been set.

### GetCreationTime

`func (o *SupportTicket) GetCreationTime() time.Time`

GetCreationTime returns the CreationTime field if non-nil, zero value otherwise.

### GetCreationTimeOk

`func (o *SupportTicket) GetCreationTimeOk() (*time.Time, bool)`

GetCreationTimeOk returns a tuple with the CreationTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationTime

`func (o *SupportTicket) SetCreationTime(v time.Time)`

SetCreationTime sets CreationTime field to given value.

### HasCreationTime

`func (o *SupportTicket) HasCreationTime() bool`

HasCreationTime returns a boolean if a field has been set.

### GetCreator

`func (o *SupportTicket) GetCreator() string`

GetCreator returns the Creator field if non-nil, zero value otherwise.

### GetCreatorOk

`func (o *SupportTicket) GetCreatorOk() (*string, bool)`

GetCreatorOk returns a tuple with the Creator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreator

`func (o *SupportTicket) SetCreator(v string)`

SetCreator sets Creator field to given value.

### HasCreator

`func (o *SupportTicket) HasCreator() bool`

HasCreator returns a boolean if a field has been set.

### GetCreatorName

`func (o *SupportTicket) GetCreatorName() string`

GetCreatorName returns the CreatorName field if non-nil, zero value otherwise.

### GetCreatorNameOk

`func (o *SupportTicket) GetCreatorNameOk() (*string, bool)`

GetCreatorNameOk returns a tuple with the CreatorName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatorName

`func (o *SupportTicket) SetCreatorName(v string)`

SetCreatorName sets CreatorName field to given value.

### HasCreatorName

`func (o *SupportTicket) HasCreatorName() bool`

HasCreatorName returns a boolean if a field has been set.

### GetDescription

`func (o *SupportTicket) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *SupportTicket) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *SupportTicket) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *SupportTicket) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetDueTime

`func (o *SupportTicket) GetDueTime() time.Time`

GetDueTime returns the DueTime field if non-nil, zero value otherwise.

### GetDueTimeOk

`func (o *SupportTicket) GetDueTimeOk() (*time.Time, bool)`

GetDueTimeOk returns a tuple with the DueTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDueTime

`func (o *SupportTicket) SetDueTime(v time.Time)`

SetDueTime sets DueTime field to given value.

### HasDueTime

`func (o *SupportTicket) HasDueTime() bool`

HasDueTime returns a boolean if a field has been set.

### GetGithubIssueNumber

`func (o *SupportTicket) GetGithubIssueNumber() int32`

GetGithubIssueNumber returns the GithubIssueNumber field if non-nil, zero value otherwise.

### GetGithubIssueNumberOk

`func (o *SupportTicket) GetGithubIssueNumberOk() (*int32, bool)`

GetGithubIssueNumberOk returns a tuple with the GithubIssueNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGithubIssueNumber

`func (o *SupportTicket) SetGithubIssueNumber(v int32)`

SetGithubIssueNumber sets GithubIssueNumber field to given value.

### HasGithubIssueNumber

`func (o *SupportTicket) HasGithubIssueNumber() bool`

HasGithubIssueNumber returns a boolean if a field has been set.

### GetId

`func (o *SupportTicket) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SupportTicket) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SupportTicket) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SupportTicket) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *SupportTicket) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SupportTicket) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SupportTicket) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SupportTicket) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOrganizationId

`func (o *SupportTicket) GetOrganizationId() string`

GetOrganizationId returns the OrganizationId field if non-nil, zero value otherwise.

### GetOrganizationIdOk

`func (o *SupportTicket) GetOrganizationIdOk() (*string, bool)`

GetOrganizationIdOk returns a tuple with the OrganizationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationId

`func (o *SupportTicket) SetOrganizationId(v string)`

SetOrganizationId sets OrganizationId field to given value.

### HasOrganizationId

`func (o *SupportTicket) HasOrganizationId() bool`

HasOrganizationId returns a boolean if a field has been set.

### GetOrganizationName

`func (o *SupportTicket) GetOrganizationName() string`

GetOrganizationName returns the OrganizationName field if non-nil, zero value otherwise.

### GetOrganizationNameOk

`func (o *SupportTicket) GetOrganizationNameOk() (*string, bool)`

GetOrganizationNameOk returns a tuple with the OrganizationName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationName

`func (o *SupportTicket) SetOrganizationName(v string)`

SetOrganizationName sets OrganizationName field to given value.

### HasOrganizationName

`func (o *SupportTicket) HasOrganizationName() bool`

HasOrganizationName returns a boolean if a field has been set.

### GetPriority

`func (o *SupportTicket) GetPriority() SupportTicketPriority`

GetPriority returns the Priority field if non-nil, zero value otherwise.

### GetPriorityOk

`func (o *SupportTicket) GetPriorityOk() (*SupportTicketPriority, bool)`

GetPriorityOk returns a tuple with the Priority field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriority

`func (o *SupportTicket) SetPriority(v SupportTicketPriority)`

SetPriority sets Priority field to given value.

### HasPriority

`func (o *SupportTicket) HasPriority() bool`

HasPriority returns a boolean if a field has been set.

### GetProductManagerId

`func (o *SupportTicket) GetProductManagerId() string`

GetProductManagerId returns the ProductManagerId field if non-nil, zero value otherwise.

### GetProductManagerIdOk

`func (o *SupportTicket) GetProductManagerIdOk() (*string, bool)`

GetProductManagerIdOk returns a tuple with the ProductManagerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductManagerId

`func (o *SupportTicket) SetProductManagerId(v string)`

SetProductManagerId sets ProductManagerId field to given value.

### HasProductManagerId

`func (o *SupportTicket) HasProductManagerId() bool`

HasProductManagerId returns a boolean if a field has been set.

### SetProductManagerIdNil

`func (o *SupportTicket) SetProductManagerIdNil(b bool)`

 SetProductManagerIdNil sets the value for ProductManagerId to be an explicit nil

### UnsetProductManagerId
`func (o *SupportTicket) UnsetProductManagerId()`

UnsetProductManagerId ensures that no value is present for ProductManagerId, not even an explicit nil
### GetProductManagerName

`func (o *SupportTicket) GetProductManagerName() string`

GetProductManagerName returns the ProductManagerName field if non-nil, zero value otherwise.

### GetProductManagerNameOk

`func (o *SupportTicket) GetProductManagerNameOk() (*string, bool)`

GetProductManagerNameOk returns a tuple with the ProductManagerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductManagerName

`func (o *SupportTicket) SetProductManagerName(v string)`

SetProductManagerName sets ProductManagerName field to given value.

### HasProductManagerName

`func (o *SupportTicket) HasProductManagerName() bool`

HasProductManagerName returns a boolean if a field has been set.

### SetProductManagerNameNil

`func (o *SupportTicket) SetProductManagerNameNil(b bool)`

 SetProductManagerNameNil sets the value for ProductManagerName to be an explicit nil

### UnsetProductManagerName
`func (o *SupportTicket) UnsetProductManagerName()`

UnsetProductManagerName ensures that no value is present for ProductManagerName, not even an explicit nil
### GetSprintNumber

`func (o *SupportTicket) GetSprintNumber() int32`

GetSprintNumber returns the SprintNumber field if non-nil, zero value otherwise.

### GetSprintNumberOk

`func (o *SupportTicket) GetSprintNumberOk() (*int32, bool)`

GetSprintNumberOk returns a tuple with the SprintNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSprintNumber

`func (o *SupportTicket) SetSprintNumber(v int32)`

SetSprintNumber sets SprintNumber field to given value.

### HasSprintNumber

`func (o *SupportTicket) HasSprintNumber() bool`

HasSprintNumber returns a boolean if a field has been set.

### SetSprintNumberNil

`func (o *SupportTicket) SetSprintNumberNil(b bool)`

 SetSprintNumberNil sets the value for SprintNumber to be an explicit nil

### UnsetSprintNumber
`func (o *SupportTicket) UnsetSprintNumber()`

UnsetSprintNumber ensures that no value is present for SprintNumber, not even an explicit nil
### GetStatus

`func (o *SupportTicket) GetStatus() SupportTicketStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *SupportTicket) GetStatusOk() (*SupportTicketStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *SupportTicket) SetStatus(v SupportTicketStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *SupportTicket) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetSyncState

`func (o *SupportTicket) GetSyncState() string`

GetSyncState returns the SyncState field if non-nil, zero value otherwise.

### GetSyncStateOk

`func (o *SupportTicket) GetSyncStateOk() (*string, bool)`

GetSyncStateOk returns a tuple with the SyncState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSyncState

`func (o *SupportTicket) SetSyncState(v string)`

SetSyncState sets SyncState field to given value.

### HasSyncState

`func (o *SupportTicket) HasSyncState() bool`

HasSyncState returns a boolean if a field has been set.

### GetTags

`func (o *SupportTicket) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *SupportTicket) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *SupportTicket) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *SupportTicket) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetTaskType

`func (o *SupportTicket) GetTaskType() SupportTicketTaskType`

GetTaskType returns the TaskType field if non-nil, zero value otherwise.

### GetTaskTypeOk

`func (o *SupportTicket) GetTaskTypeOk() (*SupportTicketTaskType, bool)`

GetTaskTypeOk returns a tuple with the TaskType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaskType

`func (o *SupportTicket) SetTaskType(v SupportTicketTaskType)`

SetTaskType sets TaskType field to given value.

### HasTaskType

`func (o *SupportTicket) HasTaskType() bool`

HasTaskType returns a boolean if a field has been set.

### GetWatcherNames

`func (o *SupportTicket) GetWatcherNames() []string`

GetWatcherNames returns the WatcherNames field if non-nil, zero value otherwise.

### GetWatcherNamesOk

`func (o *SupportTicket) GetWatcherNamesOk() (*[]string, bool)`

GetWatcherNamesOk returns a tuple with the WatcherNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWatcherNames

`func (o *SupportTicket) SetWatcherNames(v []string)`

SetWatcherNames sets WatcherNames field to given value.

### HasWatcherNames

`func (o *SupportTicket) HasWatcherNames() bool`

HasWatcherNames returns a boolean if a field has been set.

### GetWatchers

`func (o *SupportTicket) GetWatchers() []string`

GetWatchers returns the Watchers field if non-nil, zero value otherwise.

### GetWatchersOk

`func (o *SupportTicket) GetWatchersOk() (*[]string, bool)`

GetWatchersOk returns a tuple with the Watchers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWatchers

`func (o *SupportTicket) SetWatchers(v []string)`

SetWatchers sets Watchers field to given value.

### HasWatchers

`func (o *SupportTicket) HasWatchers() bool`

HasWatchers returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


