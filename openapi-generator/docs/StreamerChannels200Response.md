# StreamerChannels200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The user ID of the streamer | 
**Tier** | **int32** | The homepage featuring tier of the streamer | 
**Twitch** | Pointer to **string** | The Twitch user ID. Absent if the streamer has no Twitch channel. | [optional] 
**Youtube** | Pointer to **string** | The YouTube channel ID. Absent if the streamer has no YouTube channel. | [optional] 

## Methods

### NewStreamerChannels200Response

`func NewStreamerChannels200Response(id string, tier int32, ) *StreamerChannels200Response`

NewStreamerChannels200Response instantiates a new StreamerChannels200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStreamerChannels200ResponseWithDefaults

`func NewStreamerChannels200ResponseWithDefaults() *StreamerChannels200Response`

NewStreamerChannels200ResponseWithDefaults instantiates a new StreamerChannels200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *StreamerChannels200Response) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *StreamerChannels200Response) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *StreamerChannels200Response) SetId(v string)`

SetId sets Id field to given value.


### GetTier

`func (o *StreamerChannels200Response) GetTier() int32`

GetTier returns the Tier field if non-nil, zero value otherwise.

### GetTierOk

`func (o *StreamerChannels200Response) GetTierOk() (*int32, bool)`

GetTierOk returns a tuple with the Tier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTier

`func (o *StreamerChannels200Response) SetTier(v int32)`

SetTier sets Tier field to given value.


### GetTwitch

`func (o *StreamerChannels200Response) GetTwitch() string`

GetTwitch returns the Twitch field if non-nil, zero value otherwise.

### GetTwitchOk

`func (o *StreamerChannels200Response) GetTwitchOk() (*string, bool)`

GetTwitchOk returns a tuple with the Twitch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTwitch

`func (o *StreamerChannels200Response) SetTwitch(v string)`

SetTwitch sets Twitch field to given value.

### HasTwitch

`func (o *StreamerChannels200Response) HasTwitch() bool`

HasTwitch returns a boolean if a field has been set.

### GetYoutube

`func (o *StreamerChannels200Response) GetYoutube() string`

GetYoutube returns the Youtube field if non-nil, zero value otherwise.

### GetYoutubeOk

`func (o *StreamerChannels200Response) GetYoutubeOk() (*string, bool)`

GetYoutubeOk returns a tuple with the Youtube field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetYoutube

`func (o *StreamerChannels200Response) SetYoutube(v string)`

SetYoutube sets Youtube field to given value.

### HasYoutube

`func (o *StreamerChannels200Response) HasYoutube() bool`

HasYoutube returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


