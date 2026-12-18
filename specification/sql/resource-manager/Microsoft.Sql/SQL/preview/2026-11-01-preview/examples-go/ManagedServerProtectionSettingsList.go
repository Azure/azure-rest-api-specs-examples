package armsql_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/sql/armsql/v2"
)

// Generated from example definition: 2026-11-01-preview/ManagedServerProtectionSettingsList.json
func ExampleManagedInstanceServerProtectionSettingsClient_NewListByManagedInstancePager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armsql.NewClientFactory("00000000-1111-2222-3333-444444444444", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewManagedInstanceServerProtectionSettingsClient().NewListByManagedInstancePager("rg", "testsvr", nil)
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
		// page = armsql.ManagedInstanceServerProtectionSettingsClientListByManagedInstanceResponse{
		// 	ManagedInstanceServerProtectionSettingsListResult: armsql.ManagedInstanceServerProtectionSettingsListResult{
		// 		Value: []*armsql.ManagedInstanceServerProtectionSettings{
		// 			{
		// 				ID: to.Ptr("/subscriptions/00000000-1111-2222-3333-444444444444/resourceGroups/rg/providers/Microsoft.Sql/managedInstances/testsvr/serverProtectionSettings/default"),
		// 				Name: to.Ptr("default"),
		// 				Type: to.Ptr("Microsoft.Sql/managedInstances/serverProtectionSettings"),
		// 				Properties: &armsql.ServerProtectionSettingsProperties{
		// 					BlockDropWhenImmutablePitrBackupInRetention: to.Ptr(armsql.BlockDropWhenImmutablePitrBackupInRetentionEnabled),
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
