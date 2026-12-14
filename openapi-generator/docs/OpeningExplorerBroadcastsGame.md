# OpeningExplorerBroadcastsGame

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

## Methods

### NewOpeningExplorerBroadcastsGame

`func NewOpeningExplorerBroadcastsGame(url string, winner NullableGameColor, white OpeningExplorerBroadcastsGamePlayer, black OpeningExplorerBroadcastsGamePlayer, year int32, month NullableString, event NullableString, site NullableString, round NullableString, broadcastName string, ) *OpeningExplorerBroadcastsGame`

NewOpeningExplorerBroadcastsGame instantiates a new OpeningExplorerBroadcastsGame object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpeningExplorerBroadcastsGameWithDefaults

`func NewOpeningExplorerBroadcastsGameWithDefaults() *OpeningExplorerBroadcastsGame`

NewOpeningExplorerBroadcastsGameWithDefaults instantiates a new OpeningExplorerBroadcastsGame object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUrl

`func (o *OpeningExplorerBroadcastsGame) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *OpeningExplorerBroadcastsGame) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *OpeningExplorerBroadcastsGame) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetWinner

`func (o *OpeningExplorerBroadcastsGame) GetWinner() GameColor`

GetWinner returns the Winner field if non-nil, zero value otherwise.

### GetWinnerOk

`func (o *OpeningExplorerBroadcastsGame) GetWinnerOk() (*GameColor, bool)`

GetWinnerOk returns a tuple with the Winner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWinner

`func (o *OpeningExplorerBroadcastsGame) SetWinner(v GameColor)`

SetWinner sets Winner field to given value.


### SetWinnerNil

`func (o *OpeningExplorerBroadcastsGame) SetWinnerNil(b bool)`

 SetWinnerNil sets the value for Winner to be an explicit nil

### UnsetWinner
`func (o *OpeningExplorerBroadcastsGame) UnsetWinner()`

UnsetWinner ensures that no value is present for Winner, not even an explicit nil
### GetSpeed

`func (o *OpeningExplorerBroadcastsGame) GetSpeed() Speed`

GetSpeed returns the Speed field if non-nil, zero value otherwise.

### GetSpeedOk

`func (o *OpeningExplorerBroadcastsGame) GetSpeedOk() (*Speed, bool)`

GetSpeedOk returns a tuple with the Speed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpeed

`func (o *OpeningExplorerBroadcastsGame) SetSpeed(v Speed)`

SetSpeed sets Speed field to given value.

### HasSpeed

`func (o *OpeningExplorerBroadcastsGame) HasSpeed() bool`

HasSpeed returns a boolean if a field has been set.

### GetWhite

`func (o *OpeningExplorerBroadcastsGame) GetWhite() OpeningExplorerBroadcastsGamePlayer`

GetWhite returns the White field if non-nil, zero value otherwise.

### GetWhiteOk

`func (o *OpeningExplorerBroadcastsGame) GetWhiteOk() (*OpeningExplorerBroadcastsGamePlayer, bool)`

GetWhiteOk returns a tuple with the White field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWhite

`func (o *OpeningExplorerBroadcastsGame) SetWhite(v OpeningExplorerBroadcastsGamePlayer)`

SetWhite sets White field to given value.


### GetBlack

`func (o *OpeningExplorerBroadcastsGame) GetBlack() OpeningExplorerBroadcastsGamePlayer`

GetBlack returns the Black field if non-nil, zero value otherwise.

### GetBlackOk

`func (o *OpeningExplorerBroadcastsGame) GetBlackOk() (*OpeningExplorerBroadcastsGamePlayer, bool)`

GetBlackOk returns a tuple with the Black field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlack

`func (o *OpeningExplorerBroadcastsGame) SetBlack(v OpeningExplorerBroadcastsGamePlayer)`

SetBlack sets Black field to given value.


### GetYear

`func (o *OpeningExplorerBroadcastsGame) GetYear() int32`

GetYear returns the Year field if non-nil, zero value otherwise.

### GetYearOk

`func (o *OpeningExplorerBroadcastsGame) GetYearOk() (*int32, bool)`

GetYearOk returns a tuple with the Year field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetYear

`func (o *OpeningExplorerBroadcastsGame) SetYear(v int32)`

SetYear sets Year field to given value.


### GetMonth

`func (o *OpeningExplorerBroadcastsGame) GetMonth() string`

GetMonth returns the Month field if non-nil, zero value otherwise.

### GetMonthOk

`func (o *OpeningExplorerBroadcastsGame) GetMonthOk() (*string, bool)`

GetMonthOk returns a tuple with the Month field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonth

`func (o *OpeningExplorerBroadcastsGame) SetMonth(v string)`

SetMonth sets Month field to given value.


### SetMonthNil

`func (o *OpeningExplorerBroadcastsGame) SetMonthNil(b bool)`

 SetMonthNil sets the value for Month to be an explicit nil

### UnsetMonth
`func (o *OpeningExplorerBroadcastsGame) UnsetMonth()`

UnsetMonth ensures that no value is present for Month, not even an explicit nil
### GetEvent

`func (o *OpeningExplorerBroadcastsGame) GetEvent() string`

GetEvent returns the Event field if non-nil, zero value otherwise.

### GetEventOk

`func (o *OpeningExplorerBroadcastsGame) GetEventOk() (*string, bool)`

GetEventOk returns a tuple with the Event field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvent

`func (o *OpeningExplorerBroadcastsGame) SetEvent(v string)`

SetEvent sets Event field to given value.


### SetEventNil

`func (o *OpeningExplorerBroadcastsGame) SetEventNil(b bool)`

 SetEventNil sets the value for Event to be an explicit nil

### UnsetEvent
`func (o *OpeningExplorerBroadcastsGame) UnsetEvent()`

UnsetEvent ensures that no value is present for Event, not even an explicit nil
### GetSite

`func (o *OpeningExplorerBroadcastsGame) GetSite() string`

GetSite returns the Site field if non-nil, zero value otherwise.

### GetSiteOk

`func (o *OpeningExplorerBroadcastsGame) GetSiteOk() (*string, bool)`

GetSiteOk returns a tuple with the Site field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSite

`func (o *OpeningExplorerBroadcastsGame) SetSite(v string)`

SetSite sets Site field to given value.


### SetSiteNil

`func (o *OpeningExplorerBroadcastsGame) SetSiteNil(b bool)`

 SetSiteNil sets the value for Site to be an explicit nil

### UnsetSite
`func (o *OpeningExplorerBroadcastsGame) UnsetSite()`

UnsetSite ensures that no value is present for Site, not even an explicit nil
### GetRound

`func (o *OpeningExplorerBroadcastsGame) GetRound() string`

GetRound returns the Round field if non-nil, zero value otherwise.

### GetRoundOk

`func (o *OpeningExplorerBroadcastsGame) GetRoundOk() (*string, bool)`

GetRoundOk returns a tuple with the Round field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRound

`func (o *OpeningExplorerBroadcastsGame) SetRound(v string)`

SetRound sets Round field to given value.


### SetRoundNil

`func (o *OpeningExplorerBroadcastsGame) SetRoundNil(b bool)`

 SetRoundNil sets the value for Round to be an explicit nil

### UnsetRound
`func (o *OpeningExplorerBroadcastsGame) UnsetRound()`

UnsetRound ensures that no value is present for Round, not even an explicit nil
### GetBroadcastName

`func (o *OpeningExplorerBroadcastsGame) GetBroadcastName() string`

GetBroadcastName returns the BroadcastName field if non-nil, zero value otherwise.

### GetBroadcastNameOk

`func (o *OpeningExplorerBroadcastsGame) GetBroadcastNameOk() (*string, bool)`

GetBroadcastNameOk returns a tuple with the BroadcastName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBroadcastName

`func (o *OpeningExplorerBroadcastsGame) SetBroadcastName(v string)`

SetBroadcastName sets BroadcastName field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


