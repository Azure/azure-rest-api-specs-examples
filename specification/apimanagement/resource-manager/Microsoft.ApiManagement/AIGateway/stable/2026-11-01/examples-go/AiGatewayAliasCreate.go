package armaigateway_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/aigateway/armaigateway"
)

// Generated from example definition: 2026-11-01/AiGatewayAliasCreate.json
func ExampleAliasResourcesClient_CreateOrUpdate_createOrUpdateAnAiGatewayAlias() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armaigateway.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewAliasResourcesClient().CreateOrUpdate(ctx, "example-rg", "example-gateway", "default", "chat", armaigateway.AliasResource{
		Properties: &armaigateway.AliasProperties{
			AliasName:   to.Ptr("chat"),
			Description: to.Ptr("Stable chat model alias"),
			BackendModels: []*armaigateway.AliasTarget{
				{
					ResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.ApiManagement/aigateways/example-gateway/workspaces/default/modelProviders/foundry-provider/models/gpt-4o"),
					Priority:   to.Ptr[int32](0),
					Weight:     to.Ptr[int32](1),
				},
			},
			SelectionOrder: []*armaigateway.AliasSelectionStage{
				to.Ptr(armaigateway.AliasSelectionStagePriority),
			},
			Policies: []*armaigateway.Policy{
				{
					Type:   to.Ptr(armaigateway.PolicyTypeCostLimit),
					Scope:  to.Ptr(armaigateway.PolicyScopeResource),
					ID:     to.Ptr("daily-budget"),
					Amount: to.Ptr[float64](10),
					Period: to.Ptr(armaigateway.PolicyPeriodDay),
					CounterKey: []*armaigateway.CounterDimension{
						to.Ptr(armaigateway.CounterDimensionIdentity),
					},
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
	// res = armaigateway.AliasResourcesClientCreateOrUpdateResponse{
	// 	AliasResource: armaigateway.AliasResource{
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.ApiManagement/aigateways/example-gateway/workspaces/default/aliases/chat"),
	// 		Name: to.Ptr("chat"),
	// 		Type: to.Ptr("Microsoft.ApiManagement/aigateways/workspaces/aliases"),
	// 		Properties: &armaigateway.AliasProperties{
	// 			ProvisioningState: to.Ptr(armaigateway.ProvisioningStateSucceeded),
	// 			AliasName: to.Ptr("chat"),
	// 			Description: to.Ptr("Stable chat model alias"),
	// 			BackendModels: []*armaigateway.AliasTarget{
	// 				{
	// 					ResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.ApiManagement/aigateways/example-gateway/workspaces/default/modelProviders/foundry-provider/models/gpt-4o"),
	// 					Priority: to.Ptr[int32](0),
	// 					Weight: to.Ptr[int32](1),
	// 				},
	// 			},
	// 			SelectionOrder: []*armaigateway.AliasSelectionStage{
	// 				to.Ptr(armaigateway.AliasSelectionStagePriority),
	// 			},
	// 			Policies: []*armaigateway.Policy{
	// 				{
	// 					Type: to.Ptr(armaigateway.PolicyTypeCostLimit),
	// 					Scope: to.Ptr(armaigateway.PolicyScopeResource),
	// 					ID: to.Ptr("daily-budget"),
	// 					Amount: to.Ptr[float64](10),
	// 					Period: to.Ptr(armaigateway.PolicyPeriodDay),
	// 					CounterKey: []*armaigateway.CounterDimension{
	// 						to.Ptr(armaigateway.CounterDimensionIdentity),
	// 					},
	// 				},
	// 			},
	// 			SupportedEndpoints: []*string{
	// 				to.Ptr("openai/v1/chat/completions"),
	// 			},
	// 			GatewayEndpoints: []*armaigateway.Endpoint{
	// 				{
	// 					URL: to.Ptr("https://example-gateway.azure-api.net/default/models/openai/v1/chat/completions"),
	// 					BaseURL: to.Ptr("https://example-gateway.azure-api.net/default/models/openai/v1"),
	// 					API: to.Ptr("v1/chat/completions"),
	// 				},
	// 			},
	// 		},
	// 	},
	// }
}
