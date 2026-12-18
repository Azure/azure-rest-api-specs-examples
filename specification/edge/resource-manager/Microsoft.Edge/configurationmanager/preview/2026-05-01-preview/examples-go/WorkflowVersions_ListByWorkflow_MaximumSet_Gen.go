package armworkloadorchestration_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/workloadorchestration/armworkloadorchestration"
)

// Generated from example definition: 2026-05-01-preview/WorkflowVersions_ListByWorkflow_MaximumSet_Gen.json
func ExampleWorkflowVersionsClient_NewListByWorkflowPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armworkloadorchestration.NewClientFactory("612CB927-8AC8-42DD-B74E-C676C3960BA5", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewWorkflowVersionsClient().NewListByWorkflowPager("rgconfigurationmanager", "testname", "testname", nil)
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
		// page = armworkloadorchestration.WorkflowVersionsClientListByWorkflowResponse{
		// 	WorkflowVersionListResult: armworkloadorchestration.WorkflowVersionListResult{
		// 		Value: []*armworkloadorchestration.WorkflowVersion{
		// 			{
		// 				Properties: &armworkloadorchestration.WorkflowVersionProperties{
		// 					Revision: to.Ptr[int32](24),
		// 					Configuration: to.Ptr("tugprkeex"),
		// 					StageSpec: []*armworkloadorchestration.StageSpec{
		// 						{
		// 							Name: to.Ptr("jgldxxbuucvqlpstdbbql"),
		// 							Specification: map[string]any{
		// 							},
		// 							Tasks: []*armworkloadorchestration.TaskSpec{
		// 								{
		// 									Name: to.Ptr("hozvidsilycopddjfuebjglcourar"),
		// 									TargetID: to.Ptr("/subscriptions/612CB927-8AC8-42DD-B74E-C676C3960BA5/resourceGroups/rgconfigurationmanager/providers/Microsoft.Edge/targets/testTarget"),
		// 									Specification: map[string]any{
		// 									},
		// 								},
		// 							},
		// 							TaskOption: &armworkloadorchestration.TaskOption{
		// 								Concurrency: to.Ptr[int32](2),
		// 								ErrorAction: &armworkloadorchestration.ErrorAction{
		// 									Mode: to.Ptr(armworkloadorchestration.ErrorActionModeStopOnAnyFailure),
		// 									MaxToleratedFailures: to.Ptr[int32](0),
		// 								},
		// 							},
		// 						},
		// 					},
		// 					ReviewID: to.Ptr("ouqzskyqbhqenbhokmycmunokbw"),
		// 					State: to.Ptr(armworkloadorchestration.StateInReview),
		// 					Specification: map[string]any{
		// 					},
		// 					ProvisioningState: to.Ptr(armworkloadorchestration.ProvisioningStateSucceeded),
		// 				},
		// 				ExtendedLocation: &armworkloadorchestration.ExtendedLocation{
		// 					Name: to.Ptr("ggfwkwklvvkrmlysvvhcj"),
		// 					Type: to.Ptr(armworkloadorchestration.ExtendedLocationTypeEdgeZone),
		// 				},
		// 				ETag: to.Ptr("bynuoe"),
		// 				ID: to.Ptr("/subscriptions/612CB927-8AC8-42DD-B74E-C676C3960BA5/resourceGroups/rgconfigurationmanager/providers/Microsoft.Edge/contexts/testname/workflows/testname/versions/testVersion"),
		// 				Name: to.Ptr("testVersion"),
		// 				Type: to.Ptr("Microsoft.Edge/contexts/workflows/versions"),
		// 				SystemData: &armworkloadorchestration.SystemData{
		// 					CreatedBy: to.Ptr("qbgzyk"),
		// 					CreatedByType: to.Ptr(armworkloadorchestration.CreatedByTypeUser),
		// 					CreatedAt: to.Ptr(time.Date(2026, time.April, 3, 6, 50, 27, 630000000, time.UTC)),
		// 					LastModifiedBy: to.Ptr("hmamoiwonploytccyutjjpyukmsty"),
		// 					LastModifiedByType: to.Ptr(armworkloadorchestration.CreatedByTypeUser),
		// 					LastModifiedAt: to.Ptr(time.Date(2026, time.April, 3, 6, 50, 27, 631000000, time.UTC)),
		// 				},
		// 			},
		// 		},
		// 		NextLink: to.Ptr("https://microsoft.com/a"),
		// 	},
		// }
	}
}
