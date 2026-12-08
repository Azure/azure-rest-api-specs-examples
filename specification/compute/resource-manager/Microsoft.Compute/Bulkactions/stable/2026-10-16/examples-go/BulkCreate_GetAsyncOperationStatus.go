package armbulkactions_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/compute/armbulkactions"
)

// Generated from example definition: 2026-10-16/BulkCreate_GetAsyncOperationStatus.json
func ExampleBulkCreateClient_GetAsyncOperationStatus_getTheStatusOfACompletedBulkCreateOperation() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armbulkactions.NewClientFactory("57018409-63ae-4ec4-91ef-57bafe128d74", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewBulkCreateClient().GetAsyncOperationStatus(ctx, "eastus", "58dcb168-d2d0-42a2-8c38-b2650682c369", nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armbulkactions.BulkCreateClientGetAsyncOperationStatusResponse{
	// 	OperationStatusResult: armbulkactions.OperationStatusResult{
	// 		ID: to.Ptr("/subscriptions/57018409-63ae-4ec4-91ef-57bafe128d74/providers/Microsoft.Compute/locations/eastus/bulkCreate/58dcb168-d2d0-42a2-8c38-b2650682c369"),
	// 		Name: to.Ptr("58dcb168-d2d0-42a2-8c38-b2650682c369"),
	// 		Status: to.Ptr("Succeeded"),
	// 		StartTime: to.Ptr(time.Date(2026, time.October, 16, 10, 0, 0, 0, time.UTC)),
	// 		EndTime: to.Ptr(time.Date(2026, time.October, 16, 10, 5, 0, 0, time.UTC)),
	// 	},
	// }
}
