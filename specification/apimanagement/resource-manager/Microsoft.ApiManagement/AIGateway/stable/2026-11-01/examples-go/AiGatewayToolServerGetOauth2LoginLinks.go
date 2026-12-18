package armaigateway_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/aigateway/armaigateway"
)

// Generated from example definition: 2026-11-01/AiGatewayToolServerGetOauth2LoginLinks.json
func ExampleToolServerResourcesClient_GetOAuth2LoginLinks() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armaigateway.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewToolServerResourcesClient().GetOAuth2LoginLinks(ctx, "example-rg", "example-gateway", "default", "weather-tools", armaigateway.ToolServerLoginLinksRequest{
		EndpointID: to.Ptr("endpoint-1"),
	}, nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armaigateway.ToolServerResourcesClientGetOAuth2LoginLinksResponse{
	// 	ToolServerOAuth2LoginLinks: armaigateway.ToolServerOAuth2LoginLinks{
	// 		LoginLink: to.Ptr("https://example-gateway.azure-api.net/oauth2/start?state=example-signed-capability"),
	// 		RedirectURI: to.Ptr("https://example-gateway.azure-api.net/oauth2/callback"),
	// 		ExpiresUTC: to.Ptr(time.Date(2026, time.October, 13, 0, 0, 0, 0, time.UTC)),
	// 	},
	// }
}
