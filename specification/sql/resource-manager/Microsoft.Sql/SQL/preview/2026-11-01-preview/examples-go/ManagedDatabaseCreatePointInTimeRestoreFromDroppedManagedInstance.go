package armsql_test

import (
	"context"
	"log"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/sql/armsql/v2"
)

// Generated from example definition: 2026-11-01-preview/ManagedDatabaseCreatePointInTimeRestoreFromDroppedManagedInstance.json
func ExampleManagedDatabasesClient_BeginCreateOrUpdate_createsANewManagedDatabaseUsingPointInTimeRestoreFromADroppedManagedInstance() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armsql.NewClientFactory("00000000-1111-2222-3333-444444444444", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewManagedDatabasesClient().BeginCreateOrUpdate(ctx, "target-rg", "target-mi", "restored-database", armsql.ManagedDatabase{
		Location: to.Ptr("eastus"),
		Properties: &armsql.ManagedDatabaseProperties{
			CreateMode:                  to.Ptr(armsql.ManagedDatabaseCreateModePointInTimeRestore),
			RestorableDroppedDatabaseID: to.Ptr("/subscriptions/00000000-1111-2222-3333-444444444444/providers/Microsoft.Sql/locations/eastus/restorableDroppedManagedInstances/dropped-mi,134300610000000000/restorableDroppedManagedDatabases/source-database,134300607000000000"),
			RestorePointInTime:          to.Ptr(time.Date(2026, time.August, 1, 12, 20, 0, 0, time.UTC)),
		},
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
	// res = armsql.ManagedDatabasesClientCreateOrUpdateResponse{
	// 	ManagedDatabase: armsql.ManagedDatabase{
	// 		Location: to.Ptr("eastus"),
	// 		ID: to.Ptr("/subscriptions/00000000-1111-2222-3333-444444444444/resourceGroups/target-rg/providers/Microsoft.Sql/managedInstances/target-mi/databases/restored-database"),
	// 		Name: to.Ptr("restored-database"),
	// 		Type: to.Ptr("Microsoft.Sql/managedInstances/databases"),
	// 		Properties: &armsql.ManagedDatabaseProperties{
	// 			Collation: to.Ptr("SQL_Latin1_General_CP1_CI_AS"),
	// 			Status: to.Ptr(armsql.ManagedDatabaseStatusOnline),
	// 			CreationDate: to.Ptr(time.Date(2026, time.August, 2, 10, 0, 0, 0, time.UTC)),
	// 			IsLedgerOn: to.Ptr(false),
	// 		},
	// 	},
	// }
}
