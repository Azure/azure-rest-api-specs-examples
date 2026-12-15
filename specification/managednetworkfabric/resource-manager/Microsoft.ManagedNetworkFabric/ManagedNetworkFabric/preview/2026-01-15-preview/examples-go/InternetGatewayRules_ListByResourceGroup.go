package armmanagednetworkfabric_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/managednetworkfabric/armmanagednetworkfabric/v3"
)

// Generated from example definition: 2026-01-15-preview/InternetGatewayRules_ListByResourceGroup.json
func ExampleInternetGatewayRulesClient_NewListByResourceGroupPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armmanagednetworkfabric.NewClientFactory("0000ABCD-0A0B-0000-0000-000000ABCDEF", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewInternetGatewayRulesClient().NewListByResourceGroupPager("example-internetGatewayRule", nil)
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
		// page = armmanagednetworkfabric.InternetGatewayRulesClientListByResourceGroupResponse{
		// 	InternetGatewayRulesListResult: armmanagednetworkfabric.InternetGatewayRulesListResult{
		// 		Value: []*armmanagednetworkfabric.InternetGatewayRule{
		// 			{
		// 				Properties: &armmanagednetworkfabric.InternetGatewayRuleProperties{
		// 					Annotation: to.Ptr("annotationValue"),
		// 					RuleProperties: &armmanagednetworkfabric.RuleProperties{
		// 						Action: to.Ptr(armmanagednetworkfabric.ActionAllow),
		// 						AddressList: []*string{
		// 							to.Ptr("10.10.10.10"),
		// 						},
		// 						Condition: to.Ptr(armmanagednetworkfabric.RuleConditionOr),
		// 						DestinationAddressList: []*string{
		// 							to.Ptr("11.11.10.11"),
		// 						},
		// 						SourceAddressList: []*string{
		// 							to.Ptr("10.10.10.10"),
		// 						},
		// 						HeaderAddressList: []*armmanagednetworkfabric.HeaderAddressProperties{
		// 							{
		// 								HeaderName: to.Ptr("abcHeader"),
		// 								AddressList: []*string{
		// 									to.Ptr("10.10.10.10"),
		// 								},
		// 							},
		// 						},
		// 					},
		// 					LastOperation: &armmanagednetworkfabric.LastOperationProperties{
		// 						Details: to.Ptr("Succeeded"),
		// 					},
		// 					ProvisioningState: to.Ptr(armmanagednetworkfabric.ProvisioningStateAccepted),
		// 					InternetGatewayIDs: []*string{
		// 						to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/internetGateways/example-internetGateway"),
		// 					},
		// 				},
		// 				Tags: map[string]*string{
		// 					"KeyID": to.Ptr("KeyValue"),
		// 				},
		// 				Location: to.Ptr("eastus"),
		// 				ID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/internetGatewayRules/example-InternetGatewayRule"),
		// 				Name: to.Ptr("example-internetGatewayRule"),
		// 				Type: to.Ptr("microsoft.managednetworkfabric/internetGatewayRules"),
		// 				SystemData: &armmanagednetworkfabric.SystemData{
		// 					CreatedBy: to.Ptr("email@address.com"),
		// 					CreatedByType: to.Ptr(armmanagednetworkfabric.CreatedByTypeUser),
		// 					CreatedAt: to.Ptr(time.Date(2023, time.June, 9, 4, 51, 41, 251000000, time.UTC)),
		// 					LastModifiedBy: to.Ptr("UserId"),
		// 					LastModifiedByType: to.Ptr(armmanagednetworkfabric.CreatedByTypeUser),
		// 					LastModifiedAt: to.Ptr(time.Date(2023, time.June, 9, 4, 51, 41, 251000000, time.UTC)),
		// 				},
		// 			},
		// 		},
		// 		NextLink: to.Ptr("https://microsoft.com/aukskqxh"),
		// 	},
		// }
	}
}
