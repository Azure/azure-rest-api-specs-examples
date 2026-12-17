package armworkloadorchestration_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/workloadorchestration/armworkloadorchestration"
)

// Generated from example definition: 2026-05-01-preview/SolutionVersions_ListBySolution_MaximumSet_Gen.json
func ExampleSolutionVersionsClient_NewListBySolutionPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armworkloadorchestration.NewClientFactory("612CB927-8AC8-42DD-B74E-C676C3960BA5", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewSolutionVersionsClient().NewListBySolutionPager("rgconfigurationmanager", "testname", "testname", nil)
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
		// page = armworkloadorchestration.SolutionVersionsClientListBySolutionResponse{
		// 	SolutionVersionListResult: armworkloadorchestration.SolutionVersionListResult{
		// 		Value: []*armworkloadorchestration.SolutionVersion{
		// 			{
		// 				Properties: &armworkloadorchestration.SolutionVersionProperties{
		// 					SolutionTemplateVersionID: to.Ptr("hjwnvnzb"),
		// 					Revision: to.Ptr[int32](3),
		// 					TargetDisplayName: to.Ptr("xjcwpdtckxlqrutagfacrstllgngn"),
		// 					Specification: map[string]any{
		// 					},
		// 					ReviewID: to.Ptr("sdwushtcnbtyjlfwpklb"),
		// 					ExternalValidationID: to.Ptr("ucckl"),
		// 					State: to.Ptr(armworkloadorchestration.StateInReview),
		// 					CurrentStage: &armworkloadorchestration.StageMap{
		// 						DisplayState: to.Ptr("pvg"),
		// 						Stage: to.Ptr(armworkloadorchestration.CMStagesConfiguration),
		// 						Status: to.Ptr(armworkloadorchestration.StateCategoryPending),
		// 						StartTime: to.Ptr(time.Date(2026, time.April, 3, 6, 50, 55, 495000000, time.UTC)),
		// 						EndTime: to.Ptr(time.Date(2026, time.April, 3, 6, 50, 55, 496000000, time.UTC)),
		// 						ChildStages: []*armworkloadorchestration.StageMap{
		// 						},
		// 					},
		// 					Stages: []*armworkloadorchestration.StageMap{
		// 						{
		// 							DisplayState: to.Ptr("pvg"),
		// 							Stage: to.Ptr(armworkloadorchestration.CMStagesConfiguration),
		// 							Status: to.Ptr(armworkloadorchestration.StateCategoryPending),
		// 							StartTime: to.Ptr(time.Date(2026, time.April, 3, 6, 50, 55, 495000000, time.UTC)),
		// 							EndTime: to.Ptr(time.Date(2026, time.April, 3, 6, 50, 55, 496000000, time.UTC)),
		// 							ChildStages: []*armworkloadorchestration.StageMap{
		// 							},
		// 						},
		// 					},
		// 					SolutionInstanceName: to.Ptr("testname"),
		// 					SolutionDependencies: []*armworkloadorchestration.SolutionDependency{
		// 						{
		// 							SolutionVersionID: to.Ptr("qvhiasyyvjjwmwuz"),
		// 							SolutionInstanceName: to.Ptr("testname"),
		// 							SolutionTemplateVersionID: to.Ptr("prtkwhngfxjzfpgabbemnjluo"),
		// 							TargetID: to.Ptr("clqruxfoqocpevnvlffcxwrcm"),
		// 							Dependencies: []*armworkloadorchestration.SolutionDependency{
		// 							},
		// 						},
		// 					},
		// 					ErrorDetails: &armworkloadorchestration.ErrorDetail{
		// 						Code: to.Ptr("wfjndhlcqgbdf"),
		// 						Message: to.Ptr("vwlupxz"),
		// 						Target: to.Ptr("vvcgnsjtnmm"),
		// 						Details: []*armworkloadorchestration.ErrorDetail{
		// 						},
		// 						AdditionalInfo: []*armworkloadorchestration.ErrorAdditionalInfo{
		// 							{
		// 								Type: to.Ptr("zzxugrbxittbjvdjlz"),
		// 								Info: map[string]any{
		// 								},
		// 							},
		// 						},
		// 					},
		// 					LatestActionTrackingURI: to.Ptr("imayoycslcrsaemfndsiapwomj"),
		// 					LatestActionTriggeredBy: to.Ptr("nzqfgrkqprlwaoiphhrbmm"),
		// 					ActionType: to.Ptr(armworkloadorchestration.JobTypeDeploy),
		// 					ProvisioningState: to.Ptr(armworkloadorchestration.ProvisioningStateSucceeded),
		// 				},
		// 				ExtendedLocation: &armworkloadorchestration.ExtendedLocation{
		// 					Name: to.Ptr("ggfwkwklvvkrmlysvvhcj"),
		// 					Type: to.Ptr(armworkloadorchestration.ExtendedLocationTypeEdgeZone),
		// 				},
		// 				ETag: to.Ptr("xrnp"),
		// 				ID: to.Ptr("/subscriptions/612CB927-8AC8-42DD-B74E-C676C3960BA5/resourceGroups/rgconfigurationmanager/providers/Microsoft.Edge/targets/testname/solutions/testname/versions/testVersion"),
		// 				Name: to.Ptr("testVersion"),
		// 				Type: to.Ptr("Microsoft.Edge/targets/solutions/versions"),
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
		// 		NextLink: to.Ptr("https://microsoft.com/awtm"),
		// 	},
		// }
	}
}
