package armmanagednetworkfabric_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/managednetworkfabric/armmanagednetworkfabric/v3"
)

// Generated from example definition: 2026-01-15-preview/NetworkFabrics_ValidateConfiguration.json
func ExampleNetworkFabricsClient_BeginValidateConfiguration() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armmanagednetworkfabric.NewClientFactory("0000ABCD-0A0B-0000-0000-000000ABCDEF", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewNetworkFabricsClient().BeginValidateConfiguration(ctx, "example-rg", "example-fabric", armmanagednetworkfabric.ValidateConfigurationProperties{
		ValidateAction: to.Ptr(armmanagednetworkfabric.ValidateActionCabling),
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
	// res = armmanagednetworkfabric.NetworkFabricsClientValidateConfigurationResponse{
	// 	ValidateConfigurationResponseV2: armmanagednetworkfabric.ValidateConfigurationResponseV2{
	// 		ID: to.Ptr("/subscriptions/0000ABCD-0A0B-0000-0000-000000ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/networkFabrics/example-fabric"),
	// 		Name: to.Ptr("example-fabric"),
	// 		Status: to.Ptr("Succeeded"),
	// 		PercentComplete: to.Ptr[float64](97),
	// 		StartTime: to.Ptr(time.Date(2026, time.January, 20, 9, 23, 44, 156000000, time.UTC)),
	// 		EndTime: to.Ptr(time.Date(2026, time.January, 20, 9, 23, 44, 156000000, time.UTC)),
	// 		Operations: []*armmanagednetworkfabric.OperationStatusResult{
	// 			{
	// 				ID: to.Ptr("/subscriptions/0000ABCD-0A0B-0000-0000-000000ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/networkFabrics/example-fabric"),
	// 				ResourceID: to.Ptr("/subscriptions/0000ABCD-0A0B-0000-0000-000000ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/networkFabrics/example-fabric"),
	// 				Name: to.Ptr("example-fabric"),
	// 				Status: to.Ptr("Failed"),
	// 				PercentComplete: to.Ptr[float64](69),
	// 				StartTime: to.Ptr(time.Date(2025, time.June, 30, 12, 4, 42, 871000000, time.UTC)),
	// 				EndTime: to.Ptr(time.Date(2025, time.June, 30, 12, 4, 42, 871000000, time.UTC)),
	// 				Operations: []*armmanagednetworkfabric.OperationStatusResult{
	// 				},
	// 				Error: &armmanagednetworkfabric.ErrorDetail{
	// 					Code: to.Ptr("400"),
	// 					Message: to.Ptr("Invalid request"),
	// 					Target: to.Ptr("example-target"),
	// 					Details: []*armmanagednetworkfabric.ErrorDetail{
	// 					},
	// 					AdditionalInfo: []*armmanagednetworkfabric.ErrorAdditionalInfo{
	// 						{
	// 							Type: to.Ptr("example-type"),
	// 							Info: map[string]any{
	// 							},
	// 						},
	// 					},
	// 				},
	// 			},
	// 		},
	// 		ResourceID: to.Ptr("/subscriptions/0000ABCD-0A0B-0000-0000-000000ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/networkFabrics/example-fabric"),
	// 		Properties: &armmanagednetworkfabric.ValidateConfigurationResponseProperties{
	// 			ConfigurationState: to.Ptr(armmanagednetworkfabric.ConfigurationStateSucceeded),
	// 			URL: to.Ptr("https://ActionDetails"),
	// 		},
	// 	},
	// }
}
