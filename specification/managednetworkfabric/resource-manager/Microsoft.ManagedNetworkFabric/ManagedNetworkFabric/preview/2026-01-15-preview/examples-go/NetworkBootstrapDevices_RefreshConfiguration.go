package armmanagednetworkfabric_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/managednetworkfabric/armmanagednetworkfabric/v3"
)

// Generated from example definition: 2026-01-15-preview/NetworkBootstrapDevices_RefreshConfiguration.json
func ExampleNetworkBootstrapDevicesClient_BeginRefreshConfiguration() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armmanagednetworkfabric.NewClientFactory("1234ABCD-0A1B-1234-5678-123456ABCDEF", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewNetworkBootstrapDevicesClient().BeginRefreshConfiguration(ctx, "example-rg", "example-device", nil)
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
	// res = armmanagednetworkfabric.NetworkBootstrapDevicesClientRefreshConfigurationResponse{
	// 	NetworkBootstrapDeviceRefreshConfigurationResponse: armmanagednetworkfabric.NetworkBootstrapDeviceRefreshConfigurationResponse{
	// 		ID: to.Ptr("/Subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/networkBootstrapDevices/example-device"),
	// 		Name: to.Ptr("example-device"),
	// 		Status: to.Ptr("Failed"),
	// 		PercentComplete: to.Ptr[float64](18),
	// 		StartTime: to.Ptr(time.Date(2025, time.June, 30, 12, 5, 45, 36000000, time.UTC)),
	// 		EndTime: to.Ptr(time.Date(2025, time.June, 30, 12, 5, 45, 36000000, time.UTC)),
	// 		Error: &armmanagednetworkfabric.ErrorDetail{
	// 			Code: to.Ptr("404"),
	// 			Message: to.Ptr("Resource not found"),
	// 			Target: to.Ptr("example-target"),
	// 			Details: []*armmanagednetworkfabric.ErrorDetail{
	// 			},
	// 			AdditionalInfo: []*armmanagednetworkfabric.ErrorAdditionalInfo{
	// 				{
	// 					Type: to.Ptr("example-additional-info-type"),
	// 					Info: map[string]any{
	// 					},
	// 				},
	// 			},
	// 		},
	// 	},
	// }
}
