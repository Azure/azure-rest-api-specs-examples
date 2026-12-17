package armmanagedops_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/managedops/armmanagedops"
)

// Generated from example definition: 2026-01-06-preview/ManagedOps_CreateOrUpdate.json
func ExampleClient_BeginCreateOrUpdate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armmanagedops.NewClientFactory("11809CA1-E126-4017-945E-AA795CD5C5A9", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewClient().BeginCreateOrUpdate(ctx, "default", armmanagedops.ManagedOp{
		Properties: &armmanagedops.Properties{
			SKU: &armmanagedops.SKU{
				Name: to.Ptr(armmanagedops.SKUNameManagedOps),
				Tier: to.Ptr(armmanagedops.SKUTierEssential),
			},
			DesiredConfiguration: &armmanagedops.DesiredConfiguration{
				ChangeTrackingAndInventory: &armmanagedops.ChangeTrackingConfiguration{
					LogAnalyticsWorkspaceID: to.Ptr("/subscriptions/11809CA1-E126-4017-945E-AA795CD5C5A9/resourceGroups/myResourceGroup/providers/Microsoft.OperationalInsights/workspaces/myLogAnalyticsWorkspace"),
				},
				AzureMonitorInsights: &armmanagedops.AzureMonitorConfiguration{
					AzureMonitorWorkspaceID: to.Ptr("/subscriptions/11809CA1-E126-4017-945E-AA795CD5C5A9/resourceGroups/myResourceGroup/providers/Microsoft.Monitor/accounts/myAzureMonitorWorkspace"),
				},
				UserAssignedManagedIdentityID: to.Ptr("/subscriptions/11809CA1-E126-4017-945E-AA795CD5C5A9/resourceGroups/myResourceGroup/providers/Microsoft.ManagedIdentity/userAssignedIdentities/myManagedIdentity"),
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
	// res = armmanagedops.ClientCreateOrUpdateResponse{
	// 	ManagedOp: armmanagedops.ManagedOp{
	// 		ID: to.Ptr("/subscriptions/11809CA1-E126-4017-945E-AA795CD5C5A9/providers/Microsoft.ManagedOps/managedOps/default"),
	// 		Name: to.Ptr("default"),
	// 		Type: to.Ptr("Microsoft.ManagedOps/managedOps"),
	// 		SystemData: &armmanagedops.SystemData{
	// 			CreatedBy: to.Ptr("myUser"),
	// 			CreatedByType: to.Ptr(armmanagedops.CreatedByTypeUser),
	// 			CreatedAt: to.Ptr(time.Date(2023, time.May, 19, 0, 28, 48, 610000000, time.UTC)),
	// 			LastModifiedBy: to.Ptr("myUser"),
	// 			LastModifiedByType: to.Ptr(armmanagedops.CreatedByTypeUser),
	// 			LastModifiedAt: to.Ptr(time.Date(2023, time.May, 19, 0, 28, 48, 610000000, time.UTC)),
	// 		},
	// 		Properties: &armmanagedops.Properties{
	// 			SKU: &armmanagedops.SKU{
	// 				Name: to.Ptr(armmanagedops.SKUNameManagedOps),
	// 				Tier: to.Ptr(armmanagedops.SKUTierEssential),
	// 			},
	// 			DesiredConfiguration: &armmanagedops.DesiredConfiguration{
	// 				ChangeTrackingAndInventory: &armmanagedops.ChangeTrackingConfiguration{
	// 					LogAnalyticsWorkspaceID: to.Ptr("/subscriptions/11809CA1-E126-4017-945E-AA795CD5C5A9/resourceGroups/myResourceGroup/providers/Microsoft.OperationalInsights/workspaces/myLogAnalyticsWorkspace"),
	// 				},
	// 				AzureMonitorInsights: &armmanagedops.AzureMonitorConfiguration{
	// 					AzureMonitorWorkspaceID: to.Ptr("/subscriptions/11809CA1-E126-4017-945E-AA795CD5C5A9/resourceGroups/myResourceGroup/providers/Microsoft.Monitor/accounts/myAzureMonitorWorkspace"),
	// 				},
	// 				UserAssignedManagedIdentityID: to.Ptr("/subscriptions/11809CA1-E126-4017-945E-AA795CD5C5A9/resourceGroups/myResourceGroup/providers/Microsoft.ManagedIdentity/userAssignedIdentities/myManagedIdentity"),
	// 				DefenderForServers: to.Ptr(armmanagedops.DesiredEnablementStateDisable),
	// 				DefenderCspm: to.Ptr(armmanagedops.DesiredEnablementStateDisable),
	// 			},
	// 			ProvisioningState: to.Ptr(armmanagedops.ProvisioningStateProvisioning),
	// 			PolicyAssignmentProperties: &armmanagedops.PolicyAssignmentProperties{
	// 				PolicyInitiativeAssignmentID: to.Ptr("/subscriptions/11809CA1-E126-4017-945E-AA795CD5C5A9/providers/microsoft.authorization/policyassignments/Managedops-Policy-11809CA1-E126-4017-945E-AA795CD5C5A9"),
	// 			},
	// 			Services: &armmanagedops.ServiceInformation{
	// 				ChangeTrackingAndInventory: &armmanagedops.ChangeTrackingInformation{
	// 					DcrID: to.Ptr("/subscriptions/11809CA1-E126-4017-945E-AA795CD5C5A9/resourceGroups/myResourceGroup/providers/Microsoft.Insights/dataCollectionRules/ct-dcr131878407"),
	// 					EnablementStatus: to.Ptr(armmanagedops.EnablementStateEnabled),
	// 				},
	// 				AzureMonitorInsights: &armmanagedops.AzureMonitorInformation{
	// 					DcrID: to.Ptr("/subscriptions/11809CA1-E126-4017-945E-AA795CD5C5A9/resourceGroups/myResourceGroup/providers/Microsoft.Insights/dataCollectionRules/ami-dcr131878407"),
	// 					EnablementStatus: to.Ptr(armmanagedops.EnablementStateEnabled),
	// 				},
	// 				AzureUpdateManager: &armmanagedops.UpdateManagerInformation{
	// 					EnablementStatus: to.Ptr(armmanagedops.EnablementStateEnabled),
	// 				},
	// 				AzurePolicyAndMachineConfiguration: &armmanagedops.GuestConfigurationInformation{
	// 					EnablementStatus: to.Ptr(armmanagedops.EnablementStateEnabled),
	// 				},
	// 				DefenderForServers: &armmanagedops.DefenderForServersInformation{
	// 					EnablementStatus: to.Ptr(armmanagedops.EnablementStateEnabled),
	// 				},
	// 				DefenderCspm: &armmanagedops.DefenderCspmInformation{
	// 					EnablementStatus: to.Ptr(armmanagedops.EnablementStateEnabled),
	// 				},
	// 			},
	// 		},
	// 	},
	// }
}
