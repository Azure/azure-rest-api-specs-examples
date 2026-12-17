package armworkloadorchestration_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/workloadorchestration/armworkloadorchestration"
)

// Generated from example definition: 2026-05-01-preview/Targets_ResolveConfiguration_MaximumSet_Gen.json
func ExampleTargetsClient_BeginResolveConfiguration() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armworkloadorchestration.NewClientFactory("612CB927-8AC8-42DD-B74E-C676C3960BA5", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewTargetsClient().BeginResolveConfiguration(ctx, "rgconfigurationmanager", "testname", armworkloadorchestration.SolutionTemplateParameter{
		SolutionTemplateVersionID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.Edge/SolutionTemplates/st/versions/1.0.0"),
		SolutionInstanceName:      to.Ptr("testname"),
		SolutionDependencies: []*armworkloadorchestration.SolutionDependencyParameter{
			{
				SolutionVersionID:       to.Ptr("bqeggxlmrbyitmhbfcsumackq"),
				SolutionTemplateID:      to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.Edge/SolutionTemplates/st"),
				SolutionTemplateVersion: to.Ptr("bwji"),
				SolutionInstanceName:    to.Ptr("testname"),
				TargetID:                to.Ptr("vpzvkhtgzwtrnbktyvsltfcel"),
				Dependencies:            []*armworkloadorchestration.SolutionDependencyParameter{},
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
	// res = armworkloadorchestration.TargetsClientResolveConfigurationResponse{
	// 	ResolvedConfiguration: armworkloadorchestration.ResolvedConfiguration{
	// 		Configuration: to.Ptr("ditxwqqzwxognewlzkkq"),
	// 	},
	// }
}
