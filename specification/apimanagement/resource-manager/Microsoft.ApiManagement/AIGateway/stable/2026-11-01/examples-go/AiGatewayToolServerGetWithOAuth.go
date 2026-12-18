package armaigateway_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/aigateway/armaigateway"
)

// Generated from example definition: 2026-11-01/AiGatewayToolServerGetWithOAuth.json
func ExampleToolServerResourcesClient_Get_getAToolServerWithOAuthConnectionStatus() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armaigateway.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewToolServerResourcesClient().Get(ctx, "example-rg", "example-gateway", "default", "weather-tools", nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armaigateway.ToolServerResourcesClientGetResponse{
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
	// 						Oauth2: &armaigateway.ToolServerOauth2Authentication{
	// 							Issuer: to.Ptr("https://identity.example.com/"),
	// 							AuthorizationEndpoint: &armaigateway.DestinationEndpoint{
	// 								URL: to.Ptr("https://identity.example.com/authorize"),
	// 							},
	// 							TokenEndpoint: &armaigateway.DestinationEndpoint{
	// 								URL: to.Ptr("https://identity.example.com/token"),
	// 							},
	// 							ClientID: to.Ptr("example-client"),
	// 							Scopes: []*string{
	// 								to.Ptr("tools.read"),
	// 							},
	// 							GrantType: to.Ptr(armaigateway.ToolServerOauth2GrantTypeAuthorizationCode),
	// 							Status: to.Ptr("connected"),
	// 							StatusUpdatedUTC: to.Ptr(time.Date(2026, time.October, 12, 0, 0, 0, 0, time.UTC)),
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
	// 			GatewayEndpoints: []*armaigateway.Endpoint{
	// 				{
	// 					URL: to.Ptr("https://example-gateway.azure-api.net/default/toolServers/weather-tools/mcp"),
	// 					BaseURL: to.Ptr("https://example-gateway.azure-api.net/default/toolServers/weather-tools"),
	// 					API: to.Ptr("mcp"),
	// 				},
	// 			},
	// 			Policies: []*armaigateway.Policy{
	// 				{
	// 					Type: to.Ptr(armaigateway.PolicyTypeToolThreatProtection),
	// 					Scope: to.Ptr(armaigateway.PolicyScopeResource),
	// 					PreInvocation: to.Ptr(true),
	// 					PostInvocation: to.Ptr(true),
	// 				},
	// 				{
	// 					Type: to.Ptr(armaigateway.PolicyTypeAgentHooks),
	// 					ID: to.Ptr("tool-audit"),
	// 					Scope: to.Ptr(armaigateway.PolicyScopeResource),
	// 					Hooks: &armaigateway.AgentHooks{
	// 						PreToolCall: &armaigateway.AgentHook{
	// 							Endpoint: &armaigateway.DestinationEndpoint{
	// 								URL: to.Ptr("https://hooks.example.com/pre-tool"),
	// 							},
	// 							Authentication: &armaigateway.AgentHookAuthentication{
	// 							},
	// 							Headers: []*armaigateway.NameValuePair{
	// 								{
	// 									Name: to.Ptr("X-Audit-Source"),
	// 									Value: to.Ptr("gateway"),
	// 								},
	// 							},
	// 						},
	// 						PostToolCall: &armaigateway.AgentHook{
	// 							Endpoint: &armaigateway.DestinationEndpoint{
	// 								URL: to.Ptr("https://hooks.example.com/post-tool"),
	// 							},
	// 							Authentication: &armaigateway.AgentHookAuthentication{
	// 								ManagedIdentity: &armaigateway.ManagedIdentityAuthentication{
	// 									Resource: to.Ptr("https://hooks.example.com/"),
	// 								},
	// 							},
	// 						},
	// 					},
	// 				},
	// 				{
	// 					Type: to.Ptr(armaigateway.PolicyTypeCors),
	// 					Scope: to.Ptr(armaigateway.PolicyScopeResource),
	// 					AllowedOrigins: []*string{
	// 						to.Ptr("https://portal.example.com"),
	// 					},
	// 					AllowedMethods: []*string{
	// 						to.Ptr("POST"),
	// 					},
	// 					AllowedHeaders: []*string{
	// 						to.Ptr("Content-Type"),
	// 					},
	// 					ExposeHeaders: []*string{
	// 						to.Ptr("X-Request-Id"),
	// 					},
	// 					AllowCredentials: to.Ptr(false),
	// 					TerminateUnmatchedRequest: to.Ptr(true),
	// 					PreflightResultMaxAge: to.Ptr[int32](300),
	// 				},
	// 			},
	// 		},
	// 	},
	// }
}
