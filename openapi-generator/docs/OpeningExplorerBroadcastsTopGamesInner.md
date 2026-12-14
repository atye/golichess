# OpeningExplorerBroadcastsTopGamesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Url** | **string** |  | 
**Winner** | [**NullableGameColor**](GameColor.md) |  | 
**Speed** | Pointer to [**Speed**](Speed.md) | Speed, if it could be determined from the broadcast | [optional] 
**White** | [**OpeningExplorerBroadcastsGamePlayer**](OpeningExplorerBroadcastsGamePlayer.md) |  | 
**Black** | [**OpeningExplorerBroadcastsGamePlayer**](OpeningExplorerBroadcastsGamePlayer.md) |  | 
**Year** | **int32** |  | 
**Month** | **NullableString** | Month of the game, if known | 
**Event** | **NullableString** | Event tag of the game, null if unknown | 
**Site** | **NullableString** | Site tag of the game, null if unknown | 
**Round** | **NullableString** | Round tag of the game, null if unknown | 
**BroadcastName** | **string** | Name of the broadcast | 
**Uci** | **string** |  | 

## Methods

### NewOpeningExplorerBroadcastsTopGamesInner

`func NewOpeningExplorerBroadcastsTopGamesInner(url string, winner NullableGameColor, white OpeningExplorerBroadcastsGamePlayer, black OpeningExplorerBroadcastsGamePlayer, year int32, month NullableString, event NullableString, site NullableString, round NullableString, broadcastName string, uci string, ) *OpeningExplorerBroadcastsTopGamesInner`

NewOpeningExplorerBroadcastsTopGamesInner instantiates a new OpeningExplorerBroadcastsTopGamesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpeningExplorerBroadcastsTopGamesInnerWithDefaults

`func NewOpeningExplorerBroadcastsTopGamesInnerWithDefaults() *OpeningExplorerBroadcastsTopGamesInner`

NewOpeningExplorerBroadcastsTopGamesInnerWithDefaults instantiates a new OpeningExplorerBroadcastsTopGamesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUrl

`func (o *OpeningExplorerBroadcastsTopGamesInner) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *OpeningExplorerBroadcastsTopGamesInner) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *OpeningExplorerBroadcastsTopGamesInner) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetWinner

`func (o *OpeningExplorerBroadcastsTopGamesInner) GetWinner() GameColor`

GetWinner returns the Winner field if non-nil, zero value otherwise.

### GetWinnerOk

`func (o *OpeningExplorerBroadcastsTopGamesInner) GetWinnerOk() (*GameColor, bool)`

GetWinnerOk returns a tuple with the Winner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWinner

`func (o *OpeningExplorerBroadcastsTopGamesInner) SetWinner(v GameColor)`

SetWinner sets Winner field to given value.


### SetWinnerNil

`func (o *OpeningExplorerBroadcastsTopGamesInner) SetWinnerNil(b bool)`

 SetWinnerNil sets the value for Winner to be an explicit nil

### UnsetWinner
`func (o *OpeningExplorerBroadcastsTopGamesInner) UnsetWinner()`

UnsetWinner ensures that no value is present for Winner, not even an explicit nil
### GetSpeed

`func (o *OpeningExplorerBroadcastsTopGamesInner) GetSpeed() Speed`

GetSpeed returns the Speed field if non-nil, zero value otherwise.

### GetSpeedOk

`func (o *OpeningExplorerBroadcastsTopGamesInner) GetSpeedOk() (*Speed, bool)`

GetSpeedOk returns a tuple with the Speed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpeed

`func (o *OpeningExplorerBroadcastsTopGamesInner) SetSpeed(v Speed)`

SetSpeed sets Speed field to given value.

### HasSpeed

`func (o *OpeningExplorerBroadcastsTopGamesInner) HasSpeed() bool`

HasSpeed returns a boolean if a field has been set.

### GetWhite

`func (o *OpeningExplorerBroadcastsTopGamesInner) GetWhite() OpeningExplorerBroadcastsGamePlayer`

GetWhite returns the White field if non-nil, zero value otherwise.

### GetWhiteOk

`func (o *OpeningExplorerBroadcastsTopGamesInner) GetWhiteOk() (*OpeningExplorerBroadcastsGamePlayer, bool)`

GetWhiteOk returns a tuple with the White field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWhite

`func (o *OpeningExplorerBroadcastsTopGamesInner) SetWhite(v OpeningExplorerBroadcastsGamePlayer)`

SetWhite sets White field to given value.


### GetBlack

`func (o *OpeningExplorerBroadcastsTopGamesInner) GetBlack() OpeningExplorerBroadcastsGamePlayer`

GetBlack returns the Black field if non-nil, zero value otherwise.

### GetBlackOk

`func (o *OpeningExplorerBroadcastsTopGamesInner) GetBlackOk() (*OpeningExplorerBroadcastsGamePlayer, bool)`

GetBlackOk returns a tuple with the Black field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlack

`func (o *OpeningExplorerBroadcastsTopGamesInner) SetBlack(v OpeningExplorerBroadcastsGamePlayer)`

SetBlack sets Black field to given value.


### GetYear

`func (o *OpeningExplorerBroadcastsTopGamesInner) GetYear() int32`

GetYear returns the Year field if non-nil, zero value otherwise.

### GetYearOk

`func (o *OpeningExplorerBroadcastsTopGamesInner) GetYearOk() (*int32, bool)`

GetYearOk returns a tuple with the Year field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetYear

`func (o *OpeningExplorerBroadcastsTopGamesInner) SetYear(v int32)`

SetYear sets Year field to given value.


### GetMonth

`func (o *OpeningExplorerBroadcastsTopGamesInner) GetMonth() string`

GetMonth returns the Month field if non-nil, zero value otherwise.

### GetMonthOk

`func (o *OpeningExplorerBroadcastsTopGamesInner) GetMonthOk() (*string, bool)`

GetMonthOk returns a tuple with the Month field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonth

`func (o *OpeningExplorerBroadcastsTopGamesInner) SetMonth(v string)`

SetMonth sets Month field to given value.


### SetMonthNil

`func (o *OpeningExplorerBroadcastsTopGamesInner) SetMonthNil(b bool)`

 SetMonthNil sets the value for Month to be an explicit nil

### UnsetMonth
`func (o *OpeningExplorerBroadcastsTopGamesInner) UnsetMonth()`

UnsetMonth ensures that no value is present for Month, not even an explicit nil
### GetEvent

`func (o *OpeningExplorerBroadcastsTopGamesInner) GetEvent() string`

GetEvent returns the Event field if non-nil, zero value otherwise.

### GetEventOk

`func (o *OpeningExplorerBroadcastsTopGamesInner) GetEventOk() (*string, bool)`

GetEventOk returns a tuple with the Event field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvent

`func (o *OpeningExplorerBroadcastsTopGamesInner) SetEvent(v string)`

SetEvent sets Event field to given value.


### SetEventNil

`func (o *OpeningExplorerBroadcastsTopGamesInner) SetEventNil(b bool)`

 SetEventNil sets the value for Event to be an explicit nil

### UnsetEvent
`func (o *OpeningExplorerBroadcastsTopGamesInner) UnsetEvent()`

UnsetEvent ensures that no value is present for Event, not even an explicit nil
### GetSite

`func (o *OpeningExplorerBroadcastsTopGamesInner) GetSite() string`

GetSite returns the Site field if non-nil, zero value otherwise.

### GetSiteOk

`func (o *OpeningExplorerBroadcastsTopGamesInner) GetSiteOk() (*string, bool)`

GetSiteOk returns a tuple with the Site field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSite

`func (o *OpeningExplorerBroadcastsTopGamesInner) SetSite(v string)`

SetSite sets Site field to given value.


### SetSiteNil

`func (o *OpeningExplorerBroadcastsTopGamesInner) SetSiteNil(b bool)`

 SetSiteNil sets the value for Site to be an explicit nil

### UnsetSite
`func (o *OpeningExplorerBroadcastsTopGamesInner) UnsetSite()`

UnsetSite ensures that no value is present for Site, not even an explicit nil
### GetRound

`func (o *OpeningExplorerBroadcastsTopGamesInner) GetRound() string`

GetRound returns the Round field if non-nil, zero value otherwise.

### GetRoundOk

`func (o *OpeningExplorerBroadcastsTopGamesInner) GetRoundOk() (*string, bool)`

GetRoundOk returns a tuple with the Round field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRound

`func (o *OpeningExplorerBroadcastsTopGamesInner) SetRound(v string)`

SetRound sets Round field to given value.


### SetRoundNil

`func (o *OpeningExplorerBroadcastsTopGamesInner) SetRoundNil(b bool)`

 SetRoundNil sets the value for Round to be an explicit nil

### UnsetRound
`func (o *OpeningExplorerBroadcastsTopGamesInner) UnsetRound()`

UnsetRound ensures that no value is present for Round, not even an explicit nil
### GetBroadcastName

`func (o *OpeningExplorerBroadcastsTopGamesInner) GetBroadcastName() string`

GetBroadcastName returns the BroadcastName field if non-nil, zero value otherwise.

### GetBroadcastNameOk

`func (o *OpeningExplorerBroadcastsTopGamesInner) GetBroadcastNameOk() (*string, bool)`

GetBroadcastNameOk returns a tuple with the BroadcastName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBroadcastName

`func (o *OpeningExplorerBroadcastsTopGamesInner) SetBroadcastName(v string)`

SetBroadcastName sets BroadcastName field to given value.


### GetUci

`func (o *OpeningExplorerBroadcastsTopGamesInner) GetUci() string`

GetUci returns the Uci field if non-nil, zero value otherwise.

### GetUciOk

`func (o *OpeningExplorerBroadcastsTopGamesInner) GetUciOk() (*string, bool)`

GetUciOk returns a tuple with the Uci field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUci

`func (o *OpeningExplorerBroadcastsTopGamesInner) SetUci(v string)`

SetUci sets Uci field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


