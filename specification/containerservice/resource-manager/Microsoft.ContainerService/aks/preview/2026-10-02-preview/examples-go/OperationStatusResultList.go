package armcontainerservice_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/containerservice/armcontainerservice/v10"
)

// Generated from example definition: 2026-10-02-preview/OperationStatusResultList.json
func ExampleOperationStatusResultClient_NewListPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armcontainerservice.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewOperationStatusResultClient().NewListPager("rg1", "clustername1", nil)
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
		// page = armcontainerservice.OperationStatusResultClientListResponse{
		// 	OperationStatusResultList: armcontainerservice.OperationStatusResultList{
		// 		Value: []*armcontainerservice.OperationStatusResult{
		// 			{
		// 				Name: to.Ptr("d11edb09-6e27-429f-9fe5-17baf773bc4a"),
		// 				ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.ContainerService/managedClusters/clustername1/operations/d11edb09-6e27-429f-9fe5-17baf773bc4a"),
		// 				PercentComplete: to.Ptr[float64](40),
		// 				StartTime: to.Ptr(time.Date(2023, time.July, 26, 12, 14, 26, 317942800, time.UTC)),
		// 				Status: to.Ptr("InProgress"),
		// 				OperationType: to.Ptr("PutManagedCluster"),
		// 				SubOperationType: to.Ptr("Upgrading"),
		// 			},
		// 			{
		// 				Name: to.Ptr("d11edb09-6e27-429f-9fe5-17baf773bc4b"),
		// 				EndTime: to.Ptr(time.Date(2023, time.July, 26, 12, 14, 50, 317942800, time.UTC)),
		// 				Error: &armcontainerservice.ErrorDetail{
		// 					Code: to.Ptr("ReconcileAgentPoolIdentityError"),
		// 					Message: to.Ptr("Reconcile agent pool nodepool1 identity failed"),
		// 				},
		// 				ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.ContainerService/managedClusters/clustername1/operations/d11edb09-6e27-429f-9fe5-17baf773bc4b"),
		// 				StartTime: to.Ptr(time.Date(2023, time.July, 26, 12, 14, 26, 317942800, time.UTC)),
		// 				Status: to.Ptr("Failed"),
		// 				OperationType: to.Ptr("PutManagedCluster"),
		// 				SubOperationType: to.Ptr("Updating"),
		// 			},
		// 		},
		// 	},
		// }
	}
}
