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
	"fmt"
)

// PerfType the model 'PerfType'
type PerfType string

// List of PerfType
const (
	PERFTYPE_ULTRA_BULLET PerfType = "ultraBullet"
	PERFTYPE_BULLET PerfType = "bullet"
	PERFTYPE_BLITZ PerfType = "blitz"
	PERFTYPE_RAPID PerfType = "rapid"
	PERFTYPE_CLASSICAL PerfType = "classical"
	PERFTYPE_CORRESPONDENCE PerfType = "correspondence"
	PERFTYPE_CHESS960 PerfType = "chess960"
	PERFTYPE_CRAZYHOUSE PerfType = "crazyhouse"
	PERFTYPE_ANTICHESS PerfType = "antichess"
	PERFTYPE_ATOMIC PerfType = "atomic"
	PERFTYPE_HORDE PerfType = "horde"
	PERFTYPE_KING_OF_THE_HILL PerfType = "kingOfTheHill"
	PERFTYPE_RACING_KINGS PerfType = "racingKings"
	PERFTYPE_THREE_CHECK PerfType = "threeCheck"
	PERFTYPE_UNKNOWN_DEFAULT_OPEN_API PerfType = "unknown_default_open_api"
)

// All allowed values of PerfType enum
var AllowedPerfTypeEnumValues = []PerfType{
	"ultraBullet",
	"bullet",
	"blitz",
	"rapid",
	"classical",
	"correspondence",
	"chess960",
	"crazyhouse",
	"antichess",
	"atomic",
	"horde",
	"kingOfTheHill",
	"racingKings",
	"threeCheck",
	"unknown_default_open_api",
}

func (v *PerfType) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := PerfType(value)
	for _, existing := range AllowedPerfTypeEnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	*v = PERFTYPE_UNKNOWN_DEFAULT_OPEN_API
	return nil
}

// NewPerfTypeFromValue returns a pointer to a valid PerfType
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewPerfTypeFromValue(v string) (*PerfType, error) {
	ev := PerfType(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for PerfType: valid values are %v", v, AllowedPerfTypeEnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v PerfType) IsValid() bool {
	for _, existing := range AllowedPerfTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to PerfType value
func (v PerfType) Ptr() *PerfType {
	return &v
}

type NullablePerfType struct {
	value *PerfType
	isSet bool
}

func (v NullablePerfType) Get() *PerfType {
	return v.value
}

func (v *NullablePerfType) Set(val *PerfType) {
	v.value = val
	v.isSet = true
}

func (v NullablePerfType) IsSet() bool {
	return v.isSet
}

func (v *NullablePerfType) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullablePerfType(val *PerfType) *NullablePerfType {
	return &NullablePerfType{value: val, isSet: true}
}

func (v NullablePerfType) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullablePerfType) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}

