package armaigateway_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/aigateway/armaigateway"
)

// Generated from example definition: 2026-11-01/AiGatewayPrivateEndpointConnectionList.json
func ExamplePrivateEndpointConnectionsClient_NewListByAiGatewayPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armaigateway.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewPrivateEndpointConnectionsClient().NewListByAiGatewayPager("example-rg", "example-gateway", nil)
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
		// page = armaigateway.PrivateEndpointConnectionsClientListByAiGatewayResponse{
		// 	PrivateEndpointConnectionListResult: armaigateway.PrivateEndpointConnectionListResult{
		// 		Value: []*armaigateway.PrivateEndpointConnection{
		// 			{
		// 				ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.ApiManagement/aigateways/example-gateway/privateEndpointConnections/33333333-3333-3333-3333-333333333333"),
		// 				Name: to.Ptr("33333333-3333-3333-3333-333333333333"),
		// 				Type: to.Ptr("Microsoft.ApiManagement/aigateways/privateEndpointConnections"),
		// 				Properties: &armaigateway.PrivateEndpointConnectionProperties{
		// 					PrivateEndpoint: &armaigateway.PrivateEndpoint{
		// 						ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.Network/privateEndpoints/example-pe"),
		// 					},
		// 					PrivateLinkServiceConnectionState: &armaigateway.PrivateLinkServiceConnectionState{
		// 						Status: to.Ptr(armaigateway.PrivateEndpointServiceConnectionStatusApproved),
		// 						Description: to.Ptr("Approved by administrator."),
		// 						ActionsRequired: to.Ptr("None"),
		// 					},
		// 					GroupIDs: []*string{
		// 						to.Ptr("Gateway"),
		// 					},
		// 					ProvisioningState: to.Ptr(armaigateway.PrivateEndpointConnectionProvisioningStateSucceeded),
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
