package armdataprotection_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/dataprotection/armdataprotection/v5"
)

// Generated from example definition: 2026-08-31-preview/CrossTenantVaultMappingOperations/DppCrossTenantVaultMappings_List.json
func ExampleDPPCrossTenantVaultMappingsClient_NewListPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armdataprotection.NewClientFactory("04cf684a-d41f-4550-9f70-7708a3a2283b", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewDPPCrossTenantVaultMappingsClient().NewListPager("000pikumar", "PratikPrivatePreviewVault1", nil)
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
		// page = armdataprotection.DPPCrossTenantVaultMappingsClientListResponse{
		// 	CrossTenantVaultMappingList: armdataprotection.CrossTenantVaultMappingList{
		// 		Value: []*armdataprotection.CrossTenantVaultMapping{
		// 			{
		// 				Name: to.Ptr("sampleCrossTenantMapping"),
		// 				Type: to.Ptr("Microsoft.DataProtection/backupVaults/crossTenantVaultMappings"),
		// 				ID: to.Ptr("/subscriptions/04cf684a-d41f-4550-9f70-7708a3a2283b/resourceGroups/000pikumar/providers/Microsoft.DataProtection/backupVaults/PratikPrivatePreviewVault1/crossTenantVaultMappings/sampleCrossTenantMapping"),
		// 				Properties: &armdataprotection.CrossTenantVaultMappingProperties{
		// 					SourceVaultID: to.Ptr("/subscriptions/f75d8d8b-6735-4697-82e1-1a7a3ff0d5d4/resourceGroups/sourceRG/providers/Microsoft.DataProtection/backupVaults/sourceVault"),
		// 					ResourceGuardOperationRequests: []*string{
		// 						to.Ptr("/subscriptions/04cf684a-d41f-4550-9f70-7708a3a2283b/resourceGroups/000pikumar/providers/Microsoft.DataProtection/backupVaults/PratikPrivatePreviewVault1/backupResourceGuardProxies/swaggerExample"),
		// 					},
		// 					SourceTenantID: to.Ptr("72f988bf-86f1-41af-91ab-2d7cd011db47"),
		// 					ProvisioningState: to.Ptr(armdataprotection.ProvisioningStateSucceeded),
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
