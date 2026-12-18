package armazurestackhcivm_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/azurestackhci/armazurestackhcivm"
)

// Generated from example definition: 2026-07-01-preview/InboundRules_ListByNatGateway.json
func ExampleInboundRulesClient_NewListByNatGatewayPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armazurestackhcivm.NewClientFactory("fd3c3665-1729-4b7b-9a38-238e83b0f98b", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewInboundRulesClient().NewListByNatGatewayPager("test-rg", "test-nat-gw", nil)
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
		// page = armazurestackhcivm.InboundRulesClientListByNatGatewayResponse{
		// 	InboundRuleListResult: armazurestackhcivm.InboundRuleListResult{
		// 		Value: []*armazurestackhcivm.InboundRule{
		// 			{
		// 				Name: to.Ptr("rdp-inbound-rule"),
		// 				Type: to.Ptr("Microsoft.AzureStackHCI/natGateways/inboundRules"),
		// 				ID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/test-rg/providers/Microsoft.AzureStackHCI/natGateways/test-nat-gw/inboundRules/rdp-inbound-rule"),
		// 				ExtendedLocation: &armazurestackhcivm.ExtendedLocation{
		// 					Name: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/dogfoodarc/providers/Microsoft.ExtendedLocation/customLocations/dogfood-location"),
		// 					Type: to.Ptr(armazurestackhcivm.ExtendedLocationTypesCustomLocation),
		// 				},
		// 				Properties: &armazurestackhcivm.InboundRuleProperties{
		// 					Protocol: to.Ptr(armazurestackhcivm.InboundNATRuleProtocolTCP),
		// 					FrontendPort: to.Ptr[int32](3389),
		// 					BackendPort: to.Ptr[int32](3389),
		// 					BackendIPConfiguration: &armazurestackhcivm.IPConfigurationArmReference{
		// 						ResourceID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/test-rg/providers/Microsoft.AzureStackHCI/networkInterfaces/test-nic/ipConfigurations/ipconfig1"),
		// 					},
		// 					PublicIPAddress: &armazurestackhcivm.PublicIPAddressArmReference{
		// 						ResourceID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/test-rg/providers/Microsoft.AzureStackHCI/publicIPAddresses/test-public-ip"),
		// 					},
		// 					ProvisioningState: to.Ptr(armazurestackhcivm.ProvisioningStateEnumSucceeded),
		// 					Status: &armazurestackhcivm.InboundRuleStatus{
		// 						ProvisioningStatus: &armazurestackhcivm.InboundRuleStatusProvisioningStatus{
		// 							OperationID: to.Ptr("12345678-1234-1234-1234-123456789012"),
		// 							Status: to.Ptr(armazurestackhcivm.StatusSucceeded),
		// 						},
		// 					},
		// 				},
		// 			},
		// 			{
		// 				Name: to.Ptr("ssh-inbound-rule"),
		// 				Type: to.Ptr("Microsoft.AzureStackHCI/natGateways/inboundRules"),
		// 				ID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/test-rg/providers/Microsoft.AzureStackHCI/natGateways/test-nat-gw/inboundRules/ssh-inbound-rule"),
		// 				ExtendedLocation: &armazurestackhcivm.ExtendedLocation{
		// 					Name: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/dogfoodarc/providers/Microsoft.ExtendedLocation/customLocations/dogfood-location"),
		// 					Type: to.Ptr(armazurestackhcivm.ExtendedLocationTypesCustomLocation),
		// 				},
		// 				Properties: &armazurestackhcivm.InboundRuleProperties{
		// 					Protocol: to.Ptr(armazurestackhcivm.InboundNATRuleProtocolTCP),
		// 					FrontendPort: to.Ptr[int32](22),
		// 					BackendPort: to.Ptr[int32](22),
		// 					BackendIPConfiguration: &armazurestackhcivm.IPConfigurationArmReference{
		// 						ResourceID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/test-rg/providers/Microsoft.AzureStackHCI/networkInterfaces/test-nic-2/ipConfigurations/ipconfig1"),
		// 					},
		// 					PublicIPAddress: &armazurestackhcivm.PublicIPAddressArmReference{
		// 						ResourceID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/test-rg/providers/Microsoft.AzureStackHCI/publicIPAddresses/test-public-ip"),
		// 					},
		// 					ProvisioningState: to.Ptr(armazurestackhcivm.ProvisioningStateEnumSucceeded),
		// 					Status: &armazurestackhcivm.InboundRuleStatus{
		// 						ProvisioningStatus: &armazurestackhcivm.InboundRuleStatusProvisioningStatus{
		// 							OperationID: to.Ptr("87654321-4321-4321-4321-210987654321"),
		// 							Status: to.Ptr(armazurestackhcivm.StatusSucceeded),
		// 						},
		// 					},
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
