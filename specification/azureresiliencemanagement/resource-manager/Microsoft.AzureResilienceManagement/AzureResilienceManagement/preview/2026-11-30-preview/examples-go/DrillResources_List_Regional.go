package armresiliencemanagement_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resiliencemanagement/armresiliencemanagement"
)

// Generated from example definition: 2026-11-30-preview/DrillResources_List_Regional.json
func ExampleDrillResourcesClient_NewListPager_drillResourcesListRegional() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armresiliencemanagement.NewClientFactory("<subscriptionID>", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewDrillResourcesClient().NewListPager("sampleServiceGroupName", "regionalDrill", nil)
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
		// page = armresiliencemanagement.DrillResourcesClientListResponse{
		// 	DrillResourceListResult: armresiliencemanagement.DrillResourceListResult{
		// 		Value: []*armresiliencemanagement.DrillResource{
		// 			{
		// 				ID: to.Ptr("/providers/Microsoft.Management/serviceGroups/sampleServiceGroupName/providers/Microsoft.AzureResilienceManagement/drills/regionalDrill/drillResources/b6378181-9dc0-4a43-8e09-97a8b08aabaa"),
		// 				Name: to.Ptr("b6378181-9dc0-4a43-8e09-97a8b08aabaa"),
		// 				Type: to.Ptr("Microsoft.AzureResilienceManagement/drillResources"),
		// 				Properties: &armresiliencemanagement.RegionalDrillResourceProperties{
		// 					DrillType: to.Ptr(armresiliencemanagement.DrillTypeRegional),
		// 					ResourceID: to.Ptr("/subscriptions/f2edfd5d-5496-4683-b94f-b3588c579009/resourceGroups/testRG/providers/Microsoft.DocumentDB/databaseAccounts/regionalaccount"),
		// 					ResourceType: to.Ptr("Microsoft.DocumentDB/databaseAccounts"),
		// 					ActiveLocations: []*string{
		// 						to.Ptr("eastus"),
		// 						to.Ptr("westus"),
		// 					},
		// 					InclusionState: to.Ptr(armresiliencemanagement.DrillResourceInclusionStateExcluded),
		// 					FaultState: to.Ptr(armresiliencemanagement.DrillResourceFaultStateNotDefined),
		// 					FaultEligibility: to.Ptr(armresiliencemanagement.FaultEligibilityEligible),
		// 					RegionalResiliencyStatus: to.Ptr(armresiliencemanagement.RegionalResiliencyStatusResilient),
		// 					ReplicationMode: to.Ptr(armresiliencemanagement.ReplicationModeActiveActive),
		// 					ProvisioningState: to.Ptr(armresiliencemanagement.ProvisioningStateSucceeded),
		// 				},
		// 			},
		// 			{
		// 				ID: to.Ptr("/providers/Microsoft.Management/serviceGroups/sampleServiceGroupName/providers/Microsoft.AzureResilienceManagement/drills/regionalDrill/drillResources/2c9b3a1f-f96e-42c2-98fe-15005da8a133"),
		// 				Name: to.Ptr("2c9b3a1f-f96e-42c2-98fe-15005da8a133"),
		// 				Type: to.Ptr("Microsoft.AzureResilienceManagement/drillResources"),
		// 				Properties: &armresiliencemanagement.RegionalDrillResourceProperties{
		// 					DrillType: to.Ptr(armresiliencemanagement.DrillTypeRegional),
		// 					ResourceID: to.Ptr("/subscriptions/f2edfd5d-5496-4683-b94f-b3588c579009/resourceGroups/testRG/providers/Microsoft.Compute/virtualMachines/vm2"),
		// 					ResourceType: to.Ptr("Microsoft.Compute/virtualMachines"),
		// 					ActiveLocations: []*string{
		// 						to.Ptr("eastus"),
		// 					},
		// 					InclusionState: to.Ptr(armresiliencemanagement.DrillResourceInclusionStateExcluded),
		// 					FaultState: to.Ptr(armresiliencemanagement.DrillResourceFaultStateNotDefined),
		// 					FaultEligibility: to.Ptr(armresiliencemanagement.FaultEligibilityIneligible),
		// 					FaultIneligibleReason: to.Ptr(armresiliencemanagement.FaultIneligibleReasonRecoveryPlanNotConfigured),
		// 					ProvisioningState: to.Ptr(armresiliencemanagement.ProvisioningStateSucceeded),
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
