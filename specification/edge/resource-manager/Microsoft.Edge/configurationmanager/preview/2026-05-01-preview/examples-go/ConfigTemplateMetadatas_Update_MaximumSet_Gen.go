package armworkloadorchestration_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/workloadorchestration/armworkloadorchestration"
)

// Generated from example definition: 2026-05-01-preview/ConfigTemplateMetadatas_Update_MaximumSet_Gen.json
func ExampleConfigTemplateMetadatasClient_BeginUpdate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armworkloadorchestration.NewClientFactory("612CB927-8AC8-42DD-B74E-C676C3960BA5", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewConfigTemplateMetadatasClient().BeginUpdate(ctx, "rgconfigurationmanager", "abcde", "abcde", armworkloadorchestration.ConfigTemplateMetadataUpdate{
		Properties: &armworkloadorchestration.ConfigTemplateMetadataUpdateProperties{
			ContextID: to.Ptr("/subscriptions/612CB927-8AC8-42DD-B74E-C676C3960BA5/resourceGroups/rgconfigurationmanager/providers/Microsoft.Edge/contexts/testContext"),
			LinkedHierarchies: []*armworkloadorchestration.HierarchyMetadata{
				{
					HierarchyIDs: []*string{
						to.Ptr("/subscriptions/612CB927-8AC8-42DD-B74E-C676C3960BA5/resourceGroups/rgconfigurationmanager/providers/Microsoft.Edge/targets/testname"),
					},
					Level: to.Ptr("uwljjosdlhmyalhrvq"),
				},
			},
			UnLinkedHierarchies: []*armworkloadorchestration.HierarchyMetadata{
				{
					HierarchyIDs: []*string{
						to.Ptr("/subscriptions/612CB927-8AC8-42DD-B74E-C676C3960BA5/resourceGroups/rgconfigurationmanager/providers/Microsoft.Edge/targets/testname"),
					},
					Level: to.Ptr("zuwwzwpeur"),
				},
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
	// res = armworkloadorchestration.ConfigTemplateMetadatasClientUpdateResponse{
	// 	ConfigTemplateMetadata: armworkloadorchestration.ConfigTemplateMetadata{
	// 		Properties: &armworkloadorchestration.ConfigTemplateMetadataProperties{
	// 			ContextID: to.Ptr("/subscriptions/612CB927-8AC8-42DD-B74E-C676C3960BA5/resourceGroups/rgconfigurationmanager/providers/Microsoft.Edge/contexts/testContext"),
	// 			LinkedHierarchies: []*armworkloadorchestration.HierarchyMetadata{
	// 				{
	// 					HierarchyIDs: []*string{
	// 						to.Ptr("/subscriptions/612CB927-8AC8-42DD-B74E-C676C3960BA5/resourceGroups/rgconfigurationmanager/providers/Microsoft.Edge/targets/testname"),
	// 					},
	// 					Level: to.Ptr("uwljjosdlhmyalhrvq"),
	// 				},
	// 			},
	// 			UnLinkedHierarchies: []*armworkloadorchestration.HierarchyMetadata{
	// 				{
	// 					HierarchyIDs: []*string{
	// 						to.Ptr("/subscriptions/612CB927-8AC8-42DD-B74E-C676C3960BA5/resourceGroups/rgconfigurationmanager/providers/Microsoft.Edge/targets/testname"),
	// 					},
	// 					Level: to.Ptr("zuwwzwpeur"),
	// 				},
	// 			},
	// 			TemplateUniqueIdentifier: to.Ptr("z"),
	// 			ProvisioningState: to.Ptr(armworkloadorchestration.ProvisioningStateSucceeded),
	// 		},
	// 		ETag: to.Ptr("myohdh"),
	// 		ID: to.Ptr("/subscriptions/612CB927-8AC8-42DD-B74E-C676C3960BA5/resourceGroups/rgconfigurationmanager/providers/Microsoft.Edge/configTemplates/testname/configTemplateMetadatas/testMetadata"),
	// 		Name: to.Ptr("testMetadata"),
	// 		Type: to.Ptr("Microsoft.Edge/configTemplates/configTemplateMetadatas"),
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
