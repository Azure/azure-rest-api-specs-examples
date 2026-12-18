package armenclave_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/enclave/armenclave/v2"
)

// Generated from example definition: 2026-10-01-preview/CommunityEndpoints_Sync.json
func ExampleCommunityEndpointsClient_BeginSync() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armenclave.NewClientFactory("CA1CB369-DD26-4DB2-9D43-9AFEF0F22093", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewCommunityEndpointsClient().BeginSync(ctx, "rgopenapi", "TestMyCommunity", "TestMyCommunityEndpoint", nil)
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
	// res = armenclave.CommunityEndpointsClientSyncResponse{
	// 	CommunityEndpointResource: armenclave.CommunityEndpointResource{
	// 		ID: to.Ptr("/subscriptions/CA1CB369-DD26-4DB2-9D43-9AFEF0F22093/resourceGroups/rgopenapi/providers/Microsoft.Mission/communities/TestMyCommunity/communityEndpoints/TestMyCommunityEndpoint"),
	// 		Name: to.Ptr("TestMyCommunityEndpoint"),
	// 		Type: to.Ptr("Microsoft.Mission/communities/communityEndpoints"),
	// 		Location: to.Ptr("westus"),
	// 		Properties: &armenclave.CommunityEndpointProperties{
	// 			RuleCollection: []*armenclave.CommunityEndpointDestinationRule{
	// 				{
	// 					EndpointRuleName: to.Ptr("rule1"),
	// 					DestinationType: to.Ptr(armenclave.DestinationTypeFQDN),
	// 					Destination: to.Ptr("foo.example.com"),
	// 					Ports: to.Ptr("443"),
	// 					Protocols: []*armenclave.CommunityEndpointProtocol{
	// 						to.Ptr(armenclave.CommunityEndpointProtocolTCP),
	// 					},
	// 				},
	// 			},
	// 			ProvisioningState: to.Ptr(armenclave.ProvisioningStateSucceeded),
	// 		},
	// 	},
	// }
}
