# OpeningExplorerBroadcastsGamePlayer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** |  | 
**Title** | Pointer to **string** | Title of the player, if any | [optional] 
**FideId** | Pointer to **int32** | FIDE id of the player, if known | [optional] 
**Rating** | **NullableInt32** | Rating of the player, if known (mostly FIDE ratings) | 

## Methods

### NewOpeningExplorerBroadcastsGamePlayer

`func NewOpeningExplorerBroadcastsGamePlayer(name string, rating NullableInt32, ) *OpeningExplorerBroadcastsGamePlayer`

NewOpeningExplorerBroadcastsGamePlayer instantiates a new OpeningExplorerBroadcastsGamePlayer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpeningExplorerBroadcastsGamePlayerWithDefaults

`func NewOpeningExplorerBroadcastsGamePlayerWithDefaults() *OpeningExplorerBroadcastsGamePlayer`

NewOpeningExplorerBroadcastsGamePlayerWithDefaults instantiates a new OpeningExplorerBroadcastsGamePlayer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *OpeningExplorerBroadcastsGamePlayer) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OpeningExplorerBroadcastsGamePlayer) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OpeningExplorerBroadcastsGamePlayer) SetName(v string)`

SetName sets Name field to given value.


### GetTitle

`func (o *OpeningExplorerBroadcastsGamePlayer) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *OpeningExplorerBroadcastsGamePlayer) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *OpeningExplorerBroadcastsGamePlayer) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *OpeningExplorerBroadcastsGamePlayer) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetFideId

`func (o *OpeningExplorerBroadcastsGamePlayer) GetFideId() int32`

GetFideId returns the FideId field if non-nil, zero value otherwise.

### GetFideIdOk

`func (o *OpeningExplorerBroadcastsGamePlayer) GetFideIdOk() (*int32, bool)`

GetFideIdOk returns a tuple with the FideId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFideId

`func (o *OpeningExplorerBroadcastsGamePlayer) SetFideId(v int32)`

SetFideId sets FideId field to given value.

### HasFideId

`func (o *OpeningExplorerBroadcastsGamePlayer) HasFideId() bool`

HasFideId returns a boolean if a field has been set.

### GetRating

`func (o *OpeningExplorerBroadcastsGamePlayer) GetRating() int32`

GetRating returns the Rating field if non-nil, zero value otherwise.

### GetRatingOk

`func (o *OpeningExplorerBroadcastsGamePlayer) GetRatingOk() (*int32, bool)`

GetRatingOk returns a tuple with the Rating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRating

`func (o *OpeningExplorerBroadcastsGamePlayer) SetRating(v int32)`

SetRating sets Rating field to given value.


### SetRatingNil

`func (o *OpeningExplorerBroadcastsGamePlayer) SetRatingNil(b bool)`

 SetRatingNil sets the value for Rating to be an explicit nil

### UnsetRating
`func (o *OpeningExplorerBroadcastsGamePlayer) UnsetRating()`

UnsetRating ensures that no value is present for Rating, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


