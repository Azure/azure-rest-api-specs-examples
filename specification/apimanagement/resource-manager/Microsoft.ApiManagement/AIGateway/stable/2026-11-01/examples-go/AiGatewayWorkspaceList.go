package armaigateway_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/aigateway/armaigateway"
)

// Generated from example definition: 2026-11-01/AiGatewayWorkspaceList.json
func ExampleWorkspaceResourcesClient_NewListByAiGatewayPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armaigateway.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewWorkspaceResourcesClient().NewListByAiGatewayPager("example-rg", "example-gateway", nil)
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
		// page = armaigateway.WorkspaceResourcesClientListByAiGatewayResponse{
		// 	WorkspaceResourceListResult: armaigateway.WorkspaceResourceListResult{
		// 		Value: []*armaigateway.WorkspaceResource{
		// 			{
		// 				ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.ApiManagement/aigateways/example-gateway/workspaces/default"),
		// 				Name: to.Ptr("default"),
		// 				Type: to.Ptr("Microsoft.ApiManagement/aigateways/workspaces"),
		// 				Properties: &armaigateway.WorkspaceProperties{
		// 					ProvisioningState: to.Ptr(armaigateway.ProvisioningStateSucceeded),
		// 					DisplayName: to.Ptr("Default"),
		// 					Description: to.Ptr("Default AI Gateway workspace."),
		// 					Policies: []*armaigateway.Policy{
		// 						{
		// 							Type: to.Ptr(armaigateway.PolicyTypeTokenLimit),
		// 							Scope: to.Ptr(armaigateway.PolicyScopeWorkspace),
		// 							Count: to.Ptr[int32](100000),
		// 							Period: to.Ptr(armaigateway.PolicyPeriodDay),
		// 							CounterKey: []*armaigateway.CounterDimension{
		// 								to.Ptr(armaigateway.CounterDimensionIdentity),
		// 							},
		// 						},
		// 					},
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
