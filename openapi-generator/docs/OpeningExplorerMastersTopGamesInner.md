# OpeningExplorerMastersTopGamesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Url** | **string** | Path of the game on lichess.org, &#x60;/import/master/{id}/white&#x60; | 
**Winner** | [**NullableGameColor**](GameColor.md) |  | 
**White** | [**OpeningExplorerGamePlayer**](OpeningExplorerGamePlayer.md) |  | 
**Black** | [**OpeningExplorerGamePlayer**](OpeningExplorerGamePlayer.md) |  | 
**Year** | **int32** |  | 
**Month** | **NullableString** | Month of the game, if known | 
**Event** | Pointer to **NullableString** | Event tag of the game, null if unknown | [optional] 
**Site** | Pointer to **NullableString** | Site tag of the game, null if unknown | [optional] 
**Round** | Pointer to **NullableString** | Round tag of the game, null if unknown | [optional] 
**Uci** | **string** |  | 

## Methods

### NewOpeningExplorerMastersTopGamesInner

`func NewOpeningExplorerMastersTopGamesInner(id string, url string, winner NullableGameColor, white OpeningExplorerGamePlayer, black OpeningExplorerGamePlayer, year int32, month NullableString, uci string, ) *OpeningExplorerMastersTopGamesInner`

NewOpeningExplorerMastersTopGamesInner instantiates a new OpeningExplorerMastersTopGamesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpeningExplorerMastersTopGamesInnerWithDefaults

`func NewOpeningExplorerMastersTopGamesInnerWithDefaults() *OpeningExplorerMastersTopGamesInner`

NewOpeningExplorerMastersTopGamesInnerWithDefaults instantiates a new OpeningExplorerMastersTopGamesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *OpeningExplorerMastersTopGamesInner) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OpeningExplorerMastersTopGamesInner) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OpeningExplorerMastersTopGamesInner) SetId(v string)`

SetId sets Id field to given value.


### GetUrl

`func (o *OpeningExplorerMastersTopGamesInner) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *OpeningExplorerMastersTopGamesInner) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *OpeningExplorerMastersTopGamesInner) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetWinner

`func (o *OpeningExplorerMastersTopGamesInner) GetWinner() GameColor`

GetWinner returns the Winner field if non-nil, zero value otherwise.

### GetWinnerOk

`func (o *OpeningExplorerMastersTopGamesInner) GetWinnerOk() (*GameColor, bool)`

GetWinnerOk returns a tuple with the Winner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWinner

`func (o *OpeningExplorerMastersTopGamesInner) SetWinner(v GameColor)`

SetWinner sets Winner field to given value.


### SetWinnerNil

`func (o *OpeningExplorerMastersTopGamesInner) SetWinnerNil(b bool)`

 SetWinnerNil sets the value for Winner to be an explicit nil

### UnsetWinner
`func (o *OpeningExplorerMastersTopGamesInner) UnsetWinner()`

UnsetWinner ensures that no value is present for Winner, not even an explicit nil
### GetWhite

`func (o *OpeningExplorerMastersTopGamesInner) GetWhite() OpeningExplorerGamePlayer`

GetWhite returns the White field if non-nil, zero value otherwise.

### GetWhiteOk

`func (o *OpeningExplorerMastersTopGamesInner) GetWhiteOk() (*OpeningExplorerGamePlayer, bool)`

GetWhiteOk returns a tuple with the White field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWhite

`func (o *OpeningExplorerMastersTopGamesInner) SetWhite(v OpeningExplorerGamePlayer)`

SetWhite sets White field to given value.


### GetBlack

`func (o *OpeningExplorerMastersTopGamesInner) GetBlack() OpeningExplorerGamePlayer`

GetBlack returns the Black field if non-nil, zero value otherwise.

### GetBlackOk

`func (o *OpeningExplorerMastersTopGamesInner) GetBlackOk() (*OpeningExplorerGamePlayer, bool)`

GetBlackOk returns a tuple with the Black field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlack

`func (o *OpeningExplorerMastersTopGamesInner) SetBlack(v OpeningExplorerGamePlayer)`

SetBlack sets Black field to given value.


### GetYear

`func (o *OpeningExplorerMastersTopGamesInner) GetYear() int32`

GetYear returns the Year field if non-nil, zero value otherwise.

### GetYearOk

`func (o *OpeningExplorerMastersTopGamesInner) GetYearOk() (*int32, bool)`

GetYearOk returns a tuple with the Year field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetYear

`func (o *OpeningExplorerMastersTopGamesInner) SetYear(v int32)`

SetYear sets Year field to given value.


### GetMonth

`func (o *OpeningExplorerMastersTopGamesInner) GetMonth() string`

GetMonth returns the Month field if non-nil, zero value otherwise.

### GetMonthOk

`func (o *OpeningExplorerMastersTopGamesInner) GetMonthOk() (*string, bool)`

GetMonthOk returns a tuple with the Month field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonth

`func (o *OpeningExplorerMastersTopGamesInner) SetMonth(v string)`

SetMonth sets Month field to given value.


### SetMonthNil

`func (o *OpeningExplorerMastersTopGamesInner) SetMonthNil(b bool)`

 SetMonthNil sets the value for Month to be an explicit nil

### UnsetMonth
`func (o *OpeningExplorerMastersTopGamesInner) UnsetMonth()`

UnsetMonth ensures that no value is present for Month, not even an explicit nil
### GetEvent

`func (o *OpeningExplorerMastersTopGamesInner) GetEvent() string`

GetEvent returns the Event field if non-nil, zero value otherwise.

### GetEventOk

`func (o *OpeningExplorerMastersTopGamesInner) GetEventOk() (*string, bool)`

GetEventOk returns a tuple with the Event field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvent

`func (o *OpeningExplorerMastersTopGamesInner) SetEvent(v string)`

SetEvent sets Event field to given value.

### HasEvent

`func (o *OpeningExplorerMastersTopGamesInner) HasEvent() bool`

HasEvent returns a boolean if a field has been set.

### SetEventNil

`func (o *OpeningExplorerMastersTopGamesInner) SetEventNil(b bool)`

 SetEventNil sets the value for Event to be an explicit nil

### UnsetEvent
`func (o *OpeningExplorerMastersTopGamesInner) UnsetEvent()`

UnsetEvent ensures that no value is present for Event, not even an explicit nil
### GetSite

`func (o *OpeningExplorerMastersTopGamesInner) GetSite() string`

GetSite returns the Site field if non-nil, zero value otherwise.

### GetSiteOk

`func (o *OpeningExplorerMastersTopGamesInner) GetSiteOk() (*string, bool)`

GetSiteOk returns a tuple with the Site field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSite

`func (o *OpeningExplorerMastersTopGamesInner) SetSite(v string)`

SetSite sets Site field to given value.

### HasSite

`func (o *OpeningExplorerMastersTopGamesInner) HasSite() bool`

HasSite returns a boolean if a field has been set.

### SetSiteNil

`func (o *OpeningExplorerMastersTopGamesInner) SetSiteNil(b bool)`

 SetSiteNil sets the value for Site to be an explicit nil

### UnsetSite
`func (o *OpeningExplorerMastersTopGamesInner) UnsetSite()`

UnsetSite ensures that no value is present for Site, not even an explicit nil
### GetRound

`func (o *OpeningExplorerMastersTopGamesInner) GetRound() string`

GetRound returns the Round field if non-nil, zero value otherwise.

### GetRoundOk

`func (o *OpeningExplorerMastersTopGamesInner) GetRoundOk() (*string, bool)`

GetRoundOk returns a tuple with the Round field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRound

`func (o *OpeningExplorerMastersTopGamesInner) SetRound(v string)`

SetRound sets Round field to given value.

### HasRound

`func (o *OpeningExplorerMastersTopGamesInner) HasRound() bool`

HasRound returns a boolean if a field has been set.

### SetRoundNil

`func (o *OpeningExplorerMastersTopGamesInner) SetRoundNil(b bool)`

 SetRoundNil sets the value for Round to be an explicit nil

### UnsetRound
`func (o *OpeningExplorerMastersTopGamesInner) UnsetRound()`

UnsetRound ensures that no value is present for Round, not even an explicit nil
### GetUci

`func (o *OpeningExplorerMastersTopGamesInner) GetUci() string`

GetUci returns the Uci field if non-nil, zero value otherwise.

### GetUciOk

`func (o *OpeningExplorerMastersTopGamesInner) GetUciOk() (*string, bool)`

GetUciOk returns a tuple with the Uci field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUci

`func (o *OpeningExplorerMastersTopGamesInner) SetUci(v string)`

SetUci sets Uci field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


