# \MessagingAPI

All URIs are relative to *https://lichess.org*

Method | HTTP request | Description
------------- | ------------- | -------------
[**InboxUsername**](MessagingAPI.md#InboxUsername) | **Post** /inbox/{username} | Send a private message



## InboxUsername

> Ok InboxUsername(ctx, username).Text(text).DestToken(destToken).Execute()

Send a private message



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/atye/golichess/openapigenerator"
)

func main() {
	username := "someplayer" // string | 
	text := "text_example" // string | 
	destToken := "destToken_example" // string | Optional oauth token of the user you are sending a message to. It proves you have some kind of relationship with the user, and increases the chances of message delivery.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MessagingAPI.InboxUsername(context.Background(), username).Text(text).DestToken(destToken).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MessagingAPI.InboxUsername``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboxUsername`: Ok
	fmt.Fprintf(os.Stdout, "Response from `MessagingAPI.InboxUsername`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**username** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiInboxUsernameRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **text** | **string** |  | 
 **destToken** | **string** | Optional oauth token of the user you are sending a message to. It proves you have some kind of relationship with the user, and increases the chances of message delivery.  | 

### Return type

[**Ok**](Ok.md)

### Authorization

[OAuth2](../README.md#OAuth2)

### HTTP request headers

- **Content-Type**: application/x-www-form-urlencoded
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

