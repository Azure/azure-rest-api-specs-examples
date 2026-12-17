package armaigateway_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/aigateway/armaigateway"
)

// Generated from example definition: 2026-11-01/AiGatewayWorkspaceUpdate.json
func ExampleWorkspaceResourcesClient_Update() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armaigateway.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewWorkspaceResourcesClient().Update(ctx, "example-rg", "example-gateway", "default", "*", armaigateway.WorkspaceUpdateParameters{
		Properties: &armaigateway.WorkspaceUpdateProperties{
			Policies: []*armaigateway.PolicyUpdate{
				{
					Type:   to.Ptr(armaigateway.PolicyTypeTokenLimit),
					Scope:  to.Ptr(armaigateway.PolicyScopeWorkspace),
					Count:  to.Ptr[int32](100000),
					Period: to.Ptr(armaigateway.PolicyPeriodDay),
					CounterKey: []*armaigateway.CounterDimension{
						to.Ptr(armaigateway.CounterDimensionIdentity),
					},
				},
				{
					Type:   to.Ptr(armaigateway.PolicyTypeCostLimit),
					Scope:  to.Ptr(armaigateway.PolicyScopeWorkspace),
					ID:     to.Ptr("monthly-budget"),
					Amount: to.Ptr[float64](100),
					Period: to.Ptr(armaigateway.PolicyPeriodMonth),
					CounterKey: []*armaigateway.CounterDimension{
						to.Ptr(armaigateway.CounterDimensionIdentity),
					},
					Overrides: []*armaigateway.CostLimitOverrideUpdate{
						{
							Claims: []*armaigateway.NameValuePairUpdate{
								{
									Name:  to.Ptr("oid"),
									Value: to.Ptr("example-user"),
								},
							},
							Amount: to.Ptr[float64](200),
						},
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
	// res = armaigateway.WorkspaceResourcesClientUpdateResponse{
	// 	WorkspaceResource: armaigateway.WorkspaceResource{
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.ApiManagement/aigateways/example-gateway/workspaces/default"),
	// 		Name: to.Ptr("default"),
	// 		Type: to.Ptr("Microsoft.ApiManagement/aigateways/workspaces"),
	// 		Properties: &armaigateway.WorkspaceProperties{
	// 			ProvisioningState: to.Ptr(armaigateway.ProvisioningStateSucceeded),
	// 			DisplayName: to.Ptr("Default"),
	// 			Description: to.Ptr("Default AI Gateway workspace."),
	// 			Policies: []*armaigateway.Policy{
	// 				{
	// 					Type: to.Ptr(armaigateway.PolicyTypeTokenLimit),
	// 					Scope: to.Ptr(armaigateway.PolicyScopeWorkspace),
	// 					Count: to.Ptr[int32](100000),
	// 					Period: to.Ptr(armaigateway.PolicyPeriodDay),
	// 					CounterKey: []*armaigateway.CounterDimension{
	// 						to.Ptr(armaigateway.CounterDimensionIdentity),
	// 					},
	// 				},
	// 				{
	// 					Type: to.Ptr(armaigateway.PolicyTypeCostLimit),
	// 					Scope: to.Ptr(armaigateway.PolicyScopeWorkspace),
	// 					ID: to.Ptr("monthly-budget"),
	// 					Amount: to.Ptr[float64](100),
	// 					Period: to.Ptr(armaigateway.PolicyPeriodMonth),
	// 					CounterKey: []*armaigateway.CounterDimension{
	// 						to.Ptr(armaigateway.CounterDimensionIdentity),
	// 					},
	// 					Overrides: []*armaigateway.CostLimitOverride{
	// 						{
	// 							Claims: []*armaigateway.NameValuePair{
	// 								{
	// 									Name: to.Ptr("oid"),
	// 									Value: to.Ptr("example-user"),
	// 								},
	// 							},
	// 							Amount: to.Ptr[float64](200),
	// 						},
	// 					},
	// 				},
	// 			},
	// 		},
	// 	},
	// }
}
