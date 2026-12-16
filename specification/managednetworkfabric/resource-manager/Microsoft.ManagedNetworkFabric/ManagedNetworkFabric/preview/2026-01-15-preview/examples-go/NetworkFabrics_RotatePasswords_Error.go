package armmanagednetworkfabric_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/managednetworkfabric/armmanagednetworkfabric/v3"
)

// Generated from example definition: 2026-01-15-preview/NetworkFabrics_RotatePasswords_Error.json
func ExampleNetworkFabricsClient_BeginRotatePasswords_totalFailureToRotatePasswords() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armmanagednetworkfabric.NewClientFactory("1234ABCD-0A1B-1234-5678-123456ABCDEF", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewNetworkFabricsClient().BeginRotatePasswords(ctx, "example-rg", "example-fabric", nil)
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
	// res = armmanagednetworkfabric.NetworkFabricsClientRotatePasswordsResponse{
	// 	NetworkFabricRotatePasswordsResponse: armmanagednetworkfabric.NetworkFabricRotatePasswordsResponse{
	// 		ID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/providers/Microsoft.ManagedNetworkFabric/locations/UKSOUTH/operationStatuses/b7c3d8f2-56e4-4a9b-8c7d-123456789ABC*1234567890ABCDEF1234567890ABCDEF1234567890ABCDEF1234567890ABCDEF"),
	// 		ResourceID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/networkFabrics/example-fabric"),
	// 		StartTime: to.Ptr(time.Date(2025, time.September, 25, 8, 6, 0, 912000000, time.UTC)),
	// 		EndTime: to.Ptr(time.Date(2025, time.September, 25, 9, 10, 0, 743000000, time.UTC)),
	// 		Status: to.Ptr("Failed"),
	// 		Error: &armmanagednetworkfabric.ErrorDetail{
	// 			Code: to.Ptr("RotationFailed"),
	// 			Message: to.Ptr("Rotation failed for all devices. Please address any issues and perform resync operations for the affected devices."),
	// 		},
	// 		Operations: []*armmanagednetworkfabric.OperationStatusResult{
	// 			{
	// 				ResourceID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/networkFabrics/example-fabric"),
	// 				Status: to.Ptr("Failed"),
	// 				Error: &armmanagednetworkfabric.ErrorDetail{
	// 					Code: to.Ptr("CouldNotConnect"),
	// 					Message: to.Ptr("Could not connect to the Terminal Server to configure new passwords."),
	// 				},
	// 			},
	// 			{
	// 				ResourceID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourcegroups/example-rg/providers/Microsoft.ManagedNetworkFabric/networkDevices/example-device-1"),
	// 				Status: to.Ptr("Failed"),
	// 				Error: &armmanagednetworkfabric.ErrorDetail{
	// 					Code: to.Ptr("CouldNotConnect"),
	// 					Message: to.Ptr("Could not connect to the Network Device to configure new passwords."),
	// 				},
	// 			},
	// 			{
	// 				ResourceID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourcegroups/example-rg/providers/Microsoft.ManagedNetworkFabric/networkDevices/example-device-2"),
	// 				Status: to.Ptr("Failed"),
	// 				Error: &armmanagednetworkfabric.ErrorDetail{
	// 					Code: to.Ptr("CouldNotConnect"),
	// 					Message: to.Ptr("Could not connect to the Network Device to configure new passwords."),
	// 				},
	// 			},
	// 			{
	// 				ResourceID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourcegroups/example-rg/providers/Microsoft.ManagedNetworkFabric/networkDevices/example-device-3"),
	// 				Status: to.Ptr("Failed"),
	// 				Error: &armmanagednetworkfabric.ErrorDetail{
	// 					Code: to.Ptr("CouldNotConnect"),
	// 					Message: to.Ptr("Could not connect to the Network Device to configure new passwords."),
	// 				},
	// 			},
	// 			{
	// 				ResourceID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourcegroups/example-rg/providers/Microsoft.ManagedNetworkFabric/networkDevices/example-device-4"),
	// 				Status: to.Ptr("Failed"),
	// 				Error: &armmanagednetworkfabric.ErrorDetail{
	// 					Code: to.Ptr("CouldNotConnect"),
	// 					Message: to.Ptr("Could not connect to the Network Device to configure new passwords."),
	// 				},
	// 			},
	// 		},
	// 	},
	// }
}
