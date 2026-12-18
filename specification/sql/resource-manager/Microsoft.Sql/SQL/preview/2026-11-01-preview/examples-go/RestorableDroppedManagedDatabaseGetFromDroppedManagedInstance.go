package armsql_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/sql/armsql/v2"
)

// Generated from example definition: 2026-11-01-preview/RestorableDroppedManagedDatabaseGetFromDroppedManagedInstance.json
func ExampleRestorableDroppedManagedDatabasesFromDroppedManagedInstanceClient_Get() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armsql.NewClientFactory("00000000-1111-2222-3333-444444444444", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewRestorableDroppedManagedDatabasesFromDroppedManagedInstanceClient().Get(ctx, "eastus", "dropped-mi,134300610000000000", "source-database,134300607000000000", nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armsql.RestorableDroppedManagedDatabasesFromDroppedManagedInstanceClientGetResponse{
	// 	RestorableDroppedManagedDatabaseFromDroppedManagedInstance: armsql.RestorableDroppedManagedDatabaseFromDroppedManagedInstance{
	// 		ID: to.Ptr("/subscriptions/00000000-1111-2222-3333-444444444444/providers/Microsoft.Sql/locations/eastus/restorableDroppedManagedInstances/dropped-mi,134300610000000000/restorableDroppedManagedDatabases/source-database,134300607000000000"),
	// 		Name: to.Ptr("source-database,134300607000000000"),
	// 		Type: to.Ptr("Microsoft.Sql/locations/restorableDroppedManagedInstances/restorableDroppedManagedDatabases"),
	// 		Properties: &armsql.RestorableDroppedManagedDatabaseProperties{
	// 			DatabaseName: to.Ptr("source-database"),
	// 			CreationDate: to.Ptr(time.Date(2025, time.March, 10, 9, 0, 0, 0, time.UTC)),
	// 			DeletionDate: to.Ptr(time.Date(2026, time.August, 1, 12, 25, 0, 0, time.UTC)),
	// 			EarliestRestoreDate: to.Ptr(time.Date(2026, time.July, 26, 13, 45, 0, 0, time.UTC)),
	// 			ResourceGroupName: to.Ptr("source-rg"),
	// 		},
	// 	},
	// }
}
