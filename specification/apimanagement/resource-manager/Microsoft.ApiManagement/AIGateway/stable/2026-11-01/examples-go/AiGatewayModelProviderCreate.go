package armaigateway_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/aigateway/armaigateway"
)

// Generated from example definition: 2026-11-01/AiGatewayModelProviderCreate.json
func ExampleModelProviderResourcesClient_CreateOrUpdate_createAFoundryModelProvider() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armaigateway.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewModelProviderResourcesClient().CreateOrUpdate(ctx, "example-rg", "example-gateway", "default", "foundry-provider", armaigateway.ModelProviderResource{
		Properties: &armaigateway.ModelProviderProperties{
			ModelProviderType: to.Ptr(armaigateway.ModelProviderKindFoundry),
			DisplayName:       to.Ptr("Foundry provider"),
			Foundry: &armaigateway.FoundryProviderConfiguration{
				Endpoint: &armaigateway.DestinationEndpoint{
					URL: to.Ptr("https://example-foundry.services.ai.azure.com"),
				},
				ResourceIDs: []*string{
					to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.CognitiveServices/accounts/example-account"),
				},
			},
			Authentication: &armaigateway.ModelProviderAuthentication{
				ManagedIdentity: &armaigateway.ManagedIdentityAuthentication{
					Resource: to.Ptr("https://cognitiveservices.azure.com"),
				},
			},
		},
	}, nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armaigateway.ModelProviderResourcesClientCreateOrUpdateResponse{
	// 	ModelProviderResource: armaigateway.ModelProviderResource{
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.ApiManagement/aigateways/example-gateway/workspaces/default/modelProviders/foundry-provider"),
	// 		Name: to.Ptr("foundry-provider"),
	// 		Type: to.Ptr("Microsoft.ApiManagement/aigateways/workspaces/modelProviders"),
	// 		Properties: &armaigateway.ModelProviderProperties{
	// 			ProvisioningState: to.Ptr(armaigateway.ProvisioningStateSucceeded),
	// 			ModelProviderType: to.Ptr(armaigateway.ModelProviderKindFoundry),
	// 			DisplayName: to.Ptr("Foundry provider"),
	// 			Foundry: &armaigateway.FoundryProviderConfiguration{
	// 				Endpoint: &armaigateway.DestinationEndpoint{
	// 					URL: to.Ptr("https://example-foundry.services.ai.azure.com"),
	// 				},
	// 				ResourceIDs: []*string{
	// 					to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.CognitiveServices/accounts/example-account"),
	// 				},
	// 			},
	// 			Authentication: &armaigateway.ModelProviderAuthentication{
	// 				ManagedIdentity: &armaigateway.ManagedIdentityAuthentication{
	// 					Resource: to.Ptr("https://cognitiveservices.azure.com"),
	// 				},
	// 			},
	// 		},
	// 	},
	// }
}
