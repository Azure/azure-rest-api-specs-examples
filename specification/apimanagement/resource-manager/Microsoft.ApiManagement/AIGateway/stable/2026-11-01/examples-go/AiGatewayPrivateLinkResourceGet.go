package armaigateway_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/aigateway/armaigateway"
)

// Generated from example definition: 2026-11-01/AiGatewayPrivateLinkResourceGet.json
func ExamplePrivateLinkResourcesClient_Get() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armaigateway.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewPrivateLinkResourcesClient().Get(ctx, "example-rg", "example-gateway", "Gateway", nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armaigateway.PrivateLinkResourcesClientGetResponse{
	// 	PrivateLinkResource: armaigateway.PrivateLinkResource{
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.ApiManagement/aigateways/example-gateway/privateLinkResources/Gateway"),
	// 		Name: to.Ptr("Gateway"),
	// 		Type: to.Ptr("Microsoft.ApiManagement/aigateways/privateLinkResources"),
	// 		Properties: &armaigateway.PrivateLinkResourceProperties{
	// 			GroupID: to.Ptr("Gateway"),
	// 			RequiredMembers: []*string{
	// 				to.Ptr("Gateway"),
	// 			},
	// 			RequiredZoneNames: []*string{
	// 				to.Ptr("privatelink.westus2.aigateway.azure-api.net"),
	// 			},
	// 		},
	// 	},
	// }
}
