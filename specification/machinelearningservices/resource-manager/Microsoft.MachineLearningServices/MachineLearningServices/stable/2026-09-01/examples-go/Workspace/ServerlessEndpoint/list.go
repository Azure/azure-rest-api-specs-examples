package armmachinelearning_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/machinelearning/armmachinelearning/v5"
)

// Generated from example definition: 2026-09-01/Workspace/ServerlessEndpoint/list.json
func ExampleServerlessEndpointsClient_NewListPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armmachinelearning.NewClientFactory("00000000-1111-2222-3333-444444444444", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewServerlessEndpointsClient().NewListPager("test-rg", "my-aml-workspace", nil)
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
		// page = armmachinelearning.ServerlessEndpointsClientListResponse{
		// 	ServerlessEndpointTrackedResourceArmPaginatedResult: armmachinelearning.ServerlessEndpointTrackedResourceArmPaginatedResult{
		// 		NextLink: to.Ptr("https://management.azure.com/subscriptions/34adfa4f-cedf-4dc0-ba29-b6d1a69ab345/resourceGroups/testrg123/providers/Microsoft.MachineLearningServices/workspaces/my-aml-workspace/serverlessEndpoints?api-version=2026-09-01&$skip=2"),
		// 		Value: []*armmachinelearning.ServerlessEndpoint{
		// 			{
		// 				Name: to.Ptr("string"),
		// 				Type: to.Ptr("string"),
		// 				ID: to.Ptr("string"),
		// 				Identity: &armmachinelearning.ManagedServiceIdentity{
		// 					Type: to.Ptr(armmachinelearning.ManagedServiceIdentityTypeUserAssigned),
		// 					PrincipalID: to.Ptr("00000000-1111-2222-3333-444444444444"),
		// 					TenantID: to.Ptr("00000000-1111-2222-3333-444444444444"),
		// 					UserAssignedIdentities: map[string]*armmachinelearning.UserAssignedIdentity{
		// 						"string": &armmachinelearning.UserAssignedIdentity{
		// 							ClientID: to.Ptr("00000000-1111-2222-3333-444444444444"),
		// 							PrincipalID: to.Ptr("00000000-1111-2222-3333-444444444444"),
		// 						},
		// 					},
		// 				},
		// 				Kind: to.Ptr("string"),
		// 				Location: to.Ptr("string"),
		// 				Properties: &armmachinelearning.ServerlessEndpointProperties{
		// 					AuthMode: to.Ptr(armmachinelearning.ServerlessInferenceEndpointAuthModeKey),
		// 					ContentSafety: &armmachinelearning.ContentSafety{
		// 						ContentSafetyStatus: to.Ptr(armmachinelearning.ContentSafetyStatusDisabled),
		// 					},
		// 					EndpointState: to.Ptr(armmachinelearning.ServerlessEndpointStateReinstating),
		// 					InferenceEndpoint: &armmachinelearning.ServerlessInferenceEndpoint{
		// 						Headers: map[string]*string{
		// 							"string": to.Ptr("string"),
		// 						},
		// 						URI: to.Ptr("https://www.contoso.com/example"),
		// 					},
		// 					MarketplaceSubscriptionID: to.Ptr("string"),
		// 					ModelSettings: &armmachinelearning.ModelSettings{
		// 						ModelID: to.Ptr("string"),
		// 					},
		// 					ProvisioningState: to.Ptr(armmachinelearning.EndpointProvisioningStateUpdating),
		// 				},
		// 				SKU: &armmachinelearning.SKU{
		// 					Name: to.Ptr("string"),
		// 					Capacity: to.Ptr[int32](1),
		// 					Family: to.Ptr("string"),
		// 					Size: to.Ptr("string"),
		// 					Tier: to.Ptr(armmachinelearning.SKUTierBasic),
		// 				},
		// 				SystemData: &armmachinelearning.SystemData{
		// 					CreatedAt: to.Ptr(time.Date(2020, time.January, 1, 12, 22, 56, 999000000, time.UTC)),
		// 					CreatedBy: to.Ptr("string"),
		// 					CreatedByType: to.Ptr(armmachinelearning.CreatedByTypeManagedIdentity),
		// 					LastModifiedAt: to.Ptr(time.Date(2020, time.January, 1, 12, 22, 56, 999000000, time.UTC)),
		// 					LastModifiedBy: to.Ptr("string"),
		// 					LastModifiedByType: to.Ptr(armmachinelearning.CreatedByTypeUser),
		// 				},
		// 				Tags: map[string]*string{
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
