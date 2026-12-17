package armaigateway_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/aigateway/armaigateway"
)

// Generated from example definition: 2026-11-01/AiGatewayToolServerList.json
func ExampleToolServerResourcesClient_NewListByWorkspacePager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armaigateway.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewToolServerResourcesClient().NewListByWorkspacePager("example-rg", "example-gateway", "default", nil)
	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			log.Fatalf("failed to advance page: %v", err)
		}
		for _, v := range page.Value {
			// You could use page here. We use blank identifier for just demo purposes.
			_ = v
		}
		// If the HTTP response code is 200 as defined in example definition, your page structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
		// page = armaigateway.ToolServerResourcesClientListByWorkspaceResponse{
		// 	ToolServerResourceListResult: armaigateway.ToolServerResourceListResult{
		// 		Value: []*armaigateway.ToolServerResource{
		// 			{
		// 				ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.ApiManagement/aigateways/example-gateway/workspaces/default/toolServers/weather-tools"),
		// 				Name: to.Ptr("weather-tools"),
		// 				Type: to.Ptr("Microsoft.ApiManagement/aigateways/workspaces/toolServers"),
		// 				Properties: &armaigateway.ToolServerProperties{
		// 					ProvisioningState: to.Ptr(armaigateway.ProvisioningStateSucceeded),
		// 					Endpoints: []*armaigateway.ToolServerEndpoint{
		// 						{
		// 							ID: to.Ptr("endpoint-1"),
		// 							Namespace: to.Ptr("weather"),
		// 							Kind: to.Ptr(armaigateway.ToolServerEndpointSourceKindMcp),
		// 							Mcp: &armaigateway.McpURLConfiguration{
		// 								Endpoint: &armaigateway.DestinationEndpoint{
		// 									URL: to.Ptr("https://example.invalid/mcp"),
		// 								},
		// 								Transport: to.Ptr(armaigateway.ToolServerMcpTransportStreamableHTTP),
		// 							},
		// 							Authentication: &armaigateway.ToolServerAuthentication{
		// 								Headers: []*armaigateway.SecretHeader{
		// 									{
		// 										Name: to.Ptr("x-api-key"),
		// 									},
		// 								},
		// 							},
		// 							Mode: to.Ptr(armaigateway.FailureModeFailClosed),
		// 						},
		// 					},
		// 					DisplayName: to.Ptr("Weather tools"),
		// 					ToolServerType: to.Ptr(armaigateway.ToolServerTypeMcp),
		// 					Versions: []*string{
		// 						to.Ptr("v1"),
		// 					},
		// 					GatewayEndpoints: []*armaigateway.Endpoint{
		// 						{
		// 							URL: to.Ptr("https://example-gateway.azure-api.net/default/toolServers/weather-tools/mcp"),
		// 							BaseURL: to.Ptr("https://example-gateway.azure-api.net/default/toolServers/weather-tools"),
		// 							API: to.Ptr("mcp"),
		// 						},
		// 					},
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
