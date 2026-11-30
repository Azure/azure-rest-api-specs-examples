package armdigitalassets_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/digitalassets/armdigitalassets"
)

// Generated from example definition: 2025-09-01-preview/Partitions_ListByParent.json
func ExamplePartitionsClient_NewListByParentPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armdigitalassets.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewPartitionsClient().NewListByParentPager("testrg", "Jack", nil)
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
		// page = armdigitalassets.PartitionsClientListByParentResponse{
		// 	PartitionListResult: armdigitalassets.PartitionListResult{
		// 		Value: []*armdigitalassets.Partition{
		// 			{
		// 				ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/testrg/providers/Microsoft.DigitalAssets/zkpRollups/Jack/partitions/Partition1"),
		// 				Name: to.Ptr("Partition1"),
		// 				Type: to.Ptr("Microsoft.DigitalAssets/zkpRollups/partitions"),
		// 				Location: to.Ptr("eastus"),
		// 				Tags: map[string]*string{
		// 				},
		// 				SystemData: &armdigitalassets.SystemData{
		// 					CreatedBy: to.Ptr("user@example.com"),
		// 					CreatedByType: to.Ptr(armdigitalassets.CreatedByTypeUser),
		// 					CreatedAt: to.Ptr(time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC)),
		// 					LastModifiedBy: to.Ptr("user@example.com"),
		// 					LastModifiedByType: to.Ptr(armdigitalassets.CreatedByTypeUser),
		// 					LastModifiedAt: to.Ptr(time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC)),
		// 				},
		// 				Properties: &armdigitalassets.PartitionProperties{
		// 					ProvisioningState: to.Ptr(armdigitalassets.ProvisioningStateSucceeded),
		// 					OperationalStatus: &armdigitalassets.OperationalStatus{
		// 						Status: to.Ptr("Available"),
		// 						EvaluatedAt: to.Ptr(time.Date(2026, time.September, 18, 14, 30, 0, 0, time.UTC)),
		// 						ValidUntil: to.Ptr(time.Date(2026, time.September, 18, 14, 32, 0, 0, time.UTC)),
		// 					},
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
