package armaigateway_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/aigateway/armaigateway"
)

// Generated from example definition: 2026-11-01/AiGatewayToolServerListSecrets.json
func ExampleToolServerResourcesClient_ListSecrets() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armaigateway.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewToolServerResourcesClient().ListSecrets(ctx, "example-rg", "example-gateway", "default", "weather-tools", nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armaigateway.ToolServerResourcesClientListSecretsResponse{
	// 	ToolServerSecrets: armaigateway.ToolServerSecrets{
	// 		Endpoints: []*armaigateway.ToolServerSecret{
	// 			{
	// 				ID: to.Ptr("endpoint-1"),
	// 				Authentication: &armaigateway.ToolServerSecretAuthentication{
	// 					Headers: []*armaigateway.SecretHeaderValue{
	// 						{
	// 							Name: to.Ptr("x-api-key"),
	// 							Value: to.Ptr("fake-example-key"),
	// 						},
	// 					},
	// 				},
	// 			},
	// 		},
	// 	},
	// }
}
