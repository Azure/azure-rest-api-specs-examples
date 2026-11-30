package armdigitalassets_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/digitalassets/armdigitalassets"
)

// Generated from example definition: 2025-09-01-preview/Partitions_CreateOrUpdate.json
func ExamplePartitionsClient_BeginCreateOrUpdate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armdigitalassets.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewPartitionsClient().BeginCreateOrUpdate(ctx, "testrg", "Jack", "Partition1", armdigitalassets.Partition{
		Location: to.Ptr("eastus"),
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
	// res = armdigitalassets.PartitionsClientCreateOrUpdateResponse{
	// 	Partition: armdigitalassets.Partition{
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/testrg/providers/Microsoft.DigitalAssets/zkpRollups/Jack/partitions/Partition1"),
	// 		Name: to.Ptr("Partition1"),
	// 		Type: to.Ptr("Microsoft.DigitalAssets/zkpRollups/partitions"),
	// 		Location: to.Ptr("eastus"),
	// 		Tags: map[string]*string{
	// 		},
	// 		SystemData: &armdigitalassets.SystemData{
	// 			CreatedBy: to.Ptr("user@example.com"),
	// 			CreatedByType: to.Ptr(armdigitalassets.CreatedByTypeUser),
	// 			CreatedAt: to.Ptr(time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC)),
	// 			LastModifiedBy: to.Ptr("user@example.com"),
	// 			LastModifiedByType: to.Ptr(armdigitalassets.CreatedByTypeUser),
	// 			LastModifiedAt: to.Ptr(time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC)),
	// 		},
	// 		Properties: &armdigitalassets.PartitionProperties{
	// 			ProvisioningState: to.Ptr(armdigitalassets.ProvisioningStateSucceeded),
	// 			OperationalStatus: &armdigitalassets.OperationalStatus{
	// 				Status: to.Ptr("Available"),
	// 				EvaluatedAt: to.Ptr(time.Date(2026, time.September, 18, 14, 30, 0, 0, time.UTC)),
	// 				ValidUntil: to.Ptr(time.Date(2026, time.September, 18, 14, 32, 0, 0, time.UTC)),
	// 			},
	// 		},
	// 	},
	// }
}
