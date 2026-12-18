package armworkloadorchestration_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/workloadorchestration/armworkloadorchestration"
)

// Generated from example definition: 2026-05-01-preview/Jobs_Get_MaximumSet_Gen.json
func ExampleJobsClient_Get() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armworkloadorchestration.NewClientFactory("<subscriptionID>", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewJobsClient().Get(ctx, "subscriptions/612CB927-8AC8-42DD-B74E-C676C3960BA5/resourceGroups/rgconfigurationmanager/providers/Microsoft.Edge/targets/testTarget", "jobsName", nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armworkloadorchestration.JobsClientGetResponse{
	// 	Job: armworkloadorchestration.Job{
	// 		Properties: &armworkloadorchestration.JobProperties{
	// 			JobType: to.Ptr(armworkloadorchestration.JobTypeDeploy),
	// 			StartTime: to.Ptr(time.Date(2026, time.April, 3, 6, 50, 28, 816000000, time.UTC)),
	// 			EndTime: to.Ptr(time.Date(2026, time.April, 3, 6, 50, 28, 816000000, time.UTC)),
	// 			Status: to.Ptr(armworkloadorchestration.JobStatusNotStarted),
	// 			JobParameter: &armworkloadorchestration.JobParameterBase{
	// 				JobType: to.Ptr(armworkloadorchestration.JobType("JobParameterBase")),
	// 			},
	// 			CorrelationID: to.Ptr("sjzhftgjqcooserdvyuhydqlmfzq"),
	// 			Steps: []*armworkloadorchestration.JobStep{
	// 				{
	// 					Name: to.Ptr("ziliuets"),
	// 					Status: to.Ptr(armworkloadorchestration.JobStatusNotStarted),
	// 					StartTime: to.Ptr(time.Date(2026, time.April, 3, 6, 50, 28, 816000000, time.UTC)),
	// 					EndTime: to.Ptr(time.Date(2026, time.April, 3, 6, 50, 28, 816000000, time.UTC)),
	// 					Message: to.Ptr("yceungzedktikkmmhhwoeewjcp"),
	// 					Statistics: &armworkloadorchestration.JobStepStatisticsBase{
	// 						StatisticsType: to.Ptr(armworkloadorchestration.JobType("JobStepStatisticsBase")),
	// 					},
	// 					Steps: []*armworkloadorchestration.JobStep{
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
	// 				},
	// 			},
	// 			TriggeredBy: to.Ptr("gjabodmkrluxiqukaowrirgb"),
	// 			ProvisioningState: to.Ptr(armworkloadorchestration.ProvisioningStateSucceeded),
	// 			ErrorDetails: &armworkloadorchestration.ErrorDetail{
	// 				Code: to.Ptr("wfjndhlcqgbdf"),
	// 				Message: to.Ptr("vwlupxz"),
	// 				Target: to.Ptr("vvcgnsjtnmm"),
	// 				Details: []*armworkloadorchestration.ErrorDetail{
	// 				},
	// 				AdditionalInfo: []*armworkloadorchestration.ErrorAdditionalInfo{
	// 					{
	// 						Type: to.Ptr("zzxugrbxittbjvdjlz"),
	// 						Info: map[string]any{
	// 						},
	// 					},
	// 				},
	// 			},
	// 			AdditionalData: &armworkloadorchestration.AdditionalData{
	// 				WorkflowID: to.Ptr("auivudiogfxntjzot"),
	// 			},
	// 		},
	// 		ETag: to.Ptr("jtmssijyn"),
	// 		ID: to.Ptr("/subscriptions/612CB927-8AC8-42DD-B74E-C676C3960BA5/resourceGroups/rgconfigurationmanager/providers/Microsoft.Edge/targets/testTarget/providers/Microsoft.Edge/jobs/jobsName"),
	// 		Name: to.Ptr("jobsName"),
	// 		Type: to.Ptr("Microsoft.Edge/jobs"),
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
