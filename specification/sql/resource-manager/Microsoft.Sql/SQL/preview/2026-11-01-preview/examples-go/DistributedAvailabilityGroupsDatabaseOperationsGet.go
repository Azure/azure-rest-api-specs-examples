package armsql_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/sql/armsql/v2"
)

// Generated from example definition: 2026-11-01-preview/DistributedAvailabilityGroupsDatabaseOperationsGet.json
func ExampleDistributedAvailabilityGroupsDatabaseOperationsClient_Get() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armsql.NewClientFactory("00000000-1111-2222-3333-444444444444", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewDistributedAvailabilityGroupsDatabaseOperationsClient().Get(ctx, "testrg", "testcl", "dag", "7f3c2a1e-5b4d-4c8e-9a6f-0d1e2b3c4d5e", nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armsql.DistributedAvailabilityGroupsDatabaseOperationsClientGetResponse{
	// 	DistributedAvailabilityGroupDatabaseOperation: armsql.DistributedAvailabilityGroupDatabaseOperation{
	// 		Properties: &armsql.DistributedAvailabilityGroupDatabaseOperationProperties{
	// 			ParentOperationID: to.Ptr("c856cff5-a6fe-418e-8894-17799cc20f5d"),
	// 			DatabaseName: to.Ptr("testdb"),
	// 			OperationType: to.Ptr(armsql.DatabaseOperationTypeCreate),
	// 			Status: to.Ptr(armsql.ManagementOperationStateSucceeded),
	// 			StartTime: to.Ptr(time.Date(2026, time.November, 1, 0, 0, 0, 0, time.UTC)),
	// 			LastModifiedTime: to.Ptr(time.Date(2026, time.November, 1, 0, 5, 0, 0, time.UTC)),
	// 		},
	// 		ID: to.Ptr("/subscriptions/00000000-1111-2222-3333-444444444444/resourceGroups/testrg/providers/Microsoft.Sql/managedInstances/testcl/distributedAvailabilityGroups/dag/databaseOperations/7f3c2a1e-5b4d-4c8e-9a6f-0d1e2b3c4d5e"),
	// 		Name: to.Ptr("7f3c2a1e-5b4d-4c8e-9a6f-0d1e2b3c4d5e"),
	// 		Type: to.Ptr("Microsoft.Sql/managedInstances/distributedAvailabilityGroups/databaseOperations"),
	// 	},
	// }
}
