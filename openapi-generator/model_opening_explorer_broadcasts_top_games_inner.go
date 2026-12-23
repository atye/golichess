/*
Lichess.org API reference

# Introduction Welcome to the reference for the Lichess API! Lichess is free/libre, open-source chess server powered by volunteers and donations. - Get help in the [Lichess Discord channel](https://discord.gg/lichess) - API demo app with OAuth2 login and gameplay: [source](https://github.com/lichess-org/api-demo) / [demo](https://lichess-org.github.io/api-demo/) - API UI app with OAuth2 login and endpoint forms: [source](https://github.com/lichess-org/api-ui) / [website](https://lichess.org/api/ui) - [Contribute to this documentation on Github](https://github.com/lichess-org/api) - Check out [Lichess widgets to embed in your website](https://lichess.org/developers) - [Download all Lichess rated games](https://database.lichess.org/) - [Download all Lichess puzzles with themes, ratings and votes](https://database.lichess.org/#puzzles) - [Download all evaluated positions](https://database.lichess.org/#evals)  ## Endpoint All requests go to `https://lichess.org` (unless otherwise specified).  ## Clients - [Python general API](https://github.com/lichess-org/berserk) - [MicroPython general API](https://github.com/mkomon/uberserk) - [Python general API - async](https://pypi.org/project/async-lichess-sdk) - [Python Lichess Bot](https://github.com/lichess-bot-devs/lichess-bot) - [Python Board API for Certabo](https://github.com/haklein/certabo-lichess) - [Java general API](https://github.com/tors42/chariot) - [JavaScript & TypeScript general API](https://github.com/devjiwonchoi/equine) - [Rust general API](https://github.com/obazin/litchee) - [Go general API](https://github.com/Sstandby/lichess-go) - [LichessNET - C# API Wrapper](https://github.com/Rabergsel/LichessNET) - [.NET general API](https://github.com/Dblike/LichessSharp)  ## User-Agent header All requests going to lichess.org MUST include a `User-Agent` header with your website URL, or the name of your application, or a contact email. For example: `User-Agent: https://mychessapp.example.com/`. We'll use it to contact you in case of a problem, and to let you know about breaking changes to the API. Requests missing an appropriate `User-Agent` header may be rejected or rate limited.  ## Rate limiting All requests are rate limited using various strategies, to ensure the API remains responsive for everyone. Only make one request at a time. If you receive an HTTP response with a [429 status](https://en.wikipedia.org/wiki/List_of_HTTP_status_codes#429), you have exceded one of the rate limits. In most cases, waiting one minute before retrying will be sufficient, but some limits may require longer. Reduce your request frequency before retrying.  ## Streaming with ND-JSON Some API endpoints stream their responses as [Newline Delimited JSON a.k.a. **nd-json**](https://github.com/ndjson/ndjson-spec), with one JSON object per line.  Here's a [JavaScript utility function](https://gist.github.com/ornicar/a097406810939cf7be1df8ea30e94f3e) to help reading NDJSON streamed responses.  ## Authentication ### Which authentication method is right for me? [Read about the Lichess API authentication methods and code examples](https://github.com/lichess-org/api-demo/blob/master/example/README.md)  ### Personal Access Token Personal API access tokens allow you to quickly interact with Lichess API without going through an OAuth flow. - [Generate a personal access token](https://lichess.org/account/oauth/token) - `curl https://lichess.org/api/account -H \"Authorization: Bearer {token}\"` - [NodeJS example](https://github.com/lichess-org/api-demo/tree/master/example/oauth-personal-token)  ### Token Security - Keep your tokens secret. Do not share them in public repositories or public forums. - Your tokens can be used to make your account perform arbitrary actions (within the limits of the tokens' scope). You remain responsible for all activities on your account. - Do not hardcode tokens in your application's code. Use environment variables or a secure storage and ensure they are not shipped/exposed to users. Be especially careful that they are not included in frontend bundles or apps that are shipped to users. - If you suspect a token has been compromised, revoke it immediately.  To see your active tokens or revoke them, see [your Personal API access tokens](https://lichess.org/account/oauth/token).  ### Authorization Code Flow with PKCE The authorization code flow with PKCE allows your users to **login with Lichess**. Lichess supports unregistered and public clients (no client authentication, choose any unique client id). The only accepted code challenge method is `S256`. Access tokens are long-lived (expect one year), unless they are revoked. Refresh tokens are not supported.  See the [documentation for the OAuth endpoints](#tag/OAuth) or the [PKCE RFC](https://datatracker.ietf.org/doc/html/rfc7636#section-4) for a precise protocol description.  - [Demo app](https://lichess-org.github.io/api-demo/) - [Minimal client-side example](https://github.com/lichess-org/api-demo/tree/master/example/oauth-app) - [Flask/Python example](https://github.com/lakinwecker/lichess-oauth-flask) - [Java example](https://github.com/tors42/lichess-oauth-pkce-app) - [NodeJS Passport strategy to login with Lichess OAuth2](https://www.npmjs.com/package/passport-lichess)  #### Real life examples - [PyChess](https://github.com/gbtami/pychess-variants) ([source code](https://github.com/gbtami/pychess-variants)) - [Lichess4545](https://www.lichess4545.com/) ([source code](https://github.com/cyanfish/heltour)) - [English Chess Federation](https://ecf.octoknight.com/) - [mktour](https://mktour.org) ([source code](https://github.com/mkeverything/mktour))  ### Token format Access tokens and authorization codes match `^[A-Za-z0-9_]+$`. The length of tokens can be increased without notice. Make sure your application can handle at least 512 characters. By convention tokens have a recognizable prefix, but do not rely on this. 

API version: 2.0.190
Contact: contact@lichess.org
*/

// Code generated by OpenAPI Generator (https://openapi-generator.tech); DO NOT EDIT.

package openapigenerator

import (
	"encoding/json"
	"bytes"
	"fmt"
)

// checks if the OpeningExplorerBroadcastsTopGamesInner type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &OpeningExplorerBroadcastsTopGamesInner{}

// OpeningExplorerBroadcastsTopGamesInner struct for OpeningExplorerBroadcastsTopGamesInner
type OpeningExplorerBroadcastsTopGamesInner struct {
	Url string `json:"url"`
	Winner NullableGameColor `json:"winner"`
	// Speed, if it could be determined from the broadcast
	Speed *Speed `json:"speed,omitempty"`
	White OpeningExplorerBroadcastsGamePlayer `json:"white"`
	Black OpeningExplorerBroadcastsGamePlayer `json:"black"`
	Year int32 `json:"year"`
	// Month of the game, if known
	Month NullableString `json:"month"`
	// Event tag of the game, null if unknown
	Event NullableString `json:"event"`
	// Site tag of the game, null if unknown
	Site NullableString `json:"site"`
	// Round tag of the game, null if unknown
	Round NullableString `json:"round"`
	// Name of the broadcast
	BroadcastName string `json:"broadcastName"`
	Uci string `json:"uci"`
}

type _OpeningExplorerBroadcastsTopGamesInner OpeningExplorerBroadcastsTopGamesInner

// NewOpeningExplorerBroadcastsTopGamesInner instantiates a new OpeningExplorerBroadcastsTopGamesInner object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewOpeningExplorerBroadcastsTopGamesInner(url string, winner NullableGameColor, white OpeningExplorerBroadcastsGamePlayer, black OpeningExplorerBroadcastsGamePlayer, year int32, month NullableString, event NullableString, site NullableString, round NullableString, broadcastName string, uci string) *OpeningExplorerBroadcastsTopGamesInner {
	this := OpeningExplorerBroadcastsTopGamesInner{}
	this.Url = url
	this.Winner = winner
	this.White = white
	this.Black = black
	this.Year = year
	this.Month = month
	this.Event = event
	this.Site = site
	this.Round = round
	this.BroadcastName = broadcastName
	this.Uci = uci
	return &this
}

// NewOpeningExplorerBroadcastsTopGamesInnerWithDefaults instantiates a new OpeningExplorerBroadcastsTopGamesInner object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewOpeningExplorerBroadcastsTopGamesInnerWithDefaults() *OpeningExplorerBroadcastsTopGamesInner {
	this := OpeningExplorerBroadcastsTopGamesInner{}
	return &this
}

// GetUrl returns the Url field value
func (o *OpeningExplorerBroadcastsTopGamesInner) GetUrl() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Url
}

// GetUrlOk returns a tuple with the Url field value
// and a boolean to check if the value has been set.
func (o *OpeningExplorerBroadcastsTopGamesInner) GetUrlOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Url, true
}

// SetUrl sets field value
func (o *OpeningExplorerBroadcastsTopGamesInner) SetUrl(v string) {
	o.Url = v
}

// GetWinner returns the Winner field value
// If the value is explicit nil, the zero value for GameColor will be returned
func (o *OpeningExplorerBroadcastsTopGamesInner) GetWinner() GameColor {
	if o == nil || o.Winner.Get() == nil {
		var ret GameColor
		return ret
	}

	return *o.Winner.Get()
}

// GetWinnerOk returns a tuple with the Winner field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *OpeningExplorerBroadcastsTopGamesInner) GetWinnerOk() (*GameColor, bool) {
	if o == nil {
		return nil, false
	}
	return o.Winner.Get(), o.Winner.IsSet()
}

// SetWinner sets field value
func (o *OpeningExplorerBroadcastsTopGamesInner) SetWinner(v GameColor) {
	o.Winner.Set(&v)
}

// GetSpeed returns the Speed field value if set, zero value otherwise.
func (o *OpeningExplorerBroadcastsTopGamesInner) GetSpeed() Speed {
	if o == nil || IsNil(o.Speed) {
		var ret Speed
		return ret
	}
	return *o.Speed
}

// GetSpeedOk returns a tuple with the Speed field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OpeningExplorerBroadcastsTopGamesInner) GetSpeedOk() (*Speed, bool) {
	if o == nil || IsNil(o.Speed) {
		return nil, false
	}
	return o.Speed, true
}

// HasSpeed returns a boolean if a field has been set.
func (o *OpeningExplorerBroadcastsTopGamesInner) HasSpeed() bool {
	if o != nil && !IsNil(o.Speed) {
		return true
	}

	return false
}

// SetSpeed gets a reference to the given Speed and assigns it to the Speed field.
func (o *OpeningExplorerBroadcastsTopGamesInner) SetSpeed(v Speed) {
	o.Speed = &v
}

// GetWhite returns the White field value
func (o *OpeningExplorerBroadcastsTopGamesInner) GetWhite() OpeningExplorerBroadcastsGamePlayer {
	if o == nil {
		var ret OpeningExplorerBroadcastsGamePlayer
		return ret
	}

	return o.White
}

// GetWhiteOk returns a tuple with the White field value
// and a boolean to check if the value has been set.
func (o *OpeningExplorerBroadcastsTopGamesInner) GetWhiteOk() (*OpeningExplorerBroadcastsGamePlayer, bool) {
	if o == nil {
		return nil, false
	}
	return &o.White, true
}

// SetWhite sets field value
func (o *OpeningExplorerBroadcastsTopGamesInner) SetWhite(v OpeningExplorerBroadcastsGamePlayer) {
	o.White = v
}

// GetBlack returns the Black field value
func (o *OpeningExplorerBroadcastsTopGamesInner) GetBlack() OpeningExplorerBroadcastsGamePlayer {
	if o == nil {
		var ret OpeningExplorerBroadcastsGamePlayer
		return ret
	}

	return o.Black
}

// GetBlackOk returns a tuple with the Black field value
// and a boolean to check if the value has been set.
func (o *OpeningExplorerBroadcastsTopGamesInner) GetBlackOk() (*OpeningExplorerBroadcastsGamePlayer, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Black, true
}

// SetBlack sets field value
func (o *OpeningExplorerBroadcastsTopGamesInner) SetBlack(v OpeningExplorerBroadcastsGamePlayer) {
	o.Black = v
}

// GetYear returns the Year field value
func (o *OpeningExplorerBroadcastsTopGamesInner) GetYear() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Year
}

// GetYearOk returns a tuple with the Year field value
// and a boolean to check if the value has been set.
func (o *OpeningExplorerBroadcastsTopGamesInner) GetYearOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Year, true
}

// SetYear sets field value
func (o *OpeningExplorerBroadcastsTopGamesInner) SetYear(v int32) {
	o.Year = v
}

// GetMonth returns the Month field value
// If the value is explicit nil, the zero value for string will be returned
func (o *OpeningExplorerBroadcastsTopGamesInner) GetMonth() string {
	if o == nil || o.Month.Get() == nil {
		var ret string
		return ret
	}

	return *o.Month.Get()
}

// GetMonthOk returns a tuple with the Month field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *OpeningExplorerBroadcastsTopGamesInner) GetMonthOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Month.Get(), o.Month.IsSet()
}

// SetMonth sets field value
func (o *OpeningExplorerBroadcastsTopGamesInner) SetMonth(v string) {
	o.Month.Set(&v)
}

// GetEvent returns the Event field value
// If the value is explicit nil, the zero value for string will be returned
func (o *OpeningExplorerBroadcastsTopGamesInner) GetEvent() string {
	if o == nil || o.Event.Get() == nil {
		var ret string
		return ret
	}

	return *o.Event.Get()
}

// GetEventOk returns a tuple with the Event field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *OpeningExplorerBroadcastsTopGamesInner) GetEventOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Event.Get(), o.Event.IsSet()
}

// SetEvent sets field value
func (o *OpeningExplorerBroadcastsTopGamesInner) SetEvent(v string) {
	o.Event.Set(&v)
}

// GetSite returns the Site field value
// If the value is explicit nil, the zero value for string will be returned
func (o *OpeningExplorerBroadcastsTopGamesInner) GetSite() string {
	if o == nil || o.Site.Get() == nil {
		var ret string
		return ret
	}

	return *o.Site.Get()
}

// GetSiteOk returns a tuple with the Site field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *OpeningExplorerBroadcastsTopGamesInner) GetSiteOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Site.Get(), o.Site.IsSet()
}

// SetSite sets field value
func (o *OpeningExplorerBroadcastsTopGamesInner) SetSite(v string) {
	o.Site.Set(&v)
}

// GetRound returns the Round field value
// If the value is explicit nil, the zero value for string will be returned
func (o *OpeningExplorerBroadcastsTopGamesInner) GetRound() string {
	if o == nil || o.Round.Get() == nil {
		var ret string
		return ret
	}

	return *o.Round.Get()
}

// GetRoundOk returns a tuple with the Round field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *OpeningExplorerBroadcastsTopGamesInner) GetRoundOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Round.Get(), o.Round.IsSet()
}

// SetRound sets field value
func (o *OpeningExplorerBroadcastsTopGamesInner) SetRound(v string) {
	o.Round.Set(&v)
}

// GetBroadcastName returns the BroadcastName field value
func (o *OpeningExplorerBroadcastsTopGamesInner) GetBroadcastName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.BroadcastName
}

// GetBroadcastNameOk returns a tuple with the BroadcastName field value
// and a boolean to check if the value has been set.
func (o *OpeningExplorerBroadcastsTopGamesInner) GetBroadcastNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.BroadcastName, true
}

// SetBroadcastName sets field value
func (o *OpeningExplorerBroadcastsTopGamesInner) SetBroadcastName(v string) {
	o.BroadcastName = v
}

// GetUci returns the Uci field value
func (o *OpeningExplorerBroadcastsTopGamesInner) GetUci() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Uci
}

// GetUciOk returns a tuple with the Uci field value
// and a boolean to check if the value has been set.
func (o *OpeningExplorerBroadcastsTopGamesInner) GetUciOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Uci, true
}

// SetUci sets field value
func (o *OpeningExplorerBroadcastsTopGamesInner) SetUci(v string) {
	o.Uci = v
}

func (o OpeningExplorerBroadcastsTopGamesInner) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o OpeningExplorerBroadcastsTopGamesInner) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["url"] = o.Url
	toSerialize["winner"] = o.Winner.Get()
	if !IsNil(o.Speed) {
		toSerialize["speed"] = o.Speed
	}
	toSerialize["white"] = o.White
	toSerialize["black"] = o.Black
	toSerialize["year"] = o.Year
	toSerialize["month"] = o.Month.Get()
	toSerialize["event"] = o.Event.Get()
	toSerialize["site"] = o.Site.Get()
	toSerialize["round"] = o.Round.Get()
	toSerialize["broadcastName"] = o.BroadcastName
	toSerialize["uci"] = o.Uci
	return toSerialize, nil
}

func (o *OpeningExplorerBroadcastsTopGamesInner) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"url",
		"winner",
		"white",
		"black",
		"year",
		"month",
		"event",
		"site",
		"round",
		"broadcastName",
		"uci",
	}

	allProperties := make(map[string]interface{})

	err = json.Unmarshal(data, &allProperties)

	if err != nil {
		return err;
	}

	for _, requiredProperty := range(requiredProperties) {
		if _, exists := allProperties[requiredProperty]; !exists {
			return fmt.Errorf("no value given for required property %v", requiredProperty)
		}
	}

	varOpeningExplorerBroadcastsTopGamesInner := _OpeningExplorerBroadcastsTopGamesInner{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varOpeningExplorerBroadcastsTopGamesInner)

	if err != nil {
		return err
	}

	*o = OpeningExplorerBroadcastsTopGamesInner(varOpeningExplorerBroadcastsTopGamesInner)

	return err
}

type NullableOpeningExplorerBroadcastsTopGamesInner struct {
	value *OpeningExplorerBroadcastsTopGamesInner
	isSet bool
}

func (v NullableOpeningExplorerBroadcastsTopGamesInner) Get() *OpeningExplorerBroadcastsTopGamesInner {
	return v.value
}

func (v *NullableOpeningExplorerBroadcastsTopGamesInner) Set(val *OpeningExplorerBroadcastsTopGamesInner) {
	v.value = val
	v.isSet = true
}

func (v NullableOpeningExplorerBroadcastsTopGamesInner) IsSet() bool {
	return v.isSet
}

func (v *NullableOpeningExplorerBroadcastsTopGamesInner) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableOpeningExplorerBroadcastsTopGamesInner(val *OpeningExplorerBroadcastsTopGamesInner) *NullableOpeningExplorerBroadcastsTopGamesInner {
	return &NullableOpeningExplorerBroadcastsTopGamesInner{value: val, isSet: true}
}

func (v NullableOpeningExplorerBroadcastsTopGamesInner) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableOpeningExplorerBroadcastsTopGamesInner) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


