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
	"strings"
)

// checks if the OpponentGoneEvent type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &OpponentGoneEvent{}

// OpponentGoneEvent struct for OpponentGoneEvent
type OpponentGoneEvent struct {
	Type string `json:"type"`
	Gone bool `json:"gone"`
	ClaimWinInSeconds *int32 `json:"claimWinInSeconds,omitempty"`
}

type _OpponentGoneEvent OpponentGoneEvent

func (o *OpponentGoneEvent) validateStringEnumValues(data []byte) error {
	var fields struct {
		Type json.RawMessage `json:"type"`
	}
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if raw := fields.Type; raw != nil {
		if string(raw) == "null" {
			return fmt.Errorf("invalid null value for property %s", "type")
		}
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return err
		}
		if value != "opponentGone" {
			return fmt.Errorf("invalid value %q for property %s", value, "type")
		}
	}
	return nil
}

// NewOpponentGoneEvent instantiates a new OpponentGoneEvent object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewOpponentGoneEvent(type_ string, gone bool) *OpponentGoneEvent {
	this := OpponentGoneEvent{}
	this.Type = type_
	this.Gone = gone
	return &this
}

// NewOpponentGoneEventWithDefaults instantiates a new OpponentGoneEvent object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewOpponentGoneEventWithDefaults() *OpponentGoneEvent {
	this := OpponentGoneEvent{}
	return &this
}

// GetType returns the Type field value
func (o *OpponentGoneEvent) GetType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *OpponentGoneEvent) GetTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value
func (o *OpponentGoneEvent) SetType(v string) {
	o.Type = v
}

// GetGone returns the Gone field value
func (o *OpponentGoneEvent) GetGone() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.Gone
}

// GetGoneOk returns a tuple with the Gone field value
// and a boolean to check if the value has been set.
func (o *OpponentGoneEvent) GetGoneOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Gone, true
}

// SetGone sets field value
func (o *OpponentGoneEvent) SetGone(v bool) {
	o.Gone = v
}

// GetClaimWinInSeconds returns the ClaimWinInSeconds field value if set, zero value otherwise.
func (o *OpponentGoneEvent) GetClaimWinInSeconds() int32 {
	if o == nil || IsNil(o.ClaimWinInSeconds) {
		var ret int32
		return ret
	}
	return *o.ClaimWinInSeconds
}

// GetClaimWinInSecondsOk returns a tuple with the ClaimWinInSeconds field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OpponentGoneEvent) GetClaimWinInSecondsOk() (*int32, bool) {
	if o == nil || IsNil(o.ClaimWinInSeconds) {
		return nil, false
	}
	return o.ClaimWinInSeconds, true
}

// HasClaimWinInSeconds returns a boolean if a field has been set.
func (o *OpponentGoneEvent) HasClaimWinInSeconds() bool {
	if o != nil && !IsNil(o.ClaimWinInSeconds) {
		return true
	}

	return false
}

// SetClaimWinInSeconds gets a reference to the given int32 and assigns it to the ClaimWinInSeconds field.
func (o *OpponentGoneEvent) SetClaimWinInSeconds(v int32) {
	o.ClaimWinInSeconds = &v
}

func (o OpponentGoneEvent) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o OpponentGoneEvent) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["type"] = o.Type
	toSerialize["gone"] = o.Gone
	if !IsNil(o.ClaimWinInSeconds) {
		toSerialize["claimWinInSeconds"] = o.ClaimWinInSeconds
	}
	return toSerialize, nil
}

func (o *OpponentGoneEvent) UnmarshalJSON(data []byte) (err error) {
	if err := o.validateStringEnumValues(data); err != nil {
		return err
	}
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"type",
		"gone",
	}

	allProperties := make(map[string]interface{})

	err = json.Unmarshal(data, &allProperties)

	if err != nil {
		return err;
	}

	lookupRequiredProperty := func(requiredProperty string) (interface{}, string, bool) {
		if value, exists := allProperties[requiredProperty]; exists {
			return value, requiredProperty, true
		}
		for name, value := range allProperties {
			if strings.EqualFold(name, requiredProperty) {
				return value, name, true
			}
		}
		return nil, "", false
	}
	for _, requiredProperty := range(requiredProperties) {
		if _, _, exists := lookupRequiredProperty(requiredProperty); !exists {
			return fmt.Errorf("no value given for required property %v", requiredProperty)
		}
	}

	varOpponentGoneEvent := _OpponentGoneEvent{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varOpponentGoneEvent)

	if err != nil {
		return err
	}

	*o = OpponentGoneEvent(varOpponentGoneEvent)

	return err
}

type NullableOpponentGoneEvent struct {
	value *OpponentGoneEvent
	isSet bool
}

func (v NullableOpponentGoneEvent) Get() *OpponentGoneEvent {
	return v.value
}

func (v *NullableOpponentGoneEvent) Set(val *OpponentGoneEvent) {
	v.value = val
	v.isSet = true
}

func (v NullableOpponentGoneEvent) IsSet() bool {
	return v.isSet
}

func (v *NullableOpponentGoneEvent) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableOpponentGoneEvent(val *OpponentGoneEvent) *NullableOpponentGoneEvent {
	return &NullableOpponentGoneEvent{value: val, isSet: true}
}

func (v NullableOpponentGoneEvent) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableOpponentGoneEvent) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


