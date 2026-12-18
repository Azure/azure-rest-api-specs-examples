package armworkloadorchestration_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/workloadorchestration/armworkloadorchestration"
)

// Generated from example definition: 2026-05-01-preview/SolutionTemplates_ListByResourceGroup_MinimumSet_Gen.json
func ExampleSolutionTemplatesClient_NewListByResourceGroupPager_solutionTemplatesListByResourceGroupMaximumSetGeneratedByMinimumSetRule() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armworkloadorchestration.NewClientFactory("612CB927-8AC8-42DD-B74E-C676C3960BA5", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewSolutionTemplatesClient().NewListByResourceGroupPager("rgconfigurationmanager", nil)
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
		// page = armworkloadorchestration.SolutionTemplatesClientListByResourceGroupResponse{
		// 	SolutionTemplateListResult: armworkloadorchestration.SolutionTemplateListResult{
		// 		Value: []*armworkloadorchestration.SolutionTemplate{
		// 			{
		// 				Location: to.Ptr("jrsskqyliezys"),
		// 				ID: to.Ptr("/subscriptions/612CB927-8AC8-42DD-B74E-C676C3960BA5/resourceGroups/rgconfigurationmanager/providers/Microsoft.Edge/solutionTemplates/testSolutionTemplate"),
		// 				Name: to.Ptr("testSolutionTemplate"),
		// 				Type: to.Ptr("Microsoft.Edge/solutionTemplates"),
		// 			},
		// 		},
		// 	},
		// }
	}
}
