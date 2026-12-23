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

// checks if the OpeningExplorerBroadcastsMovesInner type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &OpeningExplorerBroadcastsMovesInner{}

// OpeningExplorerBroadcastsMovesInner struct for OpeningExplorerBroadcastsMovesInner
type OpeningExplorerBroadcastsMovesInner struct {
	Uci string `json:"uci"`
	San string `json:"san"`
	// Average rating of the players making the move, unless `player` is given
	AverageRating *int32 `json:"averageRating,omitempty"`
	// Average rating of the opponents of `player`, if given
	AverageOpponentRating *int32 `json:"averageOpponentRating,omitempty"`
	// Performance rating of `player`, if given
	Performance *int32 `json:"performance,omitempty"`
	White int32 `json:"white"`
	Draws int32 `json:"draws"`
	Black int32 `json:"black"`
	Game NullableOpeningExplorerBroadcastsGame `json:"game"`
	Opening NullableOpeningExplorerOpening `json:"opening"`
}

type _OpeningExplorerBroadcastsMovesInner OpeningExplorerBroadcastsMovesInner

// NewOpeningExplorerBroadcastsMovesInner instantiates a new OpeningExplorerBroadcastsMovesInner object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewOpeningExplorerBroadcastsMovesInner(uci string, san string, white int32, draws int32, black int32, game NullableOpeningExplorerBroadcastsGame, opening NullableOpeningExplorerOpening) *OpeningExplorerBroadcastsMovesInner {
	this := OpeningExplorerBroadcastsMovesInner{}
	this.Uci = uci
	this.San = san
	this.White = white
	this.Draws = draws
	this.Black = black
	this.Game = game
	this.Opening = opening
	return &this
}

// NewOpeningExplorerBroadcastsMovesInnerWithDefaults instantiates a new OpeningExplorerBroadcastsMovesInner object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewOpeningExplorerBroadcastsMovesInnerWithDefaults() *OpeningExplorerBroadcastsMovesInner {
	this := OpeningExplorerBroadcastsMovesInner{}
	return &this
}

// GetUci returns the Uci field value
func (o *OpeningExplorerBroadcastsMovesInner) GetUci() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Uci
}

// GetUciOk returns a tuple with the Uci field value
// and a boolean to check if the value has been set.
func (o *OpeningExplorerBroadcastsMovesInner) GetUciOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Uci, true
}

// SetUci sets field value
func (o *OpeningExplorerBroadcastsMovesInner) SetUci(v string) {
	o.Uci = v
}

// GetSan returns the San field value
func (o *OpeningExplorerBroadcastsMovesInner) GetSan() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.San
}

// GetSanOk returns a tuple with the San field value
// and a boolean to check if the value has been set.
func (o *OpeningExplorerBroadcastsMovesInner) GetSanOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.San, true
}

// SetSan sets field value
func (o *OpeningExplorerBroadcastsMovesInner) SetSan(v string) {
	o.San = v
}

// GetAverageRating returns the AverageRating field value if set, zero value otherwise.
func (o *OpeningExplorerBroadcastsMovesInner) GetAverageRating() int32 {
	if o == nil || IsNil(o.AverageRating) {
		var ret int32
		return ret
	}
	return *o.AverageRating
}

// GetAverageRatingOk returns a tuple with the AverageRating field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OpeningExplorerBroadcastsMovesInner) GetAverageRatingOk() (*int32, bool) {
	if o == nil || IsNil(o.AverageRating) {
		return nil, false
	}
	return o.AverageRating, true
}

// HasAverageRating returns a boolean if a field has been set.
func (o *OpeningExplorerBroadcastsMovesInner) HasAverageRating() bool {
	if o != nil && !IsNil(o.AverageRating) {
		return true
	}

	return false
}

// SetAverageRating gets a reference to the given int32 and assigns it to the AverageRating field.
func (o *OpeningExplorerBroadcastsMovesInner) SetAverageRating(v int32) {
	o.AverageRating = &v
}

// GetAverageOpponentRating returns the AverageOpponentRating field value if set, zero value otherwise.
func (o *OpeningExplorerBroadcastsMovesInner) GetAverageOpponentRating() int32 {
	if o == nil || IsNil(o.AverageOpponentRating) {
		var ret int32
		return ret
	}
	return *o.AverageOpponentRating
}

// GetAverageOpponentRatingOk returns a tuple with the AverageOpponentRating field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OpeningExplorerBroadcastsMovesInner) GetAverageOpponentRatingOk() (*int32, bool) {
	if o == nil || IsNil(o.AverageOpponentRating) {
		return nil, false
	}
	return o.AverageOpponentRating, true
}

// HasAverageOpponentRating returns a boolean if a field has been set.
func (o *OpeningExplorerBroadcastsMovesInner) HasAverageOpponentRating() bool {
	if o != nil && !IsNil(o.AverageOpponentRating) {
		return true
	}

	return false
}

// SetAverageOpponentRating gets a reference to the given int32 and assigns it to the AverageOpponentRating field.
func (o *OpeningExplorerBroadcastsMovesInner) SetAverageOpponentRating(v int32) {
	o.AverageOpponentRating = &v
}

// GetPerformance returns the Performance field value if set, zero value otherwise.
func (o *OpeningExplorerBroadcastsMovesInner) GetPerformance() int32 {
	if o == nil || IsNil(o.Performance) {
		var ret int32
		return ret
	}
	return *o.Performance
}

// GetPerformanceOk returns a tuple with the Performance field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OpeningExplorerBroadcastsMovesInner) GetPerformanceOk() (*int32, bool) {
	if o == nil || IsNil(o.Performance) {
		return nil, false
	}
	return o.Performance, true
}

// HasPerformance returns a boolean if a field has been set.
func (o *OpeningExplorerBroadcastsMovesInner) HasPerformance() bool {
	if o != nil && !IsNil(o.Performance) {
		return true
	}

	return false
}

// SetPerformance gets a reference to the given int32 and assigns it to the Performance field.
func (o *OpeningExplorerBroadcastsMovesInner) SetPerformance(v int32) {
	o.Performance = &v
}

// GetWhite returns the White field value
func (o *OpeningExplorerBroadcastsMovesInner) GetWhite() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.White
}

// GetWhiteOk returns a tuple with the White field value
// and a boolean to check if the value has been set.
func (o *OpeningExplorerBroadcastsMovesInner) GetWhiteOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.White, true
}

// SetWhite sets field value
func (o *OpeningExplorerBroadcastsMovesInner) SetWhite(v int32) {
	o.White = v
}

// GetDraws returns the Draws field value
func (o *OpeningExplorerBroadcastsMovesInner) GetDraws() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Draws
}

// GetDrawsOk returns a tuple with the Draws field value
// and a boolean to check if the value has been set.
func (o *OpeningExplorerBroadcastsMovesInner) GetDrawsOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Draws, true
}

// SetDraws sets field value
func (o *OpeningExplorerBroadcastsMovesInner) SetDraws(v int32) {
	o.Draws = v
}

// GetBlack returns the Black field value
func (o *OpeningExplorerBroadcastsMovesInner) GetBlack() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Black
}

// GetBlackOk returns a tuple with the Black field value
// and a boolean to check if the value has been set.
func (o *OpeningExplorerBroadcastsMovesInner) GetBlackOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Black, true
}

// SetBlack sets field value
func (o *OpeningExplorerBroadcastsMovesInner) SetBlack(v int32) {
	o.Black = v
}

// GetGame returns the Game field value
// If the value is explicit nil, the zero value for OpeningExplorerBroadcastsGame will be returned
func (o *OpeningExplorerBroadcastsMovesInner) GetGame() OpeningExplorerBroadcastsGame {
	if o == nil || o.Game.Get() == nil {
		var ret OpeningExplorerBroadcastsGame
		return ret
	}

	return *o.Game.Get()
}

// GetGameOk returns a tuple with the Game field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *OpeningExplorerBroadcastsMovesInner) GetGameOk() (*OpeningExplorerBroadcastsGame, bool) {
	if o == nil {
		return nil, false
	}
	return o.Game.Get(), o.Game.IsSet()
}

// SetGame sets field value
func (o *OpeningExplorerBroadcastsMovesInner) SetGame(v OpeningExplorerBroadcastsGame) {
	o.Game.Set(&v)
}

// GetOpening returns the Opening field value
// If the value is explicit nil, the zero value for OpeningExplorerOpening will be returned
func (o *OpeningExplorerBroadcastsMovesInner) GetOpening() OpeningExplorerOpening {
	if o == nil || o.Opening.Get() == nil {
		var ret OpeningExplorerOpening
		return ret
	}

	return *o.Opening.Get()
}

// GetOpeningOk returns a tuple with the Opening field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *OpeningExplorerBroadcastsMovesInner) GetOpeningOk() (*OpeningExplorerOpening, bool) {
	if o == nil {
		return nil, false
	}
	return o.Opening.Get(), o.Opening.IsSet()
}

// SetOpening sets field value
func (o *OpeningExplorerBroadcastsMovesInner) SetOpening(v OpeningExplorerOpening) {
	o.Opening.Set(&v)
}

func (o OpeningExplorerBroadcastsMovesInner) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o OpeningExplorerBroadcastsMovesInner) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["uci"] = o.Uci
	toSerialize["san"] = o.San
	if !IsNil(o.AverageRating) {
		toSerialize["averageRating"] = o.AverageRating
	}
	if !IsNil(o.AverageOpponentRating) {
		toSerialize["averageOpponentRating"] = o.AverageOpponentRating
	}
	if !IsNil(o.Performance) {
		toSerialize["performance"] = o.Performance
	}
	toSerialize["white"] = o.White
	toSerialize["draws"] = o.Draws
	toSerialize["black"] = o.Black
	toSerialize["game"] = o.Game.Get()
	toSerialize["opening"] = o.Opening.Get()
	return toSerialize, nil
}

func (o *OpeningExplorerBroadcastsMovesInner) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"uci",
		"san",
		"white",
		"draws",
		"black",
		"game",
		"opening",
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

	varOpeningExplorerBroadcastsMovesInner := _OpeningExplorerBroadcastsMovesInner{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varOpeningExplorerBroadcastsMovesInner)

	if err != nil {
		return err
	}

	*o = OpeningExplorerBroadcastsMovesInner(varOpeningExplorerBroadcastsMovesInner)

	return err
}

type NullableOpeningExplorerBroadcastsMovesInner struct {
	value *OpeningExplorerBroadcastsMovesInner
	isSet bool
}

func (v NullableOpeningExplorerBroadcastsMovesInner) Get() *OpeningExplorerBroadcastsMovesInner {
	return v.value
}

func (v *NullableOpeningExplorerBroadcastsMovesInner) Set(val *OpeningExplorerBroadcastsMovesInner) {
	v.value = val
	v.isSet = true
}

func (v NullableOpeningExplorerBroadcastsMovesInner) IsSet() bool {
	return v.isSet
}

func (v *NullableOpeningExplorerBroadcastsMovesInner) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableOpeningExplorerBroadcastsMovesInner(val *OpeningExplorerBroadcastsMovesInner) *NullableOpeningExplorerBroadcastsMovesInner {
	return &NullableOpeningExplorerBroadcastsMovesInner{value: val, isSet: true}
}

func (v NullableOpeningExplorerBroadcastsMovesInner) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableOpeningExplorerBroadcastsMovesInner) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


