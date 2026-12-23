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

// checks if the BroadcastGameEntry type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &BroadcastGameEntry{}

// BroadcastGameEntry struct for BroadcastGameEntry
type BroadcastGameEntry struct {
	// ID of the round
	Round string `json:"round"`
	// The game ID. Analogous to chapterId.
	Id string `json:"id"`
	Opponent BroadcastPlayerWithFed `json:"opponent"`
	Color GameColor `json:"color"`
	Points *BroadcastPointStr `json:"points,omitempty"`
	CustomPoints *float32 `json:"customPoints,omitempty"`
	// The change in rating for the player as a result of this game
	RatingDiff *int32 `json:"ratingDiff,omitempty"`
	FideTC FideTimeControl `json:"fideTC"`
	Ongoing *bool `json:"ongoing,omitempty"`
}

type _BroadcastGameEntry BroadcastGameEntry

// NewBroadcastGameEntry instantiates a new BroadcastGameEntry object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewBroadcastGameEntry(round string, id string, opponent BroadcastPlayerWithFed, color GameColor, fideTC FideTimeControl) *BroadcastGameEntry {
	this := BroadcastGameEntry{}
	this.Round = round
	this.Id = id
	this.Opponent = opponent
	this.Color = color
	this.FideTC = fideTC
	return &this
}

// NewBroadcastGameEntryWithDefaults instantiates a new BroadcastGameEntry object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewBroadcastGameEntryWithDefaults() *BroadcastGameEntry {
	this := BroadcastGameEntry{}
	return &this
}

// GetRound returns the Round field value
func (o *BroadcastGameEntry) GetRound() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Round
}

// GetRoundOk returns a tuple with the Round field value
// and a boolean to check if the value has been set.
func (o *BroadcastGameEntry) GetRoundOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Round, true
}

// SetRound sets field value
func (o *BroadcastGameEntry) SetRound(v string) {
	o.Round = v
}

// GetId returns the Id field value
func (o *BroadcastGameEntry) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *BroadcastGameEntry) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *BroadcastGameEntry) SetId(v string) {
	o.Id = v
}

// GetOpponent returns the Opponent field value
func (o *BroadcastGameEntry) GetOpponent() BroadcastPlayerWithFed {
	if o == nil {
		var ret BroadcastPlayerWithFed
		return ret
	}

	return o.Opponent
}

// GetOpponentOk returns a tuple with the Opponent field value
// and a boolean to check if the value has been set.
func (o *BroadcastGameEntry) GetOpponentOk() (*BroadcastPlayerWithFed, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Opponent, true
}

// SetOpponent sets field value
func (o *BroadcastGameEntry) SetOpponent(v BroadcastPlayerWithFed) {
	o.Opponent = v
}

// GetColor returns the Color field value
func (o *BroadcastGameEntry) GetColor() GameColor {
	if o == nil {
		var ret GameColor
		return ret
	}

	return o.Color
}

// GetColorOk returns a tuple with the Color field value
// and a boolean to check if the value has been set.
func (o *BroadcastGameEntry) GetColorOk() (*GameColor, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Color, true
}

// SetColor sets field value
func (o *BroadcastGameEntry) SetColor(v GameColor) {
	o.Color = v
}

// GetPoints returns the Points field value if set, zero value otherwise.
func (o *BroadcastGameEntry) GetPoints() BroadcastPointStr {
	if o == nil || IsNil(o.Points) {
		var ret BroadcastPointStr
		return ret
	}
	return *o.Points
}

// GetPointsOk returns a tuple with the Points field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BroadcastGameEntry) GetPointsOk() (*BroadcastPointStr, bool) {
	if o == nil || IsNil(o.Points) {
		return nil, false
	}
	return o.Points, true
}

// HasPoints returns a boolean if a field has been set.
func (o *BroadcastGameEntry) HasPoints() bool {
	if o != nil && !IsNil(o.Points) {
		return true
	}

	return false
}

// SetPoints gets a reference to the given BroadcastPointStr and assigns it to the Points field.
func (o *BroadcastGameEntry) SetPoints(v BroadcastPointStr) {
	o.Points = &v
}

// GetCustomPoints returns the CustomPoints field value if set, zero value otherwise.
func (o *BroadcastGameEntry) GetCustomPoints() float32 {
	if o == nil || IsNil(o.CustomPoints) {
		var ret float32
		return ret
	}
	return *o.CustomPoints
}

// GetCustomPointsOk returns a tuple with the CustomPoints field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BroadcastGameEntry) GetCustomPointsOk() (*float32, bool) {
	if o == nil || IsNil(o.CustomPoints) {
		return nil, false
	}
	return o.CustomPoints, true
}

// HasCustomPoints returns a boolean if a field has been set.
func (o *BroadcastGameEntry) HasCustomPoints() bool {
	if o != nil && !IsNil(o.CustomPoints) {
		return true
	}

	return false
}

// SetCustomPoints gets a reference to the given float32 and assigns it to the CustomPoints field.
func (o *BroadcastGameEntry) SetCustomPoints(v float32) {
	o.CustomPoints = &v
}

// GetRatingDiff returns the RatingDiff field value if set, zero value otherwise.
func (o *BroadcastGameEntry) GetRatingDiff() int32 {
	if o == nil || IsNil(o.RatingDiff) {
		var ret int32
		return ret
	}
	return *o.RatingDiff
}

// GetRatingDiffOk returns a tuple with the RatingDiff field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BroadcastGameEntry) GetRatingDiffOk() (*int32, bool) {
	if o == nil || IsNil(o.RatingDiff) {
		return nil, false
	}
	return o.RatingDiff, true
}

// HasRatingDiff returns a boolean if a field has been set.
func (o *BroadcastGameEntry) HasRatingDiff() bool {
	if o != nil && !IsNil(o.RatingDiff) {
		return true
	}

	return false
}

// SetRatingDiff gets a reference to the given int32 and assigns it to the RatingDiff field.
func (o *BroadcastGameEntry) SetRatingDiff(v int32) {
	o.RatingDiff = &v
}

// GetFideTC returns the FideTC field value
func (o *BroadcastGameEntry) GetFideTC() FideTimeControl {
	if o == nil {
		var ret FideTimeControl
		return ret
	}

	return o.FideTC
}

// GetFideTCOk returns a tuple with the FideTC field value
// and a boolean to check if the value has been set.
func (o *BroadcastGameEntry) GetFideTCOk() (*FideTimeControl, bool) {
	if o == nil {
		return nil, false
	}
	return &o.FideTC, true
}

// SetFideTC sets field value
func (o *BroadcastGameEntry) SetFideTC(v FideTimeControl) {
	o.FideTC = v
}

// GetOngoing returns the Ongoing field value if set, zero value otherwise.
func (o *BroadcastGameEntry) GetOngoing() bool {
	if o == nil || IsNil(o.Ongoing) {
		var ret bool
		return ret
	}
	return *o.Ongoing
}

// GetOngoingOk returns a tuple with the Ongoing field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BroadcastGameEntry) GetOngoingOk() (*bool, bool) {
	if o == nil || IsNil(o.Ongoing) {
		return nil, false
	}
	return o.Ongoing, true
}

// HasOngoing returns a boolean if a field has been set.
func (o *BroadcastGameEntry) HasOngoing() bool {
	if o != nil && !IsNil(o.Ongoing) {
		return true
	}

	return false
}

// SetOngoing gets a reference to the given bool and assigns it to the Ongoing field.
func (o *BroadcastGameEntry) SetOngoing(v bool) {
	o.Ongoing = &v
}

func (o BroadcastGameEntry) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o BroadcastGameEntry) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["round"] = o.Round
	toSerialize["id"] = o.Id
	toSerialize["opponent"] = o.Opponent
	toSerialize["color"] = o.Color
	if !IsNil(o.Points) {
		toSerialize["points"] = o.Points
	}
	if !IsNil(o.CustomPoints) {
		toSerialize["customPoints"] = o.CustomPoints
	}
	if !IsNil(o.RatingDiff) {
		toSerialize["ratingDiff"] = o.RatingDiff
	}
	toSerialize["fideTC"] = o.FideTC
	if !IsNil(o.Ongoing) {
		toSerialize["ongoing"] = o.Ongoing
	}
	return toSerialize, nil
}

func (o *BroadcastGameEntry) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"round",
		"id",
		"opponent",
		"color",
		"fideTC",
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

	varBroadcastGameEntry := _BroadcastGameEntry{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varBroadcastGameEntry)

	if err != nil {
		return err
	}

	*o = BroadcastGameEntry(varBroadcastGameEntry)

	return err
}

type NullableBroadcastGameEntry struct {
	value *BroadcastGameEntry
	isSet bool
}

func (v NullableBroadcastGameEntry) Get() *BroadcastGameEntry {
	return v.value
}

func (v *NullableBroadcastGameEntry) Set(val *BroadcastGameEntry) {
	v.value = val
	v.isSet = true
}

func (v NullableBroadcastGameEntry) IsSet() bool {
	return v.isSet
}

func (v *NullableBroadcastGameEntry) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableBroadcastGameEntry(val *BroadcastGameEntry) *NullableBroadcastGameEntry {
	return &NullableBroadcastGameEntry{value: val, isSet: true}
}

func (v NullableBroadcastGameEntry) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableBroadcastGameEntry) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


