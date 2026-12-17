package armaigateway_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/aigateway/armaigateway"
)

// Generated from example definition: 2026-11-01/AiGatewayApiKeyList.json
func ExampleAPIKeyResourcesClient_NewListByAiGatewayPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armaigateway.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewAPIKeyResourcesClient().NewListByAiGatewayPager("example-rg", "example-gateway", nil)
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
		// page = armaigateway.APIKeyResourcesClientListByAiGatewayResponse{
		// 	APIKeyResourceListResult: armaigateway.APIKeyResourceListResult{
		// 		Value: []*armaigateway.APIKeyResource{
		// 			{
		// 				ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.ApiManagement/aigateways/example-gateway/apiKeys/application-key"),
		// 				Name: to.Ptr("application-key"),
		// 				Type: to.Ptr("Microsoft.ApiManagement/aigateways/apiKeys"),
		// 				Properties: &armaigateway.APIKeyProperties{
		// 					ProvisioningState: to.Ptr(armaigateway.ProvisioningStateSucceeded),
		// 					DisplayName: to.Ptr("Application key"),
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
