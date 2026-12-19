package armenclave_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/enclave/armenclave/v2"
)

// Generated from example definition: 2026-10-01-preview/CommunityEndpoints_CreateOrUpdate.json
func ExampleCommunityEndpointsClient_BeginCreateOrUpdate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armenclave.NewClientFactory("73CEECEF-2C30-488E-946F-D20F414D99BA", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewCommunityEndpointsClient().BeginCreateOrUpdate(ctx, "rgopenapi", "TestMyCommunity", "TestMyCommunityEndpoint", armenclave.CommunityEndpointResource{
		Properties: &armenclave.CommunityEndpointProperties{
			RuleCollection: []*armenclave.CommunityEndpointDestinationRule{
				{
					DestinationType: to.Ptr(armenclave.DestinationTypeFQDNTag),
					Destination:     to.Ptr("foo.example.com"),
					Ports:           to.Ptr("443"),
					Protocols: []*armenclave.CommunityEndpointProtocol{
						to.Ptr(armenclave.CommunityEndpointProtocolTCP),
					},
					TransitHubResourceID: to.Ptr("/subscriptions/c64f6eca-bdc5-4bc2-88d6-f8f1dc23f86c/resourceGroups/testrg/providers/Microsoft.Mission/communities/TestMyCommunity/transitHubs/TestThName"),
					Direction:            to.Ptr(armenclave.RuleDirectionOutbound),
				},
			},
			UpdateMode: to.Ptr(armenclave.UpdateModeAutomatic),
		},
		Tags: map[string]*string{
			"sampletag": to.Ptr("samplevalue"),
		},
		Location: to.Ptr("West US"),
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
	// res = armenclave.CommunityEndpointsClientCreateOrUpdateResponse{
	// 	CommunityEndpointResource: armenclave.CommunityEndpointResource{
	// 		Properties: &armenclave.CommunityEndpointProperties{
	// 			RuleCollection: []*armenclave.CommunityEndpointDestinationRule{
	// 				{
	// 					DestinationType: to.Ptr(armenclave.DestinationTypeFQDNTag),
	// 					Destination: to.Ptr("foo.example.com"),
	// 					Ports: to.Ptr("443"),
	// 					Protocols: []*armenclave.CommunityEndpointProtocol{
	// 						to.Ptr(armenclave.CommunityEndpointProtocolTCP),
	// 					},
	// 					TransitHubResourceID: to.Ptr("/subscriptions/c64f6eca-bdc5-4bc2-88d6-f8f1dc23f86c/resourceGroups/testrg/providers/Microsoft.Mission/communities/TestMyCommunity/transitHubs/TestThName"),
	// 					Direction: to.Ptr(armenclave.RuleDirectionOutbound),
	// 				},
	// 			},
	// 			UpdateMode: to.Ptr(armenclave.UpdateModeAutomatic),
	// 			ProvisioningState: to.Ptr(armenclave.ProvisioningStateSucceeded),
	// 		},
	// 		Tags: map[string]*string{
	// 			"sampletag": to.Ptr("samplevalue"),
	// 		},
	// 		Location: to.Ptr("West US"),
	// 		ID: to.Ptr("/subscriptions/73CEECEF-2C30-488E-946F-D20F414D99BA/resourceGroups/rgopenapi/providers/Microsoft.Mission/communities/TestMyCommunity/communityEndpoints/TestMyCommunityEndpoint"),
	// 		Name: to.Ptr("TestMyCommunityEndpoint"),
	// 		Type: to.Ptr("Microsoft.Mission/communties/communityendpoints"),
	// 		SystemData: &armenclave.SystemData{
	// 			CreatedBy: to.Ptr("myAlias"),
	// 			CreatedByType: to.Ptr(armenclave.CreatedByTypeUser),
	// 			CreatedAt: to.Ptr(time.Date(2023, time.March, 17, 20, 43, 17, 760000000, time.UTC)),
	// 			LastModifiedBy: to.Ptr("myAlias"),
	// 			LastModifiedByType: to.Ptr(armenclave.CreatedByTypeUser),
	// 			LastModifiedAt: to.Ptr(time.Date(2023, time.March, 17, 20, 43, 17, 760000000, time.UTC)),
	// 		},
	// 	},
	// }
}
