package armresiliencemanagement_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resiliencemanagement/armresiliencemanagement"
)

// Generated from example definition: 2026-11-30-preview/RecoveryConfigProfiles_List_MaximumSet_Gen.json
func ExampleRecoveryConfigProfilesClient_NewListPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armresiliencemanagement.NewClientFactory("<subscriptionID>", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewRecoveryConfigProfilesClient().NewListPager("contoso-service-group", "cyber-plan", nil)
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
		// page = armresiliencemanagement.RecoveryConfigProfilesClientListResponse{
		// 	RecoveryConfigProfileListResult: armresiliencemanagement.RecoveryConfigProfileListResult{
		// 		Value: []*armresiliencemanagement.RecoveryConfigProfile{
		// 			{
		// 				Properties: &armresiliencemanagement.RecoveryConfigProfileProperties{
		// 					WorkloadType: to.Ptr(armresiliencemanagement.WorkloadTypeAzureVM),
		// 					TargetScope: &armresiliencemanagement.TargetScope{
		// 						SubscriptionID: to.Ptr("12345678-1234-1234-1234-123456789012"),
		// 						Location: to.Ptr("eastus2"),
		// 					},
		// 					WorkloadConfig: &armresiliencemanagement.VMRecoveryConfig{
		// 						WorkloadType: to.Ptr(armresiliencemanagement.WorkloadTypeAzureVM),
		// 						ResourceGroup: &armresiliencemanagement.TargetResourceSpec{
		// 							ArmResourceType: to.Ptr("Microsoft.Resources/resourceGroups"),
		// 							ProvisioningMode: to.Ptr(armresiliencemanagement.TargetProvisioningModeExisting),
		// 							ResourceID: to.Ptr("/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/cyber-recovery-rg"),
		// 						},
		// 						VirtualNetwork: &armresiliencemanagement.TargetResourceSpec{
		// 							ArmResourceType: to.Ptr("Microsoft.Network/virtualNetworks"),
		// 							ProvisioningMode: to.Ptr(armresiliencemanagement.TargetProvisioningModeExisting),
		// 							ResourceID: to.Ptr("/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/cyber-recovery-rg/providers/Microsoft.Network/virtualNetworks/cyber-recovery-vnet"),
		// 						},
		// 						Subnet: &armresiliencemanagement.TargetResourceSpec{
		// 							ArmResourceType: to.Ptr("Microsoft.Network/virtualNetworks/subnets"),
		// 							ProvisioningMode: to.Ptr(armresiliencemanagement.TargetProvisioningModeExisting),
		// 							ResourceID: to.Ptr("/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/cyber-recovery-rg/providers/Microsoft.Network/virtualNetworks/cyber-recovery-vnet/subnets/default"),
		// 						},
		// 						StorageAccount: &armresiliencemanagement.TargetResourceSpec{
		// 							ArmResourceType: to.Ptr("Microsoft.Storage/storageAccounts"),
		// 							ProvisioningMode: to.Ptr(armresiliencemanagement.TargetProvisioningModeExisting),
		// 							ResourceID: to.Ptr("/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/cyber-recovery-rg/providers/Microsoft.Storage/storageAccounts/cyberrecoverystorage"),
		// 						},
		// 						RecoveryType: to.Ptr(armresiliencemanagement.RecoveryTypeCreateNewVM),
		// 					},
		// 					ProvisioningState: to.Ptr(armresiliencemanagement.ProvisioningStateSucceeded),
		// 					NeedsAttention: to.Ptr(false),
		// 					AttentionReasons: []*string{
		// 					},
		// 				},
		// 				ID: to.Ptr("/providers/Microsoft.Management/serviceGroups/contoso-service-group/providers/Microsoft.AzureResilienceManagement/recoveryPlans/cyber-plan/recoveryConfigProfiles/azure-vm-default"),
		// 				Name: to.Ptr("azure-vm-default"),
		// 				Type: to.Ptr("Microsoft.AzureResilienceManagement/recoveryPlans/recoveryConfigProfiles"),
		// 			},
		// 		},
		// 		NextLink: to.Ptr("https://management.azure.com/providers/Microsoft.Management/serviceGroups/contoso-service-group/providers/Microsoft.AzureResilienceManagement/recoveryPlans/cyber-plan/recoveryConfigProfiles?api-version=2026-11-30-preview&$skipToken=next"),
		// 	},
		// }
	}
}
