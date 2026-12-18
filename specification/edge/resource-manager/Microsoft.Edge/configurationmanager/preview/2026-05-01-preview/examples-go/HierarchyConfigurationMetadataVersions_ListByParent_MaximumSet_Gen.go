package armworkloadorchestration_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/workloadorchestration/armworkloadorchestration"
)

// Generated from example definition: 2026-05-01-preview/HierarchyConfigurationMetadataVersions_ListByParent_MaximumSet_Gen.json
func ExampleHierarchyConfigurationMetadataVersionsClient_NewListByParentPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armworkloadorchestration.NewClientFactory("<subscriptionID>", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewHierarchyConfigurationMetadataVersionsClient().NewListByParentPager("subscriptions/612CB927-8AC8-42DD-B74E-C676C3960BA5/resourceGroups/rgconfigurationmanager/providers/Microsoft.Edge/targets/testTarget", "ct101", nil)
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
		// page = armworkloadorchestration.HierarchyConfigurationMetadataVersionsClientListByParentResponse{
		// 	HierarchyConfigurationMetadataVersionListResult: armworkloadorchestration.HierarchyConfigurationMetadataVersionListResult{
		// 		Value: []*armworkloadorchestration.HierarchyConfigurationMetadataVersion{
		// 			{
		// 				Properties: &armworkloadorchestration.HierarchyConfigurationMetadataVersionProperties{
		// 					ParentDisplayName: to.Ptr("testname"),
		// 					ConfigTemplateVersionID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/my-rg/providers/Microsoft.Edge/configTemplates/ct1/versions/1.0.0"),
		// 					SchemaID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/my-rg/providers/Microsoft.Edge/configTemplates/ct1/versions/1.0.0/ConfigTemplateSchemas/ctSchema"),
		// 					DynamicConfigurationVersionID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/my-rg/providers/Microsoft.Edge/configurations/myConfig/DynamicConfigurations/myDc/versions/version1"),
		// 					ConfigurationStatus: to.Ptr(armworkloadorchestration.ConfigTemplateConfigurationStateConfigurationCompleted),
		// 				},
		// 				ID: to.Ptr("/subscriptions/612CB927-8AC8-42DD-B74E-C676C3960BA5/resourceGroups/rgconfigurationmanager/providers/Microsoft.Edge/targets/testTarget/providers/Microsoft.Edge/hierarchyConfigurationMetadataVersions/testVersion"),
		// 				Name: to.Ptr("testVersion"),
		// 				Type: to.Ptr("Microsoft.Edge/hierarchyConfigurationMetadataVersions"),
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
