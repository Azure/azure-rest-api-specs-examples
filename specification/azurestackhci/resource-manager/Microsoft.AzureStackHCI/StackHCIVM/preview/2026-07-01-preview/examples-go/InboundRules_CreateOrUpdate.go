package armazurestackhcivm_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/azurestackhci/armazurestackhcivm"
)

// Generated from example definition: 2026-07-01-preview/InboundRules_CreateOrUpdate.json
func ExampleInboundRulesClient_BeginCreateOrUpdate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armazurestackhcivm.NewClientFactory("fd3c3665-1729-4b7b-9a38-238e83b0f98b", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewInboundRulesClient().BeginCreateOrUpdate(ctx, "test-rg", "test-nat-gw", "sample-inbound-rule", armazurestackhcivm.InboundRule{
		ExtendedLocation: &armazurestackhcivm.ExtendedLocation{
			Name: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/dogfoodarc/providers/Microsoft.ExtendedLocation/customLocations/dogfood-location"),
			Type: to.Ptr(armazurestackhcivm.ExtendedLocationTypesCustomLocation),
		},
		Properties: &armazurestackhcivm.InboundRuleProperties{
			Protocol:     to.Ptr(armazurestackhcivm.InboundNATRuleProtocolTCP),
			FrontendPort: to.Ptr[int32](3389),
			BackendPort:  to.Ptr[int32](3389),
			BackendIPConfiguration: &armazurestackhcivm.IPConfigurationArmReference{
				ResourceID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/test-rg/providers/Microsoft.AzureStackHCI/networkInterfaces/test-nic/ipConfigurations/ipconfig1"),
			},
			PublicIPAddress: &armazurestackhcivm.PublicIPAddressArmReference{
				ResourceID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/test-rg/providers/Microsoft.AzureStackHCI/publicIPAddresses/test-public-ip"),
			},
		},
	}, nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	res, err := poller.PollUntilDone(ctx, nil)
	if err != nil {
		log.Fatalf("failed to poll the result: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armazurestackhcivm.InboundRulesClientCreateOrUpdateResponse{
	// 	InboundRule: armazurestackhcivm.InboundRule{
	// 		Name: to.Ptr("sample-inbound-rule"),
	// 		Type: to.Ptr("Microsoft.AzureStackHCI/natGateways/inboundRules"),
	// 		ID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/test-rg/providers/Microsoft.AzureStackHCI/natGateways/test-nat-gw/inboundRules/sample-inbound-rule"),
	// 		ExtendedLocation: &armazurestackhcivm.ExtendedLocation{
	// 			Name: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/dogfoodarc/providers/Microsoft.ExtendedLocation/customLocations/dogfood-location"),
	// 			Type: to.Ptr(armazurestackhcivm.ExtendedLocationTypesCustomLocation),
	// 		},
	// 		Properties: &armazurestackhcivm.InboundRuleProperties{
	// 			Protocol: to.Ptr(armazurestackhcivm.InboundNATRuleProtocolTCP),
	// 			FrontendPort: to.Ptr[int32](3389),
	// 			BackendPort: to.Ptr[int32](3389),
	// 			BackendIPConfiguration: &armazurestackhcivm.IPConfigurationArmReference{
	// 				ResourceID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/test-rg/providers/Microsoft.AzureStackHCI/networkInterfaces/test-nic/ipConfigurations/ipconfig1"),
	// 			},
	// 			PublicIPAddress: &armazurestackhcivm.PublicIPAddressArmReference{
	// 				ResourceID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/test-rg/providers/Microsoft.AzureStackHCI/publicIPAddresses/test-public-ip"),
	// 			},
	// 			ProvisioningState: to.Ptr(armazurestackhcivm.ProvisioningStateEnumSucceeded),
	// 			Status: &armazurestackhcivm.InboundRuleStatus{
	// 				ProvisioningStatus: &armazurestackhcivm.InboundRuleStatusProvisioningStatus{
	// 					OperationID: to.Ptr("12345678-1234-1234-1234-123456789012"),
	// 					Status: to.Ptr(armazurestackhcivm.StatusSucceeded),
	// 				},
	// 			},
	// 		},
	// 	},
	// }
}
