package armaigateway_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/aigateway/armaigateway"
)

// Generated from example definition: 2026-11-01/AiGatewayModelList.json
func ExampleModelResourcesClient_NewListByModelProviderPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armaigateway.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewModelResourcesClient().NewListByModelProviderPager("example-rg", "example-gateway", "default", "foundry-provider", nil)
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
		// page = armaigateway.ModelResourcesClientListByModelProviderResponse{
		// 	ModelResourceListResult: armaigateway.ModelResourceListResult{
		// 		Value: []*armaigateway.ModelResource{
		// 			{
		// 				ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.ApiManagement/aigateways/example-gateway/workspaces/default/modelProviders/foundry-provider/models/gpt-4o"),
		// 				Name: to.Ptr("gpt-4o"),
		// 				Type: to.Ptr("Microsoft.ApiManagement/aigateways/workspaces/modelProviders/models"),
		// 				Properties: &armaigateway.ModelProperties{
		// 					ProvisioningState: to.Ptr(armaigateway.ProvisioningStateSucceeded),
		// 					Description: to.Ptr("Primary chat model"),
		// 					ProviderKind: to.Ptr(armaigateway.ModelProviderKindFoundry),
		// 					Deployment: &armaigateway.ModelDeployment{
		// 						ResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.CognitiveServices/accounts/example-account/deployments/gpt-4o"),
		// 						ModelName: to.Ptr("gpt-4o"),
		// 						ModelVersion: to.Ptr("2024-11-20"),
		// 					},
		// 					SupportedEndpoints: []*string{
		// 						to.Ptr("chatCompletions"),
		// 						to.Ptr("responses"),
		// 					},
		// 					Policies: []*armaigateway.Policy{
		// 						{
		// 							Type: to.Ptr(armaigateway.PolicyTypeTokenLimit),
		// 							Count: to.Ptr[int32](100000),
		// 							Period: to.Ptr(armaigateway.PolicyPeriodDay),
		// 							CounterKey: []*armaigateway.CounterDimension{
		// 								to.Ptr(armaigateway.CounterDimensionIdentity),
		// 							},
		// 						},
		// 					},
		// 					DisplayName: to.Ptr("GPT-4o"),
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
