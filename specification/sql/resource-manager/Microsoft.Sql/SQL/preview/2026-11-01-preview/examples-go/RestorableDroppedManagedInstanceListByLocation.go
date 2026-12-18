package armsql_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/sql/armsql/v2"
)

// Generated from example definition: 2026-11-01-preview/RestorableDroppedManagedInstanceListByLocation.json
func ExampleRestorableDroppedManagedInstancesByLocationClient_NewListByLocationPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armsql.NewClientFactory("00000000-1111-2222-3333-444444444444", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewRestorableDroppedManagedInstancesByLocationClient().NewListByLocationPager("eastus", nil)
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
		// page = armsql.RestorableDroppedManagedInstancesByLocationClientListByLocationResponse{
		// 	RestorableDroppedManagedInstanceByLocationListResult: armsql.RestorableDroppedManagedInstanceByLocationListResult{
		// 		Value: []*armsql.RestorableDroppedManagedInstanceByLocation{
		// 			{
		// 				ID: to.Ptr("/subscriptions/00000000-1111-2222-3333-444444444444/providers/Microsoft.Sql/locations/eastus/restorableDroppedManagedInstances/dropped-mi,134300610000000000"),
		// 				Name: to.Ptr("dropped-mi,134300610000000000"),
		// 				Type: to.Ptr("Microsoft.Sql/locations/restorableDroppedManagedInstances"),
		// 				Properties: &armsql.RestorableDroppedManagedInstanceProperties{
		// 					ManagedInstanceName: to.Ptr("dropped-mi"),
		// 					CreationTime: to.Ptr(time.Date(2025, time.January, 15, 10, 0, 0, 0, time.UTC)),
		// 					DeletionTime: to.Ptr(time.Date(2026, time.August, 1, 12, 30, 0, 0, time.UTC)),
		// 					ServiceLevelObjective: to.Ptr("GP_Gen5_8"),
		// 					ReservedStorageSizeGb: to.Ptr[int32](512),
		// 					ResourceGroupName: to.Ptr("source-rg"),
		// 					Edition: to.Ptr("GeneralPurpose"),
		// 					VCores: to.Ptr[int32](8),
		// 					DNSZone: to.Ptr("1b4e2caff2530"),
		// 					ZoneRedundant: to.Ptr(true),
		// 					BackupStorageAccountType: to.Ptr("Standard_RAGRS"),
		// 					VersionEdition: to.Ptr("SQL22"),
		// 					State: to.Ptr("Deleted"),
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
