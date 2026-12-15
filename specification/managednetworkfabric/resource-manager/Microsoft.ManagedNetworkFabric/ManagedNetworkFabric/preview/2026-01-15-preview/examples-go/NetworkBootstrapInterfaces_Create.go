package armmanagednetworkfabric_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/managednetworkfabric/armmanagednetworkfabric/v3"
)

// Generated from example definition: 2026-01-15-preview/NetworkBootstrapInterfaces_Create.json
func ExampleNetworkBootstrapInterfacesClient_BeginCreate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armmanagednetworkfabric.NewClientFactory("1234ABCD-0A1B-1234-5678-123456ABCDEF", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewNetworkBootstrapInterfacesClient().BeginCreate(ctx, "example-rg", "example-device", "example-interface", armmanagednetworkfabric.NetworkBootstrapInterface{
		Properties: &armmanagednetworkfabric.NetworkBootstrapInterfaceProperties{
			Annotation:            to.Ptr("annotation"),
			AdministrativeState:   to.Ptr(armmanagednetworkfabric.AdministrativeStateEnabled),
			InterfaceType:         to.Ptr(armmanagednetworkfabric.InterfaceTypeManagement),
			AdditionalDescription: to.Ptr("additionalDescription"),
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
	// res = armmanagednetworkfabric.NetworkBootstrapInterfacesClientCreateResponse{
	// 	NetworkBootstrapInterface: armmanagednetworkfabric.NetworkBootstrapInterface{
	// 		Properties: &armmanagednetworkfabric.NetworkBootstrapInterfaceProperties{
	// 			Annotation: to.Ptr("annotation"),
	// 			AdministrativeState: to.Ptr(armmanagednetworkfabric.AdministrativeStateEnabled),
	// 			InterfaceType: to.Ptr(armmanagednetworkfabric.InterfaceTypeManagement),
	// 			AdditionalDescription: to.Ptr("additionalDescription"),
	// 			ProvisioningState: to.Ptr(armmanagednetworkfabric.ProvisioningStateAccepted),
	// 			PhysicalIdentifier: to.Ptr("physicalIdentifier"),
	// 			ConnectedTo: to.Ptr("connectedTo"),
	// 			Description: to.Ptr("description"),
	// 			IPv4Address: to.Ptr("10.10.10.10"),
	// 			IPv6Address: to.Ptr("2001:0db8:85a3:0000:0000:8a2e:0370:7334"),
	// 		},
	// 		ID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourcegroups/example-rg/providers/Microsoft.ManagedNetworkFabric/networkBootstrapDevices/example-device/networkBootstrapInterfaces/example-interface"),
	// 		Name: to.Ptr("example-interface"),
	// 		Type: to.Ptr("microsoft.managednetworkfabric/networkBootstrapDevices/networkBootstrapInterfaces"),
	// 		SystemData: &armmanagednetworkfabric.SystemData{
	// 			CreatedBy: to.Ptr("email@address.com"),
	// 			CreatedByType: to.Ptr(armmanagednetworkfabric.CreatedByTypeUser),
	// 			CreatedAt: to.Ptr(time.Date(2023, time.June, 9, 4, 51, 41, 251000000, time.UTC)),
	// 			LastModifiedBy: to.Ptr("UserId"),
	// 			LastModifiedByType: to.Ptr(armmanagednetworkfabric.CreatedByTypeUser),
	// 			LastModifiedAt: to.Ptr(time.Date(2023, time.June, 9, 4, 51, 41, 251000000, time.UTC)),
	// 		},
	// 	},
	// }
}
