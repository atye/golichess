# OpeningExplorerMastersGame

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

## Methods

### NewOpeningExplorerMastersGame

`func NewOpeningExplorerMastersGame(id string, url string, winner NullableGameColor, white OpeningExplorerGamePlayer, black OpeningExplorerGamePlayer, year int32, month NullableString, ) *OpeningExplorerMastersGame`

NewOpeningExplorerMastersGame instantiates a new OpeningExplorerMastersGame object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpeningExplorerMastersGameWithDefaults

`func NewOpeningExplorerMastersGameWithDefaults() *OpeningExplorerMastersGame`

NewOpeningExplorerMastersGameWithDefaults instantiates a new OpeningExplorerMastersGame object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *OpeningExplorerMastersGame) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OpeningExplorerMastersGame) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OpeningExplorerMastersGame) SetId(v string)`

SetId sets Id field to given value.


### GetUrl

`func (o *OpeningExplorerMastersGame) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *OpeningExplorerMastersGame) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *OpeningExplorerMastersGame) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetWinner

`func (o *OpeningExplorerMastersGame) GetWinner() GameColor`

GetWinner returns the Winner field if non-nil, zero value otherwise.

### GetWinnerOk

`func (o *OpeningExplorerMastersGame) GetWinnerOk() (*GameColor, bool)`

GetWinnerOk returns a tuple with the Winner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWinner

`func (o *OpeningExplorerMastersGame) SetWinner(v GameColor)`

SetWinner sets Winner field to given value.


### SetWinnerNil

`func (o *OpeningExplorerMastersGame) SetWinnerNil(b bool)`

 SetWinnerNil sets the value for Winner to be an explicit nil

### UnsetWinner
`func (o *OpeningExplorerMastersGame) UnsetWinner()`

UnsetWinner ensures that no value is present for Winner, not even an explicit nil
### GetWhite

`func (o *OpeningExplorerMastersGame) GetWhite() OpeningExplorerGamePlayer`

GetWhite returns the White field if non-nil, zero value otherwise.

### GetWhiteOk

`func (o *OpeningExplorerMastersGame) GetWhiteOk() (*OpeningExplorerGamePlayer, bool)`

GetWhiteOk returns a tuple with the White field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWhite

`func (o *OpeningExplorerMastersGame) SetWhite(v OpeningExplorerGamePlayer)`

SetWhite sets White field to given value.


### GetBlack

`func (o *OpeningExplorerMastersGame) GetBlack() OpeningExplorerGamePlayer`

GetBlack returns the Black field if non-nil, zero value otherwise.

### GetBlackOk

`func (o *OpeningExplorerMastersGame) GetBlackOk() (*OpeningExplorerGamePlayer, bool)`

GetBlackOk returns a tuple with the Black field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlack

`func (o *OpeningExplorerMastersGame) SetBlack(v OpeningExplorerGamePlayer)`

SetBlack sets Black field to given value.


### GetYear

`func (o *OpeningExplorerMastersGame) GetYear() int32`

GetYear returns the Year field if non-nil, zero value otherwise.

### GetYearOk

`func (o *OpeningExplorerMastersGame) GetYearOk() (*int32, bool)`

GetYearOk returns a tuple with the Year field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetYear

`func (o *OpeningExplorerMastersGame) SetYear(v int32)`

SetYear sets Year field to given value.


### GetMonth

`func (o *OpeningExplorerMastersGame) GetMonth() string`

GetMonth returns the Month field if non-nil, zero value otherwise.

### GetMonthOk

`func (o *OpeningExplorerMastersGame) GetMonthOk() (*string, bool)`

GetMonthOk returns a tuple with the Month field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonth

`func (o *OpeningExplorerMastersGame) SetMonth(v string)`

SetMonth sets Month field to given value.


### SetMonthNil

`func (o *OpeningExplorerMastersGame) SetMonthNil(b bool)`

 SetMonthNil sets the value for Month to be an explicit nil

### UnsetMonth
`func (o *OpeningExplorerMastersGame) UnsetMonth()`

UnsetMonth ensures that no value is present for Month, not even an explicit nil
### GetEvent

`func (o *OpeningExplorerMastersGame) GetEvent() string`

GetEvent returns the Event field if non-nil, zero value otherwise.

### GetEventOk

`func (o *OpeningExplorerMastersGame) GetEventOk() (*string, bool)`

GetEventOk returns a tuple with the Event field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvent

`func (o *OpeningExplorerMastersGame) SetEvent(v string)`

SetEvent sets Event field to given value.

### HasEvent

`func (o *OpeningExplorerMastersGame) HasEvent() bool`

HasEvent returns a boolean if a field has been set.

### SetEventNil

`func (o *OpeningExplorerMastersGame) SetEventNil(b bool)`

 SetEventNil sets the value for Event to be an explicit nil

### UnsetEvent
`func (o *OpeningExplorerMastersGame) UnsetEvent()`

UnsetEvent ensures that no value is present for Event, not even an explicit nil
### GetSite

`func (o *OpeningExplorerMastersGame) GetSite() string`

GetSite returns the Site field if non-nil, zero value otherwise.

### GetSiteOk

`func (o *OpeningExplorerMastersGame) GetSiteOk() (*string, bool)`

GetSiteOk returns a tuple with the Site field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSite

`func (o *OpeningExplorerMastersGame) SetSite(v string)`

SetSite sets Site field to given value.

### HasSite

`func (o *OpeningExplorerMastersGame) HasSite() bool`

HasSite returns a boolean if a field has been set.

### SetSiteNil

`func (o *OpeningExplorerMastersGame) SetSiteNil(b bool)`

 SetSiteNil sets the value for Site to be an explicit nil

### UnsetSite
`func (o *OpeningExplorerMastersGame) UnsetSite()`

UnsetSite ensures that no value is present for Site, not even an explicit nil
### GetRound

`func (o *OpeningExplorerMastersGame) GetRound() string`

GetRound returns the Round field if non-nil, zero value otherwise.

### GetRoundOk

`func (o *OpeningExplorerMastersGame) GetRoundOk() (*string, bool)`

GetRoundOk returns a tuple with the Round field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRound

`func (o *OpeningExplorerMastersGame) SetRound(v string)`

SetRound sets Round field to given value.

### HasRound

`func (o *OpeningExplorerMastersGame) HasRound() bool`

HasRound returns a boolean if a field has been set.

### SetRoundNil

`func (o *OpeningExplorerMastersGame) SetRoundNil(b bool)`

 SetRoundNil sets the value for Round to be an explicit nil

### UnsetRound
`func (o *OpeningExplorerMastersGame) UnsetRound()`

UnsetRound ensures that no value is present for Round, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


