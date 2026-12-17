package armconfluent_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/confluent/armconfluent/v2"
)

// Generated from example definition: 2026-10-21-preview/NetworkGatewayResources_CreateOrReplace_MaximumSet_Gen.json
func ExampleNetworkGatewayResourcesClient_BeginCreateOrReplace() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armconfluent.NewClientFactory("DC34558A-05D3-4370-AED8-75E60B381F94", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewNetworkGatewayResourcesClient().BeginCreateOrReplace(ctx, "rgconfluent", "myOrganization", "env-abc123", "gw-def456", armconfluent.NetworkGatewayResource{
		Properties: &armconfluent.NetworkGatewayProperties{
			NetworkGatewayName: to.Ptr("my-network-gateway"),
			Region:             to.Ptr("eastus"),
			Dictionary: []*armconfluent.KeyValuePair{
				{
					Key:   to.Ptr("gatewayType"),
					Value: to.Ptr("PrivateNetworkInterface"),
				},
			},
		},
	}, nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	res, err := poller.PollUntilDone(ctx, nil)
	if err != nil {
		log.Fatalf("failed to poll the result: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armconfluent.NetworkGatewayResourcesClientCreateOrReplaceResponse{
	// 	NetworkGatewayResource: armconfluent.NetworkGatewayResource{
	// 		ID: to.Ptr("/subscriptions/DC34558A-05D3-4370-AED8-75E60B381F94/resourceGroups/rgconfluent/providers/Microsoft.Confluent/organizations/myOrganization/environments/env-abc123/networkGateways/gw-def456"),
	// 		Name: to.Ptr("gw-def456"),
	// 		Type: to.Ptr("Microsoft.Confluent/organizations/environments/networkGateways"),
	// 		Properties: &armconfluent.NetworkGatewayProperties{
	// 			NetworkGatewayName: to.Ptr("my-network-gateway"),
	// 			Region: to.Ptr("eastus"),
	// 			Metadata: &armconfluent.SCMetadataEntity{
	// 				Self: to.Ptr("https://api.confluent.cloud/networking/v1/gateways/gw-def456"),
	// 				ResourceName: to.Ptr("gw-def456"),
	// 				CreatedTimestamp: to.Ptr("2026-01-15T10:00:00Z"),
	// 				UpdatedTimestamp: to.Ptr("2026-01-15T10:05:00Z"),
	// 				DeletedTimestamp: to.Ptr(""),
	// 			},
	// 			ProvisioningState: to.Ptr(armconfluent.ProvisionStateSucceeded),
	// 			Dictionary: []*armconfluent.KeyValuePair{
	// 				{
	// 					Key: to.Ptr("gatewayType"),
	// 					Value: to.Ptr("PrivateNetworkInterface"),
	// 				},
	// 			},
	// 		},
	// 	},
	// }
}
