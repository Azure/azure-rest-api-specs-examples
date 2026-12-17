package armworkloadorchestration_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/workloadorchestration/armworkloadorchestration"
)

// Generated from example definition: 2026-05-01-preview/Executions_ListByWorkflowVersion_MaximumSet_Gen.json
func ExampleExecutionsClient_NewListByWorkflowVersionPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armworkloadorchestration.NewClientFactory("612CB927-8AC8-42DD-B74E-C676C3960BA5", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewExecutionsClient().NewListByWorkflowVersionPager("rgconfigurationmanager", "testname", "testname", "abcde", nil)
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
		// page = armworkloadorchestration.ExecutionsClientListByWorkflowVersionResponse{
		// 	ExecutionListResult: armworkloadorchestration.ExecutionListResult{
		// 		Value: []*armworkloadorchestration.Execution{
		// 			{
		// 				Properties: &armworkloadorchestration.ExecutionProperties{
		// 					WorkflowVersionID: to.Ptr("ga"),
		// 					Specification: map[string]any{
		// 					},
		// 					Status: &armworkloadorchestration.ExecutionStatus{
		// 						UpdateTime: to.Ptr(time.Date(2026, time.April, 3, 6, 50, 41, 848000000, time.UTC)),
		// 						Status: to.Ptr[int32](12),
		// 						StatusMessage: to.Ptr("gbxtkgudndjcsmccqh"),
		// 						StageHistory: []*armworkloadorchestration.StageStatus{
		// 							{
		// 								Status: to.Ptr[int32](29),
		// 								StatusMessage: to.Ptr("kldziqu"),
		// 								Stage: to.Ptr("cjlvfnmm"),
		// 								Nextstage: to.Ptr("wsxeqisyvnmbxtecysruavqxdomez"),
		// 								ErrorMessage: to.Ptr("jefiujuafhiwxy"),
		// 								IsActive: to.Ptr(armworkloadorchestration.ActiveStateActive),
		// 								Inputs: map[string]any{
		// 								},
		// 								Outputs: map[string]any{
		// 								},
		// 							},
		// 						},
		// 					},
		// 					ProvisioningState: to.Ptr(armworkloadorchestration.ProvisioningStateSucceeded),
		// 				},
		// 				ExtendedLocation: &armworkloadorchestration.ExtendedLocation{
		// 					Name: to.Ptr("ggfwkwklvvkrmlysvvhcj"),
		// 					Type: to.Ptr(armworkloadorchestration.ExtendedLocationTypeEdgeZone),
		// 				},
		// 				ETag: to.Ptr("vohqtbjqevcintyldwjencv"),
		// 				ID: to.Ptr("/subscriptions/612CB927-8AC8-42DD-B74E-C676C3960BA5/resourceGroups/rgconfigurationmanager/providers/Microsoft.Edge/contexts/testname/workflows/testname/versions/abcde/executions/testExecution"),
		// 				Name: to.Ptr("testExecution"),
		// 				Type: to.Ptr("Microsoft.Edge/contexts/workflows/versions/executions"),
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
