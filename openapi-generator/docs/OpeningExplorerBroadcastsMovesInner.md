# OpeningExplorerBroadcastsMovesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Uci** | **string** |  | 
**San** | **string** |  | 
**AverageRating** | Pointer to **int32** | Average rating of the players making the move, unless &#x60;player&#x60; is given | [optional] 
**AverageOpponentRating** | Pointer to **int32** | Average rating of the opponents of &#x60;player&#x60;, if given | [optional] 
**Performance** | Pointer to **int32** | Performance rating of &#x60;player&#x60;, if given | [optional] 
**White** | **int32** |  | 
**Draws** | **int32** |  | 
**Black** | **int32** |  | 
**Game** | [**NullableOpeningExplorerBroadcastsGame**](OpeningExplorerBroadcastsGame.md) |  | 
**Opening** | [**NullableOpeningExplorerOpening**](OpeningExplorerOpening.md) |  | 

## Methods

### NewOpeningExplorerBroadcastsMovesInner

`func NewOpeningExplorerBroadcastsMovesInner(uci string, san string, white int32, draws int32, black int32, game NullableOpeningExplorerBroadcastsGame, opening NullableOpeningExplorerOpening, ) *OpeningExplorerBroadcastsMovesInner`

NewOpeningExplorerBroadcastsMovesInner instantiates a new OpeningExplorerBroadcastsMovesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpeningExplorerBroadcastsMovesInnerWithDefaults

`func NewOpeningExplorerBroadcastsMovesInnerWithDefaults() *OpeningExplorerBroadcastsMovesInner`

NewOpeningExplorerBroadcastsMovesInnerWithDefaults instantiates a new OpeningExplorerBroadcastsMovesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUci

`func (o *OpeningExplorerBroadcastsMovesInner) GetUci() string`

GetUci returns the Uci field if non-nil, zero value otherwise.

### GetUciOk

`func (o *OpeningExplorerBroadcastsMovesInner) GetUciOk() (*string, bool)`

GetUciOk returns a tuple with the Uci field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUci

`func (o *OpeningExplorerBroadcastsMovesInner) SetUci(v string)`

SetUci sets Uci field to given value.


### GetSan

`func (o *OpeningExplorerBroadcastsMovesInner) GetSan() string`

GetSan returns the San field if non-nil, zero value otherwise.

### GetSanOk

`func (o *OpeningExplorerBroadcastsMovesInner) GetSanOk() (*string, bool)`

GetSanOk returns a tuple with the San field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSan

`func (o *OpeningExplorerBroadcastsMovesInner) SetSan(v string)`

SetSan sets San field to given value.


### GetAverageRating

`func (o *OpeningExplorerBroadcastsMovesInner) GetAverageRating() int32`

GetAverageRating returns the AverageRating field if non-nil, zero value otherwise.

### GetAverageRatingOk

`func (o *OpeningExplorerBroadcastsMovesInner) GetAverageRatingOk() (*int32, bool)`

GetAverageRatingOk returns a tuple with the AverageRating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAverageRating

`func (o *OpeningExplorerBroadcastsMovesInner) SetAverageRating(v int32)`

SetAverageRating sets AverageRating field to given value.

### HasAverageRating

`func (o *OpeningExplorerBroadcastsMovesInner) HasAverageRating() bool`

HasAverageRating returns a boolean if a field has been set.

### GetAverageOpponentRating

`func (o *OpeningExplorerBroadcastsMovesInner) GetAverageOpponentRating() int32`

GetAverageOpponentRating returns the AverageOpponentRating field if non-nil, zero value otherwise.

### GetAverageOpponentRatingOk

`func (o *OpeningExplorerBroadcastsMovesInner) GetAverageOpponentRatingOk() (*int32, bool)`

GetAverageOpponentRatingOk returns a tuple with the AverageOpponentRating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAverageOpponentRating

`func (o *OpeningExplorerBroadcastsMovesInner) SetAverageOpponentRating(v int32)`

SetAverageOpponentRating sets AverageOpponentRating field to given value.

### HasAverageOpponentRating

`func (o *OpeningExplorerBroadcastsMovesInner) HasAverageOpponentRating() bool`

HasAverageOpponentRating returns a boolean if a field has been set.

### GetPerformance

`func (o *OpeningExplorerBroadcastsMovesInner) GetPerformance() int32`

GetPerformance returns the Performance field if non-nil, zero value otherwise.

### GetPerformanceOk

`func (o *OpeningExplorerBroadcastsMovesInner) GetPerformanceOk() (*int32, bool)`

GetPerformanceOk returns a tuple with the Performance field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPerformance

`func (o *OpeningExplorerBroadcastsMovesInner) SetPerformance(v int32)`

SetPerformance sets Performance field to given value.

### HasPerformance

`func (o *OpeningExplorerBroadcastsMovesInner) HasPerformance() bool`

HasPerformance returns a boolean if a field has been set.

### GetWhite

`func (o *OpeningExplorerBroadcastsMovesInner) GetWhite() int32`

GetWhite returns the White field if non-nil, zero value otherwise.

### GetWhiteOk

`func (o *OpeningExplorerBroadcastsMovesInner) GetWhiteOk() (*int32, bool)`

GetWhiteOk returns a tuple with the White field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWhite

`func (o *OpeningExplorerBroadcastsMovesInner) SetWhite(v int32)`

SetWhite sets White field to given value.


### GetDraws

`func (o *OpeningExplorerBroadcastsMovesInner) GetDraws() int32`

GetDraws returns the Draws field if non-nil, zero value otherwise.

### GetDrawsOk

`func (o *OpeningExplorerBroadcastsMovesInner) GetDrawsOk() (*int32, bool)`

GetDrawsOk returns a tuple with the Draws field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDraws

`func (o *OpeningExplorerBroadcastsMovesInner) SetDraws(v int32)`

SetDraws sets Draws field to given value.


### GetBlack

`func (o *OpeningExplorerBroadcastsMovesInner) GetBlack() int32`

GetBlack returns the Black field if non-nil, zero value otherwise.

### GetBlackOk

`func (o *OpeningExplorerBroadcastsMovesInner) GetBlackOk() (*int32, bool)`

GetBlackOk returns a tuple with the Black field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlack

`func (o *OpeningExplorerBroadcastsMovesInner) SetBlack(v int32)`

SetBlack sets Black field to given value.


### GetGame

`func (o *OpeningExplorerBroadcastsMovesInner) GetGame() OpeningExplorerBroadcastsGame`

GetGame returns the Game field if non-nil, zero value otherwise.

### GetGameOk

`func (o *OpeningExplorerBroadcastsMovesInner) GetGameOk() (*OpeningExplorerBroadcastsGame, bool)`

GetGameOk returns a tuple with the Game field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGame

`func (o *OpeningExplorerBroadcastsMovesInner) SetGame(v OpeningExplorerBroadcastsGame)`

SetGame sets Game field to given value.


### SetGameNil

`func (o *OpeningExplorerBroadcastsMovesInner) SetGameNil(b bool)`

 SetGameNil sets the value for Game to be an explicit nil

### UnsetGame
`func (o *OpeningExplorerBroadcastsMovesInner) UnsetGame()`

UnsetGame ensures that no value is present for Game, not even an explicit nil
### GetOpening

`func (o *OpeningExplorerBroadcastsMovesInner) GetOpening() OpeningExplorerOpening`

GetOpening returns the Opening field if non-nil, zero value otherwise.

### GetOpeningOk

`func (o *OpeningExplorerBroadcastsMovesInner) GetOpeningOk() (*OpeningExplorerOpening, bool)`

GetOpeningOk returns a tuple with the Opening field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpening

`func (o *OpeningExplorerBroadcastsMovesInner) SetOpening(v OpeningExplorerOpening)`

SetOpening sets Opening field to given value.


### SetOpeningNil

`func (o *OpeningExplorerBroadcastsMovesInner) SetOpeningNil(b bool)`

 SetOpeningNil sets the value for Opening to be an explicit nil

### UnsetOpening
`func (o *OpeningExplorerBroadcastsMovesInner) UnsetOpening()`

UnsetOpening ensures that no value is present for Opening, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


