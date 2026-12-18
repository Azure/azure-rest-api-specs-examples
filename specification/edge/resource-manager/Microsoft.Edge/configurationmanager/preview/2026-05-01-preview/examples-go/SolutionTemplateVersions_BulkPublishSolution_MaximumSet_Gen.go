package armworkloadorchestration_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/workloadorchestration/armworkloadorchestration"
)

// Generated from example definition: 2026-05-01-preview/SolutionTemplateVersions_BulkPublishSolution_MaximumSet_Gen.json
func ExampleSolutionTemplateVersionsClient_BeginBulkPublishSolution() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armworkloadorchestration.NewClientFactory("612CB927-8AC8-42DD-B74E-C676C3960BA5", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewSolutionTemplateVersionsClient().BeginBulkPublishSolution(ctx, "rgconfigurationmanager", "testname", "1.0.0", armworkloadorchestration.BulkPublishSolutionParameter{
		Targets: []*armworkloadorchestration.BulkPublishTargetDetails{
			{
				TargetID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.Edge/Targets/target"),
				SolutionDependencies: []*armworkloadorchestration.SolutionDependencyParameter{
					{
						SolutionVersionID:       to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.Edge/Targets/target/Solutions/solution/Versions/solution-1.0.0.1"),
						SolutionTemplateID:      to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.Edge/SolutionTemplates/st"),
						SolutionTemplateVersion: to.Ptr("bwji"),
						SolutionInstanceName:    to.Ptr("testname"),
						TargetID:                to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.Edge/Targets/target"),
						Dependencies:            []*armworkloadorchestration.SolutionDependencyParameter{},
					},
				},
				SolutionInstanceName:  to.Ptr("testname"),
				SolutionVersionID:     to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.Edge/Targets/target/Solutions/solution/Versions/solution-1.0.0.1"),
				SolutionConfiguration: to.Ptr("mxnhusmdpoxqmbujrudeildj"),
			},
		},
		SolutionInstanceName: to.Ptr("testname"),
		SolutionDependencies: []*armworkloadorchestration.SolutionDependencyParameter{
			{
				SolutionVersionID:       to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.Edge/Targets/target/Solutions/solution/Versions/solution-1.0.0.1"),
				SolutionTemplateID:      to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.Edge/SolutionTemplates/st"),
				SolutionTemplateVersion: to.Ptr("bwji"),
				SolutionInstanceName:    to.Ptr("testname"),
				TargetID:                to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.Edge/Targets/target"),
				Dependencies:            []*armworkloadorchestration.SolutionDependencyParameter{},
			},
		},
		SolutionConfiguration: to.Ptr("tkkfcy"),
	}, nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	_, err = poller.PollUntilDone(ctx, nil)
	if err != nil {
		log.Fatalf("failed to poll the result: %v", err)
	}
}
