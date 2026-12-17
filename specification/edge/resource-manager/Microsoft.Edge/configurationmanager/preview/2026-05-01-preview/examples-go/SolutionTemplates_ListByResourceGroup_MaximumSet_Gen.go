package armworkloadorchestration_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/workloadorchestration/armworkloadorchestration"
)

// Generated from example definition: 2026-05-01-preview/SolutionTemplates_ListByResourceGroup_MaximumSet_Gen.json
func ExampleSolutionTemplatesClient_NewListByResourceGroupPager_solutionTemplatesListByResourceGroupMaximumSetGeneratedByMaximumSetRule() {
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
		// 				Properties: &armworkloadorchestration.SolutionTemplateProperties{
		// 					UniqueIdentifier: to.Ptr("malqdtibiz"),
		// 					Capabilities: []*string{
		// 						to.Ptr("xhycgngfkknnrm"),
		// 					},
		// 					LatestVersion: to.Ptr("zhiztwsogwnauk"),
		// 					State: to.Ptr(armworkloadorchestration.ResourceStateActive),
		// 					EnableExternalValidation: to.Ptr(true),
		// 					ProvisioningState: to.Ptr(armworkloadorchestration.ProvisioningStateSucceeded),
		// 					Description: to.Ptr("vqxthgbjnisgbfqji"),
		// 				},
		// 				ETag: to.Ptr("hyznzpyjnfpmhpflhcfzmxc"),
		// 				Tags: map[string]*string{
		// 				},
		// 				Location: to.Ptr("jrsskqyliezys"),
		// 				ID: to.Ptr("/subscriptions/612CB927-8AC8-42DD-B74E-C676C3960BA5/resourceGroups/rgconfigurationmanager/providers/Microsoft.Edge/solutionTemplates/testSolutionTemplate"),
		// 				Name: to.Ptr("testSolutionTemplate"),
		// 				Type: to.Ptr("Microsoft.Edge/solutionTemplates"),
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
		// 		NextLink: to.Ptr("https://microsoft.com/aomszruf"),
		// 	},
		// }
	}
}
