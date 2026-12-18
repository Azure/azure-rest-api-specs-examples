package armresiliencemanagement_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resiliencemanagement/armresiliencemanagement"
)

// Generated from example definition: 2026-11-30-preview/DrillResources_Get_Regional.json
func ExampleDrillResourcesClient_Get_drillResourcesGetRegional() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armresiliencemanagement.NewClientFactory("<subscriptionID>", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewDrillResourcesClient().Get(ctx, "sampleServiceGroupName", "regionalDrill", "b6378181-9dc0-4a43-8e09-97a8b08aabaa", nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armresiliencemanagement.DrillResourcesClientGetResponse{
	// 	DrillResource: armresiliencemanagement.DrillResource{
	// 		ID: to.Ptr("/providers/Microsoft.Management/serviceGroups/sampleServiceGroupName/providers/Microsoft.AzureResilienceManagement/drills/regionalDrill/drillResources/b6378181-9dc0-4a43-8e09-97a8b08aabaa"),
	// 		Name: to.Ptr("b6378181-9dc0-4a43-8e09-97a8b08aabaa"),
	// 		Type: to.Ptr("Microsoft.AzureResilienceManagement/drillResources"),
	// 		Properties: &armresiliencemanagement.RegionalDrillResourceProperties{
	// 			DrillType: to.Ptr(armresiliencemanagement.DrillTypeRegional),
	// 			ResourceID: to.Ptr("/subscriptions/f2edfd5d-5496-4683-b94f-b3588c579009/resourceGroups/testRG/providers/Microsoft.Compute/virtualMachines/vm1"),
	// 			ResourceType: to.Ptr("Microsoft.Compute/virtualMachines"),
	// 			ActiveLocations: []*string{
	// 				to.Ptr("eastus"),
	// 			},
	// 			RecoveryLocations: []*string{
	// 				to.Ptr("westus"),
	// 			},
	// 			InclusionState: to.Ptr(armresiliencemanagement.DrillResourceInclusionStateExcluded),
	// 			FaultState: to.Ptr(armresiliencemanagement.DrillResourceFaultStateNotDefined),
	// 			FaultEligibility: to.Ptr(armresiliencemanagement.FaultEligibilityIneligible),
	// 			RegionalResiliencyStatus: to.Ptr(armresiliencemanagement.RegionalResiliencyStatusNotResilient),
	// 			ReplicationMode: to.Ptr(armresiliencemanagement.ReplicationModeActivePassive),
	// 			AdvisorRegionalRecommendationID: to.Ptr("/subscriptions/f2edfd5d-5496-4683-b94f-b3588c579009/providers/Microsoft.Advisor/recommendations/adf5287d-27e0-9954-1cc1-f51dc78c8adc"),
	// 			FaultIneligibleReason: to.Ptr(armresiliencemanagement.FaultIneligibleReasonResourceNotIncludedInRecoveryPlan),
	// 			ProvisioningState: to.Ptr(armresiliencemanagement.ProvisioningStateSucceeded),
	// 		},
	// 	},
	// }
}
