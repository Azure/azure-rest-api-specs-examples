package armaigateway_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/aigateway/armaigateway"
)

// Generated from example definition: 2026-11-01/AiGatewayToolServerCreate.json
func ExampleToolServerResourcesClient_CreateOrUpdate_createAnMcpToolServer() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armaigateway.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewToolServerResourcesClient().CreateOrUpdate(ctx, "example-rg", "example-gateway", "default", "weather-tools", armaigateway.ToolServerResource{
		Properties: &armaigateway.ToolServerProperties{
			Endpoints: []*armaigateway.ToolServerEndpoint{
				{
					ID:        to.Ptr("endpoint-1"),
					Namespace: to.Ptr("weather"),
					Kind:      to.Ptr(armaigateway.ToolServerEndpointSourceKindMcp),
					Mcp: &armaigateway.McpURLConfiguration{
						Endpoint: &armaigateway.DestinationEndpoint{
							URL: to.Ptr("https://example.invalid/mcp"),
						},
						Transport: to.Ptr(armaigateway.ToolServerMcpTransportStreamableHTTP),
					},
					Authentication: &armaigateway.ToolServerAuthentication{
						Headers: []*armaigateway.SecretHeader{
							{
								Name:  to.Ptr("x-api-key"),
								Value: to.Ptr("fake-example-key"),
							},
						},
					},
					Mode: to.Ptr(armaigateway.FailureModeFailClosed),
				},
				{
					ID:        to.Ptr("endpoint-2"),
					Namespace: to.Ptr("forecast"),
					Kind:      to.Ptr(armaigateway.ToolServerEndpointSourceKindMcp),
					Mcp: &armaigateway.McpURLConfiguration{
						Endpoint: &armaigateway.DestinationEndpoint{
							URL: to.Ptr("https://example.invalid/forecast/mcp"),
						},
						Transport: to.Ptr(armaigateway.ToolServerMcpTransportStreamableHTTP),
					},
					Authentication: &armaigateway.ToolServerAuthentication{
						Oauth2: &armaigateway.ToolServerOauth2Authentication{
							AuthorizationEndpoint: &armaigateway.DestinationEndpoint{
								URL: to.Ptr("https://example.invalid/oauth/authorize"),
							},
							TokenEndpoint: &armaigateway.DestinationEndpoint{
								URL: to.Ptr("https://example.invalid/oauth/token"),
							},
							ClientID:  to.Ptr("example-client"),
							GrantType: to.Ptr(armaigateway.ToolServerOauth2GrantTypeAuthorizationCode),
							Scopes: []*string{
								to.Ptr("tools.read"),
							},
							AuthorizationParameters: []*armaigateway.ToolServerOauth2Parameter{
								{
									Name:  to.Ptr("prompt"),
									Value: to.Ptr("consent"),
								},
							},
							TokenParameters: []*armaigateway.ToolServerOauth2Parameter{
								{
									Name:  to.Ptr("audience"),
									Value: to.Ptr("https://example.invalid/forecast"),
								},
							},
						},
					},
					Mode: to.Ptr(armaigateway.FailureModeFailClosed),
				},
			},
			DisplayName:    to.Ptr("Weather tools"),
			ToolServerType: to.Ptr(armaigateway.ToolServerTypeMcp),
		},
	}, nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armaigateway.ToolServerResourcesClientCreateOrUpdateResponse{
	// 	ToolServerResource: armaigateway.ToolServerResource{
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.ApiManagement/aigateways/example-gateway/workspaces/default/toolServers/weather-tools"),
	// 		Name: to.Ptr("weather-tools"),
	// 		Type: to.Ptr("Microsoft.ApiManagement/aigateways/workspaces/toolServers"),
	// 		Properties: &armaigateway.ToolServerProperties{
	// 			ProvisioningState: to.Ptr(armaigateway.ProvisioningStateSucceeded),
	// 			Endpoints: []*armaigateway.ToolServerEndpoint{
	// 				{
	// 					ID: to.Ptr("endpoint-1"),
	// 					Namespace: to.Ptr("weather"),
	// 					Kind: to.Ptr(armaigateway.ToolServerEndpointSourceKindMcp),
	// 					Mcp: &armaigateway.McpURLConfiguration{
	// 						Endpoint: &armaigateway.DestinationEndpoint{
	// 							URL: to.Ptr("https://example.invalid/mcp"),
	// 						},
	// 						Transport: to.Ptr(armaigateway.ToolServerMcpTransportStreamableHTTP),
	// 					},
	// 					Authentication: &armaigateway.ToolServerAuthentication{
	// 						Headers: []*armaigateway.SecretHeader{
	// 							{
	// 								Name: to.Ptr("x-api-key"),
	// 							},
	// 						},
	// 					},
	// 					Mode: to.Ptr(armaigateway.FailureModeFailClosed),
	// 				},
	// 			},
	// 			DisplayName: to.Ptr("Weather tools"),
	// 			ToolServerType: to.Ptr(armaigateway.ToolServerTypeMcp),
	// 			Versions: []*string{
	// 				to.Ptr("v1"),
	// 			},
	// 		},
	// 	},
	// }
}
