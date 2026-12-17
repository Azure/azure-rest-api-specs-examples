package armworkloadorchestration_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/workloadorchestration/armworkloadorchestration"
)

// Generated from example definition: 2026-05-01-preview/Contexts_ListByResourceGroup_MaximumSet_Gen.json
func ExampleContextsClient_NewListByResourceGroupPager_contextsListByResourceGroupMaximumSetGeneratedByMaximumSetRule() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armworkloadorchestration.NewClientFactory("612CB927-8AC8-42DD-B74E-C676C3960BA5", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewContextsClient().NewListByResourceGroupPager("rgconfigurationmanager", nil)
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
		// page = armworkloadorchestration.ContextsClientListByResourceGroupResponse{
		// 	ContextListResult: armworkloadorchestration.ContextListResult{
		// 		Value: []*armworkloadorchestration.Context{
		// 			{
		// 				Properties: &armworkloadorchestration.ContextProperties{
		// 					UniqueIdentifier: to.Ptr("gszeyktrrbddmhbhkdhrxh"),
		// 					Capabilities: []*armworkloadorchestration.Capability{
		// 						{
		// 							Name: to.Ptr("alufbbxccup"),
		// 							State: to.Ptr(armworkloadorchestration.ResourceStateActive),
		// 							Description: to.Ptr("oojnzvcggvlzxtievgetl"),
		// 						},
		// 					},
		// 					Hierarchies: []*armworkloadorchestration.Hierarchy{
		// 						{
		// 							Name: to.Ptr("fz"),
		// 							Description: to.Ptr("owrev"),
		// 						},
		// 					},
		// 					ProvisioningState: to.Ptr(armworkloadorchestration.ProvisioningStateSucceeded),
		// 				},
		// 				Tags: map[string]*string{
		// 				},
		// 				Location: to.Ptr("ctfi"),
		// 				ID: to.Ptr("/subscriptions/612CB927-8AC8-42DD-B74E-C676C3960BA5/resourceGroups/rgconfigurationmanager/providers/Microsoft.Edge/contexts/testContext"),
		// 				Name: to.Ptr("testContext"),
		// 				Type: to.Ptr("Microsoft.Edge/contexts"),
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
