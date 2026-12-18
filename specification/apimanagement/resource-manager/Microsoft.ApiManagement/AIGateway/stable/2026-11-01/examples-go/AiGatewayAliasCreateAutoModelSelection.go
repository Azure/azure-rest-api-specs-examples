package armaigateway_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/aigateway/armaigateway"
)

// Generated from example definition: 2026-11-01/AiGatewayAliasCreateAutoModelSelection.json
func ExampleAliasResourcesClient_CreateOrUpdate_createAnAiGatewayAliasWithAutomaticModelSelectionAndFailover() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armaigateway.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewAliasResourcesClient().CreateOrUpdate(ctx, "example-rg", "example-gateway", "default", "chat-router", armaigateway.AliasResource{
		Properties: &armaigateway.AliasProperties{
			AliasName:   to.Ptr("chat-router"),
			Description: to.Ptr("Chat alias with automatic model selection and failover"),
			BackendModels: []*armaigateway.AliasTarget{
				{
					ResourceID:        to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.ApiManagement/aigateways/example-gateway/workspaces/default/modelProviders/foundry-provider/models/gpt-4o"),
					SelectorModelName: to.Ptr("gpt-4o"),
					Priority:          to.Ptr[int32](0),
					Weight:            to.Ptr[int32](1),
				},
				{
					ResourceID:        to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.ApiManagement/aigateways/example-gateway/workspaces/default/modelProviders/foundry-provider/models/gpt-4o-mini"),
					SelectorModelName: to.Ptr("gpt-4o-mini"),
					Priority:          to.Ptr[int32](0),
					Weight:            to.Ptr[int32](1),
				},
			},
			SelectionOrder: []*armaigateway.AliasSelectionStage{
				to.Ptr(armaigateway.AliasSelectionStageAutoModelSelection),
				to.Ptr(armaigateway.AliasSelectionStagePriority),
			},
			AutoModelSelection: &armaigateway.ModelSelection{
				Objective: to.Ptr(armaigateway.ModelSelectionObjectiveBalanced),
				AllowedRequestOverrides: []*armaigateway.AllowedRequestOverride{
					to.Ptr(armaigateway.AllowedRequestOverrideModel),
					to.Ptr(armaigateway.AllowedRequestOverrideObjective),
					to.Ptr(armaigateway.AllowedRequestOverrideFilterModelsForToolCompatibility),
				},
			},
			Failures: []*armaigateway.AliasFailureRule{
				{
					When:          to.Ptr("@cel(response != null && response.status_code in [429, 500, 503])"),
					RetryAttempts: to.Ptr[int32](1),
					ExcludeFor:    to.Ptr("PT30S"),
				},
			},
			MaxRetryAttempts: to.Ptr[int32](2),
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
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.ApiManagement/aigateways/example-gateway/workspaces/default/aliases/chat-router"),
	// 		Name: to.Ptr("chat-router"),
	// 		Type: to.Ptr("Microsoft.ApiManagement/aigateways/workspaces/aliases"),
	// 		Properties: &armaigateway.AliasProperties{
	// 			ProvisioningState: to.Ptr(armaigateway.ProvisioningStateSucceeded),
	// 			AliasName: to.Ptr("chat-router"),
	// 			Description: to.Ptr("Chat alias with automatic model selection and failover"),
	// 			BackendModels: []*armaigateway.AliasTarget{
	// 				{
	// 					ResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.ApiManagement/aigateways/example-gateway/workspaces/default/modelProviders/foundry-provider/models/gpt-4o"),
	// 					SelectorModelName: to.Ptr("gpt-4o"),
	// 					Priority: to.Ptr[int32](0),
	// 					Weight: to.Ptr[int32](1),
	// 				},
	// 				{
	// 					ResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.ApiManagement/aigateways/example-gateway/workspaces/default/modelProviders/foundry-provider/models/gpt-4o-mini"),
	// 					SelectorModelName: to.Ptr("gpt-4o-mini"),
	// 					Priority: to.Ptr[int32](0),
	// 					Weight: to.Ptr[int32](1),
	// 				},
	// 			},
	// 			SelectionOrder: []*armaigateway.AliasSelectionStage{
	// 				to.Ptr(armaigateway.AliasSelectionStageAutoModelSelection),
	// 				to.Ptr(armaigateway.AliasSelectionStagePriority),
	// 			},
	// 			AutoModelSelection: &armaigateway.ModelSelection{
	// 				Objective: to.Ptr(armaigateway.ModelSelectionObjectiveBalanced),
	// 				AllowedRequestOverrides: []*armaigateway.AllowedRequestOverride{
	// 					to.Ptr(armaigateway.AllowedRequestOverrideModel),
	// 					to.Ptr(armaigateway.AllowedRequestOverrideObjective),
	// 					to.Ptr(armaigateway.AllowedRequestOverrideFilterModelsForToolCompatibility),
	// 				},
	// 			},
	// 			Failures: []*armaigateway.AliasFailureRule{
	// 				{
	// 					When: to.Ptr("@cel(response != null && response.status_code in [429, 500, 503])"),
	// 					RetryAttempts: to.Ptr[int32](1),
	// 					ExcludeFor: to.Ptr("PT30S"),
	// 				},
	// 			},
	// 			MaxRetryAttempts: to.Ptr[int32](2),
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
