# OpeningExplorerBroadcasts

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Opening** | [**NullableOpeningExplorerOpening**](OpeningExplorerOpening.md) |  | 
**White** | **int32** |  | 
**Draws** | **int32** |  | 
**Black** | **int32** |  | 
**Moves** | [**[]OpeningExplorerBroadcastsMovesInner**](OpeningExplorerBroadcastsMovesInner.md) |  | 
**TopGames** | [**[]OpeningExplorerBroadcastsTopGamesInner**](OpeningExplorerBroadcastsTopGamesInner.md) |  | 
**RecentGames** | [**[]OpeningExplorerBroadcastsTopGamesInner**](OpeningExplorerBroadcastsTopGamesInner.md) |  | 
**History** | Pointer to [**[]OpeningExplorerLichessHistoryInner**](OpeningExplorerLichessHistoryInner.md) | Only with &#x60;history&#x3D;true&#x60; | [optional] 

## Methods

### NewOpeningExplorerBroadcasts

`func NewOpeningExplorerBroadcasts(opening NullableOpeningExplorerOpening, white int32, draws int32, black int32, moves []OpeningExplorerBroadcastsMovesInner, topGames []OpeningExplorerBroadcastsTopGamesInner, recentGames []OpeningExplorerBroadcastsTopGamesInner, ) *OpeningExplorerBroadcasts`

NewOpeningExplorerBroadcasts instantiates a new OpeningExplorerBroadcasts object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpeningExplorerBroadcastsWithDefaults

`func NewOpeningExplorerBroadcastsWithDefaults() *OpeningExplorerBroadcasts`

NewOpeningExplorerBroadcastsWithDefaults instantiates a new OpeningExplorerBroadcasts object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOpening

`func (o *OpeningExplorerBroadcasts) GetOpening() OpeningExplorerOpening`

GetOpening returns the Opening field if non-nil, zero value otherwise.

### GetOpeningOk

`func (o *OpeningExplorerBroadcasts) GetOpeningOk() (*OpeningExplorerOpening, bool)`

GetOpeningOk returns a tuple with the Opening field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpening

`func (o *OpeningExplorerBroadcasts) SetOpening(v OpeningExplorerOpening)`

SetOpening sets Opening field to given value.


### SetOpeningNil

`func (o *OpeningExplorerBroadcasts) SetOpeningNil(b bool)`

 SetOpeningNil sets the value for Opening to be an explicit nil

### UnsetOpening
`func (o *OpeningExplorerBroadcasts) UnsetOpening()`

UnsetOpening ensures that no value is present for Opening, not even an explicit nil
### GetWhite

`func (o *OpeningExplorerBroadcasts) GetWhite() int32`

GetWhite returns the White field if non-nil, zero value otherwise.

### GetWhiteOk

`func (o *OpeningExplorerBroadcasts) GetWhiteOk() (*int32, bool)`

GetWhiteOk returns a tuple with the White field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWhite

`func (o *OpeningExplorerBroadcasts) SetWhite(v int32)`

SetWhite sets White field to given value.


### GetDraws

`func (o *OpeningExplorerBroadcasts) GetDraws() int32`

GetDraws returns the Draws field if non-nil, zero value otherwise.

### GetDrawsOk

`func (o *OpeningExplorerBroadcasts) GetDrawsOk() (*int32, bool)`

GetDrawsOk returns a tuple with the Draws field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDraws

`func (o *OpeningExplorerBroadcasts) SetDraws(v int32)`

SetDraws sets Draws field to given value.


### GetBlack

`func (o *OpeningExplorerBroadcasts) GetBlack() int32`

GetBlack returns the Black field if non-nil, zero value otherwise.

### GetBlackOk

`func (o *OpeningExplorerBroadcasts) GetBlackOk() (*int32, bool)`

GetBlackOk returns a tuple with the Black field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlack

`func (o *OpeningExplorerBroadcasts) SetBlack(v int32)`

SetBlack sets Black field to given value.


### GetMoves

`func (o *OpeningExplorerBroadcasts) GetMoves() []OpeningExplorerBroadcastsMovesInner`

GetMoves returns the Moves field if non-nil, zero value otherwise.

### GetMovesOk

`func (o *OpeningExplorerBroadcasts) GetMovesOk() (*[]OpeningExplorerBroadcastsMovesInner, bool)`

GetMovesOk returns a tuple with the Moves field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMoves

`func (o *OpeningExplorerBroadcasts) SetMoves(v []OpeningExplorerBroadcastsMovesInner)`

SetMoves sets Moves field to given value.


### GetTopGames

`func (o *OpeningExplorerBroadcasts) GetTopGames() []OpeningExplorerBroadcastsTopGamesInner`

GetTopGames returns the TopGames field if non-nil, zero value otherwise.

### GetTopGamesOk

`func (o *OpeningExplorerBroadcasts) GetTopGamesOk() (*[]OpeningExplorerBroadcastsTopGamesInner, bool)`

GetTopGamesOk returns a tuple with the TopGames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTopGames

`func (o *OpeningExplorerBroadcasts) SetTopGames(v []OpeningExplorerBroadcastsTopGamesInner)`

SetTopGames sets TopGames field to given value.


### GetRecentGames

`func (o *OpeningExplorerBroadcasts) GetRecentGames() []OpeningExplorerBroadcastsTopGamesInner`

GetRecentGames returns the RecentGames field if non-nil, zero value otherwise.

### GetRecentGamesOk

`func (o *OpeningExplorerBroadcasts) GetRecentGamesOk() (*[]OpeningExplorerBroadcastsTopGamesInner, bool)`

GetRecentGamesOk returns a tuple with the RecentGames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecentGames

`func (o *OpeningExplorerBroadcasts) SetRecentGames(v []OpeningExplorerBroadcastsTopGamesInner)`

SetRecentGames sets RecentGames field to given value.


### GetHistory

`func (o *OpeningExplorerBroadcasts) GetHistory() []OpeningExplorerLichessHistoryInner`

GetHistory returns the History field if non-nil, zero value otherwise.

### GetHistoryOk

`func (o *OpeningExplorerBroadcasts) GetHistoryOk() (*[]OpeningExplorerLichessHistoryInner, bool)`

GetHistoryOk returns a tuple with the History field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHistory

`func (o *OpeningExplorerBroadcasts) SetHistory(v []OpeningExplorerLichessHistoryInner)`

SetHistory sets History field to given value.

### HasHistory

`func (o *OpeningExplorerBroadcasts) HasHistory() bool`

HasHistory returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


