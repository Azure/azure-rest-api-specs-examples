package armresiliencemanagement_test

import (
	"context"
	"log"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resiliencemanagement/armresiliencemanagement"
)

// Generated from example definition: 2026-11-30-preview/RecoveryConfigProfiles_CreateOrUpdate_MaximumSet_Gen.json
func ExampleRecoveryConfigProfilesClient_BeginCreateOrUpdate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armresiliencemanagement.NewClientFactory("<subscriptionID>", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewRecoveryConfigProfilesClient().BeginCreateOrUpdate(ctx, "contoso-service-group", "cyber-plan", "azure-vm-default", armresiliencemanagement.RecoveryConfigProfile{
		Properties: &armresiliencemanagement.RecoveryConfigProfileProperties{
			TargetScope: &armresiliencemanagement.TargetScope{
				SubscriptionID: to.Ptr("12345678-1234-1234-1234-123456789012"),
				Location:       to.Ptr("eastus2"),
			},
			WorkloadConfig: &armresiliencemanagement.VMRecoveryConfig{
				WorkloadType: to.Ptr(armresiliencemanagement.WorkloadTypeAzureVM),
				ResourceGroup: &armresiliencemanagement.TargetResourceSpec{
					ArmResourceType:  to.Ptr("Microsoft.Resources/resourceGroups"),
					ProvisioningMode: to.Ptr(armresiliencemanagement.TargetProvisioningModeExisting),
					ResourceID:       to.Ptr("/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/cyber-recovery-rg"),
				},
				VirtualNetwork: &armresiliencemanagement.TargetResourceSpec{
					ArmResourceType:  to.Ptr("Microsoft.Network/virtualNetworks"),
					ProvisioningMode: to.Ptr(armresiliencemanagement.TargetProvisioningModeExisting),
					ResourceID:       to.Ptr("/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/cyber-recovery-rg/providers/Microsoft.Network/virtualNetworks/cyber-recovery-vnet"),
				},
				Subnet: &armresiliencemanagement.TargetResourceSpec{
					ArmResourceType:  to.Ptr("Microsoft.Network/virtualNetworks/subnets"),
					ProvisioningMode: to.Ptr(armresiliencemanagement.TargetProvisioningModeExisting),
					ResourceID:       to.Ptr("/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/cyber-recovery-rg/providers/Microsoft.Network/virtualNetworks/cyber-recovery-vnet/subnets/default"),
					DependsOn: []*string{
						to.Ptr("targetVirtualNetwork"),
					},
				},
				StorageAccount: &armresiliencemanagement.TargetResourceSpec{
					ArmResourceType:  to.Ptr("Microsoft.Storage/storageAccounts"),
					ProvisioningMode: to.Ptr(armresiliencemanagement.TargetProvisioningModeExisting),
					ResourceID:       to.Ptr("/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/cyber-recovery-rg/providers/Microsoft.Storage/storageAccounts/cyberrecoverystorage"),
				},
				Zones: []*string{
					to.Ptr("1"),
					to.Ptr("2"),
				},
				TargetNamePrefix: to.Ptr("cr-"),
				RecoveryType:     to.Ptr(armresiliencemanagement.RecoveryTypeCreateNewVM),
			},
			RecoveryPointPolicy: &armresiliencemanagement.RecoveryPointPolicy{
				Type:      to.Ptr(armresiliencemanagement.RecoveryPointPolicyTypeLatest),
				StartTime: to.Ptr(time.Date(2026, time.September, 27, 4, 0, 0, 0, time.UTC)),
				EndTime:   to.Ptr(time.Date(2026, time.September, 28, 4, 0, 0, 0, time.UTC)),
				BackupType: []*armresiliencemanagement.BackupType{
					to.Ptr(armresiliencemanagement.BackupTypeSnapshot),
				},
				RecoveryPointHealthStatus: to.Ptr(armresiliencemanagement.RecoveryPointHealthStatusHealthyAndUnknown),
			},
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
	// res = armresiliencemanagement.RecoveryConfigProfilesClientCreateOrUpdateResponse{
	// 	RecoveryConfigProfile: armresiliencemanagement.RecoveryConfigProfile{
	// 		Properties: &armresiliencemanagement.RecoveryConfigProfileProperties{
	// 			WorkloadType: to.Ptr(armresiliencemanagement.WorkloadTypeAzureVM),
	// 			TargetScope: &armresiliencemanagement.TargetScope{
	// 				SubscriptionID: to.Ptr("12345678-1234-1234-1234-123456789012"),
	// 				Location: to.Ptr("eastus2"),
	// 			},
	// 			WorkloadConfig: &armresiliencemanagement.VMRecoveryConfig{
	// 				WorkloadType: to.Ptr(armresiliencemanagement.WorkloadTypeAzureVM),
	// 				ResourceGroup: &armresiliencemanagement.TargetResourceSpec{
	// 					ArmResourceType: to.Ptr("Microsoft.Resources/resourceGroups"),
	// 					ProvisioningMode: to.Ptr(armresiliencemanagement.TargetProvisioningModeExisting),
	// 					ResourceID: to.Ptr("/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/cyber-recovery-rg"),
	// 				},
	// 				VirtualNetwork: &armresiliencemanagement.TargetResourceSpec{
	// 					ArmResourceType: to.Ptr("Microsoft.Network/virtualNetworks"),
	// 					ProvisioningMode: to.Ptr(armresiliencemanagement.TargetProvisioningModeExisting),
	// 					ResourceID: to.Ptr("/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/cyber-recovery-rg/providers/Microsoft.Network/virtualNetworks/cyber-recovery-vnet"),
	// 				},
	// 				Subnet: &armresiliencemanagement.TargetResourceSpec{
	// 					ArmResourceType: to.Ptr("Microsoft.Network/virtualNetworks/subnets"),
	// 					ProvisioningMode: to.Ptr(armresiliencemanagement.TargetProvisioningModeExisting),
	// 					ResourceID: to.Ptr("/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/cyber-recovery-rg/providers/Microsoft.Network/virtualNetworks/cyber-recovery-vnet/subnets/default"),
	// 				},
	// 				StorageAccount: &armresiliencemanagement.TargetResourceSpec{
	// 					ArmResourceType: to.Ptr("Microsoft.Storage/storageAccounts"),
	// 					ProvisioningMode: to.Ptr(armresiliencemanagement.TargetProvisioningModeExisting),
	// 					ResourceID: to.Ptr("/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/cyber-recovery-rg/providers/Microsoft.Storage/storageAccounts/cyberrecoverystorage"),
	// 				},
	// 				RecoveryType: to.Ptr(armresiliencemanagement.RecoveryTypeCreateNewVM),
	// 			},
	// 			ProvisioningState: to.Ptr(armresiliencemanagement.ProvisioningStateSucceeded),
	// 			NeedsAttention: to.Ptr(false),
	// 			AttentionReasons: []*string{
	// 			},
	// 		},
	// 		ID: to.Ptr("/providers/Microsoft.Management/serviceGroups/contoso-service-group/providers/Microsoft.AzureResilienceManagement/recoveryPlans/cyber-plan/recoveryConfigProfiles/azure-vm-default"),
	// 		Name: to.Ptr("azure-vm-default"),
	// 		Type: to.Ptr("Microsoft.AzureResilienceManagement/recoveryPlans/recoveryConfigProfiles"),
	// 	},
	// }
}
