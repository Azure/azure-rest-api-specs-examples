package armmanagednetworkfabric_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/managednetworkfabric/armmanagednetworkfabric/v3"
)

// Generated from example definition: 2026-01-15-preview/EdgeConnectors_Create.json
func ExampleEdgeConnectorsClient_BeginCreate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armmanagednetworkfabric.NewClientFactory("1234ABCD-0A1B-1234-5678-123456ABCDEF", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewEdgeConnectorsClient().BeginCreate(ctx, "example-rg", "example-edgeConnector", armmanagednetworkfabric.EdgeConnector{
		Location: to.Ptr("eastus"),
		Tags: map[string]*string{
			"environment": to.Ptr("production"),
			"site":        to.Ptr("factory-floor"),
		},
		Properties: &armmanagednetworkfabric.EdgeConnectorProperties{
			Version:           to.Ptr("1.0.0"),
			ConnectivityModel: to.Ptr(armmanagednetworkfabric.ConnectivityModelDirect),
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
	// res = armmanagednetworkfabric.EdgeConnectorsClientCreateResponse{
	// 	EdgeConnector: armmanagednetworkfabric.EdgeConnector{
	// 		ID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/edgeConnectors/example-edgeConnector"),
	// 		Name: to.Ptr("example-edgeConnector"),
	// 		Type: to.Ptr("Microsoft.ManagedNetworkFabric/edgeConnectors"),
	// 		Location: to.Ptr("eastus"),
	// 		Tags: map[string]*string{
	// 			"environment": to.Ptr("production"),
	// 			"site": to.Ptr("factory-floor"),
	// 		},
	// 		SystemData: &armmanagednetworkfabric.SystemData{
	// 			CreatedBy: to.Ptr("example@contoso.com"),
	// 			CreatedByType: to.Ptr(armmanagednetworkfabric.CreatedByTypeUser),
	// 			CreatedAt: to.Ptr(time.Date(2026, time.April, 15, 0, 0, 0, 0, time.UTC)),
	// 			LastModifiedBy: to.Ptr("example@contoso.com"),
	// 			LastModifiedByType: to.Ptr(armmanagednetworkfabric.CreatedByTypeUser),
	// 			LastModifiedAt: to.Ptr(time.Date(2026, time.April, 15, 0, 0, 0, 0, time.UTC)),
	// 		},
	// 		Properties: &armmanagednetworkfabric.EdgeConnectorProperties{
	// 			Version: to.Ptr("1.0.0"),
	// 			ProvisioningState: to.Ptr(armmanagednetworkfabric.ProvisioningStateSucceeded),
	// 			ManagedFabricIDs: []*string{
	// 			},
	// 			ConnectivityModel: to.Ptr(armmanagednetworkfabric.ConnectivityModelDirect),
	// 		},
	// 	},
	// }
}
