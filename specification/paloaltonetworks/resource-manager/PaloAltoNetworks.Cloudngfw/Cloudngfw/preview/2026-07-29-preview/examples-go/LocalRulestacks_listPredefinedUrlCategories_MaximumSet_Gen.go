package armpanngfw_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/paloaltonetworksngfw/armpanngfw/v2"
)

// Generated from example definition: 2026-07-29-preview/LocalRulestacks_listPredefinedUrlCategories_MaximumSet_Gen.json
func ExampleLocalRulestacksClient_NewListPredefinedURLCategoriesPager_localRulestacksListPredefinedUrlCategoriesMaximumSetGen() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armpanngfw.NewClientFactory("2bf4a339-294d-4c25-b0b2-ef649e9f5c27", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewLocalRulestacksClient().NewListPredefinedURLCategoriesPager("rgopenapi", "lrs1", &armpanngfw.LocalRulestacksClientListPredefinedURLCategoriesOptions{
		Skip: to.Ptr("a6a321"),
		Top:  to.Ptr[int32](20)})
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
		// page = armpanngfw.LocalRulestacksClientListPredefinedURLCategoriesResponse{
		// 	PredefinedURLCategoriesResponse: armpanngfw.PredefinedURLCategoriesResponse{
		// 		NextLink: to.Ptr("https://management.azure.com/subscriptions/2bf4a339-294d-4c25-b0b2-ef649e9f5c27/resourceGroups/rgopenapi/providers/PaloAltoNetworks.Cloudngfw/localRulestacks/lrs1/listPredefinedUrlCategories?api-version=2026-07-29-preview&$skiptoken=xyz"),
		// 		Value: []*armpanngfw.PredefinedURLCategory{
		// 			{
		// 				Name: to.Ptr("aaaaaaaaaaaaaaaaaaaaaaaaa"),
		// 				Action: to.Ptr("aaaaaaa"),
		// 			},
		// 		},
		// 	},
		// }
	}
}
