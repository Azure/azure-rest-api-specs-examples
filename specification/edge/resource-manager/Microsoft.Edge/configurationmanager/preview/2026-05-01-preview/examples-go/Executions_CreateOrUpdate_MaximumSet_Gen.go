package armworkloadorchestration_test

import (
	"context"
	"log"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/workloadorchestration/armworkloadorchestration"
)

// Generated from example definition: 2026-05-01-preview/Executions_CreateOrUpdate_MaximumSet_Gen.json
func ExampleExecutionsClient_BeginCreateOrUpdate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armworkloadorchestration.NewClientFactory("612CB927-8AC8-42DD-B74E-C676C3960BA5", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewExecutionsClient().BeginCreateOrUpdate(ctx, "rgconfigurationmanager", "testname", "testname", "abcde", "abcde", armworkloadorchestration.Execution{
		Properties: &armworkloadorchestration.ExecutionProperties{
			WorkflowVersionID: to.Ptr("ga"),
			Specification:     map[string]any{},
			Status: &armworkloadorchestration.ExecutionStatus{
				UpdateTime:    to.Ptr(time.Date(2026, time.April, 3, 6, 50, 41, 848000000, time.UTC)),
				Status:        to.Ptr[int32](12),
				StatusMessage: to.Ptr("gbxtkgudndjcsmccqh"),
				StageHistory: []*armworkloadorchestration.StageStatus{
					{
						Status:        to.Ptr[int32](29),
						StatusMessage: to.Ptr("kldziqu"),
						Stage:         to.Ptr("cjlvfnmm"),
						Nextstage:     to.Ptr("wsxeqisyvnmbxtecysruavqxdomez"),
						ErrorMessage:  to.Ptr("jefiujuafhiwxy"),
						IsActive:      to.Ptr(armworkloadorchestration.ActiveStateActive),
						Inputs:        map[string]any{},
						Outputs:       map[string]any{},
					},
				},
			},
		},
		ExtendedLocation: &armworkloadorchestration.ExtendedLocation{
			Name: to.Ptr("ggfwkwklvvkrmlysvvhcj"),
			Type: to.Ptr(armworkloadorchestration.ExtendedLocationTypeEdgeZone),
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
	// res = armworkloadorchestration.ExecutionsClientCreateOrUpdateResponse{
	// 	Execution: armworkloadorchestration.Execution{
	// 		Properties: &armworkloadorchestration.ExecutionProperties{
	// 			WorkflowVersionID: to.Ptr("ga"),
	// 			Specification: map[string]any{
	// 			},
	// 			Status: &armworkloadorchestration.ExecutionStatus{
	// 				UpdateTime: to.Ptr(time.Date(2026, time.April, 3, 6, 50, 41, 848000000, time.UTC)),
	// 				Status: to.Ptr[int32](12),
	// 				StatusMessage: to.Ptr("gbxtkgudndjcsmccqh"),
	// 				StageHistory: []*armworkloadorchestration.StageStatus{
	// 					{
	// 						Status: to.Ptr[int32](29),
	// 						StatusMessage: to.Ptr("kldziqu"),
	// 						Stage: to.Ptr("cjlvfnmm"),
	// 						Nextstage: to.Ptr("wsxeqisyvnmbxtecysruavqxdomez"),
	// 						ErrorMessage: to.Ptr("jefiujuafhiwxy"),
	// 						IsActive: to.Ptr(armworkloadorchestration.ActiveStateActive),
	// 						Inputs: map[string]any{
	// 						},
	// 						Outputs: map[string]any{
	// 						},
	// 					},
	// 				},
	// 			},
	// 			ProvisioningState: to.Ptr(armworkloadorchestration.ProvisioningStateSucceeded),
	// 		},
	// 		ExtendedLocation: &armworkloadorchestration.ExtendedLocation{
	// 			Name: to.Ptr("ggfwkwklvvkrmlysvvhcj"),
	// 			Type: to.Ptr(armworkloadorchestration.ExtendedLocationTypeEdgeZone),
	// 		},
	// 		ETag: to.Ptr("vohqtbjqevcintyldwjencv"),
	// 		ID: to.Ptr("/subscriptions/612CB927-8AC8-42DD-B74E-C676C3960BA5/resourceGroups/rgconfigurationmanager/providers/Microsoft.Edge/contexts/testname/workflows/testname/versions/abcde/executions/abcde"),
	// 		Name: to.Ptr("abcde"),
	// 		Type: to.Ptr("Microsoft.Edge/contexts/workflows/versions/executions"),
	// 		SystemData: &armworkloadorchestration.SystemData{
	// 			CreatedBy: to.Ptr("qbgzyk"),
	// 			CreatedByType: to.Ptr(armworkloadorchestration.CreatedByTypeUser),
	// 			CreatedAt: to.Ptr(time.Date(2026, time.April, 3, 6, 50, 27, 630000000, time.UTC)),
	// 			LastModifiedBy: to.Ptr("hmamoiwonploytccyutjjpyukmsty"),
	// 			LastModifiedByType: to.Ptr(armworkloadorchestration.CreatedByTypeUser),
	// 			LastModifiedAt: to.Ptr(time.Date(2026, time.April, 3, 6, 50, 27, 631000000, time.UTC)),
	// 		},
	// 	},
	// }
}
