package armresiliencemanagement_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resiliencemanagement/armresiliencemanagement"
)

// Generated from example definition: 2026-11-30-preview/GoalAssignments_Get_MaximumSet_Gen.json
func ExampleGoalAssignmentsClient_Get() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armresiliencemanagement.NewClientFactory("<subscriptionID>", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewGoalAssignmentsClient().Get(ctx, "sg1", "ga1", nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armresiliencemanagement.GoalAssignmentsClientGetResponse{
	// 	GoalAssignment: armresiliencemanagement.GoalAssignment{
	// 		Properties: &armresiliencemanagement.GoalAssignmentProperties{
	// 			ServiceLevelResources: []*armresiliencemanagement.ServiceLevelResource{
	// 				{
	// 					ServiceLevelIndicatorResourceID: to.Ptr("/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/MyResourceGroup/providers/Microsoft.Compute/virtualMachines/MyVirtualMachine"),
	// 				},
	// 			},
	// 			ProvisioningState: to.Ptr(armresiliencemanagement.ProvisioningStateSucceeded),
	// 			RequireZonalResiliency: to.Ptr(true),
	// 			RequireRegionalResiliency: to.Ptr(true),
	// 			RegionalObjectives: &armresiliencemanagement.RegionalObjectives{
	// 				TargetRecoveryPointObjective: to.Ptr(armresiliencemanagement.ISODurationPT15M),
	// 				TargetRecoveryTimeObjective: to.Ptr(armresiliencemanagement.ISODurationPT1H),
	// 			},
	// 		},
	// 		ID: to.Ptr("/providers/Microsoft.AzureResilienceManagement/goalAssignments/ga1"),
	// 		Name: to.Ptr("ga1"),
	// 		Type: to.Ptr("Microsoft.AzureResilienceManagement/goalAssignments"),
	// 		SystemData: &armresiliencemanagement.SystemData{
	// 			CreatedBy: to.Ptr("dvnfxbuyqhvivfjddjccdtlwajfht"),
	// 			CreatedByType: to.Ptr(armresiliencemanagement.CreatedByTypeUser),
	// 			CreatedAt: to.Ptr(time.Date(2025, time.February, 6, 15, 3, 42, 796000000, time.UTC)),
	// 			LastModifiedBy: to.Ptr("lndhhaimomorael"),
	// 			LastModifiedByType: to.Ptr(armresiliencemanagement.CreatedByTypeUser),
	// 			LastModifiedAt: to.Ptr(time.Date(2025, time.February, 6, 15, 3, 42, 797000000, time.UTC)),
	// 		},
	// 	},
	// }
}
