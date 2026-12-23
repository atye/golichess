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

// checks if the PuzzleAndGameGame type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &PuzzleAndGameGame{}

// PuzzleAndGameGame struct for PuzzleAndGameGame
type PuzzleAndGameGame struct {
	Clock string `json:"clock"`
	Id string `json:"id"`
	Perf PuzzleAndGameGamePerf `json:"perf"`
	Pgn string `json:"pgn"`
	Players []PuzzleAndGameGamePlayersInner `json:"players"`
	Rated bool `json:"rated"`
}

type _PuzzleAndGameGame PuzzleAndGameGame

// NewPuzzleAndGameGame instantiates a new PuzzleAndGameGame object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewPuzzleAndGameGame(clock string, id string, perf PuzzleAndGameGamePerf, pgn string, players []PuzzleAndGameGamePlayersInner, rated bool) *PuzzleAndGameGame {
	this := PuzzleAndGameGame{}
	this.Clock = clock
	this.Id = id
	this.Perf = perf
	this.Pgn = pgn
	this.Players = players
	this.Rated = rated
	return &this
}

// NewPuzzleAndGameGameWithDefaults instantiates a new PuzzleAndGameGame object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewPuzzleAndGameGameWithDefaults() *PuzzleAndGameGame {
	this := PuzzleAndGameGame{}
	return &this
}

// GetClock returns the Clock field value
func (o *PuzzleAndGameGame) GetClock() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Clock
}

// GetClockOk returns a tuple with the Clock field value
// and a boolean to check if the value has been set.
func (o *PuzzleAndGameGame) GetClockOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Clock, true
}

// SetClock sets field value
func (o *PuzzleAndGameGame) SetClock(v string) {
	o.Clock = v
}

// GetId returns the Id field value
func (o *PuzzleAndGameGame) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *PuzzleAndGameGame) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *PuzzleAndGameGame) SetId(v string) {
	o.Id = v
}

// GetPerf returns the Perf field value
func (o *PuzzleAndGameGame) GetPerf() PuzzleAndGameGamePerf {
	if o == nil {
		var ret PuzzleAndGameGamePerf
		return ret
	}

	return o.Perf
}

// GetPerfOk returns a tuple with the Perf field value
// and a boolean to check if the value has been set.
func (o *PuzzleAndGameGame) GetPerfOk() (*PuzzleAndGameGamePerf, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Perf, true
}

// SetPerf sets field value
func (o *PuzzleAndGameGame) SetPerf(v PuzzleAndGameGamePerf) {
	o.Perf = v
}

// GetPgn returns the Pgn field value
func (o *PuzzleAndGameGame) GetPgn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Pgn
}

// GetPgnOk returns a tuple with the Pgn field value
// and a boolean to check if the value has been set.
func (o *PuzzleAndGameGame) GetPgnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Pgn, true
}

// SetPgn sets field value
func (o *PuzzleAndGameGame) SetPgn(v string) {
	o.Pgn = v
}

// GetPlayers returns the Players field value
func (o *PuzzleAndGameGame) GetPlayers() []PuzzleAndGameGamePlayersInner {
	if o == nil {
		var ret []PuzzleAndGameGamePlayersInner
		return ret
	}

	return o.Players
}

// GetPlayersOk returns a tuple with the Players field value
// and a boolean to check if the value has been set.
func (o *PuzzleAndGameGame) GetPlayersOk() ([]PuzzleAndGameGamePlayersInner, bool) {
	if o == nil {
		return nil, false
	}
	return o.Players, true
}

// SetPlayers sets field value
func (o *PuzzleAndGameGame) SetPlayers(v []PuzzleAndGameGamePlayersInner) {
	o.Players = v
}

// GetRated returns the Rated field value
func (o *PuzzleAndGameGame) GetRated() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.Rated
}

// GetRatedOk returns a tuple with the Rated field value
// and a boolean to check if the value has been set.
func (o *PuzzleAndGameGame) GetRatedOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Rated, true
}

// SetRated sets field value
func (o *PuzzleAndGameGame) SetRated(v bool) {
	o.Rated = v
}

func (o PuzzleAndGameGame) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o PuzzleAndGameGame) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["clock"] = o.Clock
	toSerialize["id"] = o.Id
	toSerialize["perf"] = o.Perf
	toSerialize["pgn"] = o.Pgn
	toSerialize["players"] = o.Players
	toSerialize["rated"] = o.Rated
	return toSerialize, nil
}

func (o *PuzzleAndGameGame) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"clock",
		"id",
		"perf",
		"pgn",
		"players",
		"rated",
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

	varPuzzleAndGameGame := _PuzzleAndGameGame{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varPuzzleAndGameGame)

	if err != nil {
		return err
	}

	*o = PuzzleAndGameGame(varPuzzleAndGameGame)

	return err
}

type NullablePuzzleAndGameGame struct {
	value *PuzzleAndGameGame
	isSet bool
}

func (v NullablePuzzleAndGameGame) Get() *PuzzleAndGameGame {
	return v.value
}

func (v *NullablePuzzleAndGameGame) Set(val *PuzzleAndGameGame) {
	v.value = val
	v.isSet = true
}

func (v NullablePuzzleAndGameGame) IsSet() bool {
	return v.isSet
}

func (v *NullablePuzzleAndGameGame) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullablePuzzleAndGameGame(val *PuzzleAndGameGame) *NullablePuzzleAndGameGame {
	return &NullablePuzzleAndGameGame{value: val, isSet: true}
}

func (v NullablePuzzleAndGameGame) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullablePuzzleAndGameGame) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


