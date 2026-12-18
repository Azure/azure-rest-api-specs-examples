package armworkloadorchestration_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/workloadorchestration/armworkloadorchestration"
)

// Generated from example definition: 2026-05-01-preview/SolutionTemplates_CreateVersion_MaximumSet_Gen.json
func ExampleSolutionTemplatesClient_BeginCreateVersion() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armworkloadorchestration.NewClientFactory("612CB927-8AC8-42DD-B74E-C676C3960BA5", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewSolutionTemplatesClient().BeginCreateVersion(ctx, "rgconfigurationmanager", "testname", armworkloadorchestration.SolutionTemplateVersionWithUpdateType{
		UpdateType: to.Ptr(armworkloadorchestration.UpdateTypeMajor),
		Version:    to.Ptr("1.0.0"),
		SolutionTemplateVersion: &armworkloadorchestration.SolutionTemplateVersion{
			Properties: &armworkloadorchestration.SolutionTemplateVersionProperties{
				Specification:    map[string]any{},
				OrchestratorType: to.Ptr(armworkloadorchestration.OrchestratorTypeTO),
				InternalState:    to.Ptr(armworkloadorchestration.InternalStatePendingValidation),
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
	// res = armworkloadorchestration.SolutionTemplatesClientCreateVersionResponse{
	// 	SolutionTemplateVersion: armworkloadorchestration.SolutionTemplateVersion{
	// 		Properties: &armworkloadorchestration.SolutionTemplateVersionProperties{
	// 			Specification: map[string]any{
	// 			},
	// 			OrchestratorType: to.Ptr(armworkloadorchestration.OrchestratorTypeTO),
	// 			InternalState: to.Ptr(armworkloadorchestration.InternalStatePendingValidation),
	// 			ProvisioningState: to.Ptr(armworkloadorchestration.ProvisioningStateSucceeded),
	// 		},
	// 		ETag: to.Ptr("vonqctoicswtfwansrdqagxut"),
	// 		ID: to.Ptr("/subscriptions/612CB927-8AC8-42DD-B74E-C676C3960BA5/resourceGroups/rgconfigurationmanager/providers/Microsoft.Edge/solutionTemplates/testname"),
	// 		Name: to.Ptr("testname"),
	// 		Type: to.Ptr("Microsoft.Edge/solutionTemplates"),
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
