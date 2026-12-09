package armbulkactions_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/compute/armbulkactions"
)

// Generated from example definition: 2026-10-16/BulkCreate_VirtualMachinesGetOperationStatus.json
func ExampleBulkCreateClient_NewVirtualMachinesGetOperationStatusPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armbulkactions.NewClientFactory("57018409-63ae-4ec4-91ef-57bafe128d74", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewBulkCreateClient().NewVirtualMachinesGetOperationStatusPager("rg-bulk-create", "eastus", "fb5e3fe5-f509-4d7c-8f6a-fe65eeef921e", nil)
	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			log.Fatalf("failed to advance page: %v", err)
		}
		for _, v := range page.Results {
			// You could use page here. We use blank identifier for just demo purposes.
			_ = v
		}
		// If the HTTP response code is 200 as defined in example definition, your page structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
		// page = armbulkactions.BulkCreateClientVirtualMachinesGetOperationStatusResponse{
		// 	BulkCreateOperationStatusListResult: armbulkactions.BulkCreateOperationStatusListResult{
		// 		Results: []*armbulkactions.ResourceOperation{
		// 			{
		// 				ResourceID: to.Ptr("/subscriptions/57018409-63ae-4ec4-91ef-57bafe128d74/resourceGroups/rg-bulk-create/providers/Microsoft.Compute/virtualMachines/fb5e3fe5-f509-4d7c-8f6a-fe65eeef921e_0"),
		// 				Operation: &armbulkactions.ResourceOperationDetails{
		// 					OperationID: to.Ptr("8fb50491-7b2a-4cf6-b354-d6dafab81bd8"),
		// 					ResourceID: to.Ptr("/subscriptions/57018409-63ae-4ec4-91ef-57bafe128d74/resourceGroups/rg-bulk-create/providers/Microsoft.Compute/virtualMachines/fb5e3fe5-f509-4d7c-8f6a-fe65eeef921e_0"),
		// 					OpType: to.Ptr(armbulkactions.ResourceOperationTypeCreate),
		// 					SubscriptionID: to.Ptr("57018409-63ae-4ec4-91ef-57bafe128d74"),
		// 					State: to.Ptr(armbulkactions.OperationStateSucceeded),
		// 					CompletedAt: to.Ptr(time.Date(2026, time.October, 16, 10, 5, 0, 0, time.UTC)),
		// 				},
		// 				VirtualMachineInfo: &armbulkactions.VirtualMachineInfo{
		// 					Name: to.Ptr("fb5e3fe5-f509-4d7c-8f6a-fe65eeef921e_0"),
		// 					VMSize: to.Ptr("Standard_D2s_v5"),
		// 					Zone: to.Ptr("1"),
		// 				},
		// 			},
		// 			{
		// 				ResourceID: to.Ptr("/subscriptions/57018409-63ae-4ec4-91ef-57bafe128d74/resourceGroups/rg-bulk-create/providers/Microsoft.Compute/virtualMachines/fb5e3fe5-f509-4d7c-8f6a-fe65eeef921e_1"),
		// 				Operation: &armbulkactions.ResourceOperationDetails{
		// 					OperationID: to.Ptr("d2842ee3-c4d1-4440-bea6-cbce1e0dc822"),
		// 					ResourceID: to.Ptr("/subscriptions/57018409-63ae-4ec4-91ef-57bafe128d74/resourceGroups/rg-bulk-create/providers/Microsoft.Compute/virtualMachines/fb5e3fe5-f509-4d7c-8f6a-fe65eeef921e_1"),
		// 					OpType: to.Ptr(armbulkactions.ResourceOperationTypeCreate),
		// 					SubscriptionID: to.Ptr("57018409-63ae-4ec4-91ef-57bafe128d74"),
		// 					State: to.Ptr(armbulkactions.OperationStateSucceeded),
		// 					CompletedAt: to.Ptr(time.Date(2026, time.October, 16, 10, 5, 0, 0, time.UTC)),
		// 				},
		// 				VirtualMachineInfo: &armbulkactions.VirtualMachineInfo{
		// 					Name: to.Ptr("fb5e3fe5-f509-4d7c-8f6a-fe65eeef921e_1"),
		// 					VMSize: to.Ptr("Standard_D2s_v5"),
		// 					Zone: to.Ptr("1"),
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
