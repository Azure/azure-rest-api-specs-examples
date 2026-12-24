package armnetwork_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/network/armnetwork/v13"
)

// Generated from example definition: 2026-07-01/VmssPublicIpListAllForvmssNetwork.json
func ExamplePublicIPAddressesClient_NewListVirtualMachineScaleSetPublicIPAddressesPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armnetwork.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewPublicIPAddressesClient().NewListVirtualMachineScaleSetPublicIPAddressesPager("vmss-tester", "vmss1", nil)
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
		// page = armnetwork.PublicIPAddressesClientListVirtualMachineScaleSetPublicIPAddressesResponse{
		// 	PublicIPAddressListResult: armnetwork.PublicIPAddressListResult{
		// 		Value: []*armnetwork.PublicIPAddress{
		// 			{
		// 				ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/vmss-tester/providers/Microsoft.Compute/virtualMachineScaleSets/vmss1/virtualMachines/1/networkInterfaces/nic1/ipConfigurations/ip1/publicIPAddresses/pub1"),
		// 				Name: to.Ptr("pub1"),
		// 				Properties: &armnetwork.PublicIPAddressPropertiesFormat{
		// 					PublicIPAllocationMethod: to.Ptr(armnetwork.IPAllocationMethodDynamic),
		// 					PublicIPAddressVersion: to.Ptr(armnetwork.IPVersionIPv4),
		// 					IPConfiguration: &armnetwork.IPConfiguration{
		// 						ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/vmss-tester/providers/Microsoft.Compute/virtualMachineScaleSets/vmss1/virtualMachines/1/networkInterfaces/nic1/ipConfigurations/ip1"),
		// 					},
		// 					DNSSettings: &armnetwork.PublicIPAddressDNSSettings{
		// 						DomainNameLabel: to.Ptr("vm1.testvmssacc"),
		// 						Fqdn: to.Ptr("vm1.testvmssacc.southeastasia.cloudapp.azure.com"),
		// 					},
		// 					IPAddress: to.Ptr("13.67.119.72"),
		// 					IdleTimeoutInMinutes: to.Ptr[int32](10),
		// 					ProvisioningState: to.Ptr(armnetwork.ProvisioningStateSucceeded),
		// 				},
		// 			},
		// 			{
		// 				ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/vmss-tester/providers/Microsoft.Compute/virtualMachineScaleSets/vmss1/virtualMachines/3/networkInterfaces/nic1/ipConfigurations/ip1/publicIPAddresses/pub1"),
		// 				Name: to.Ptr("pub1"),
		// 				Properties: &armnetwork.PublicIPAddressPropertiesFormat{
		// 					PublicIPAllocationMethod: to.Ptr(armnetwork.IPAllocationMethodDynamic),
		// 					PublicIPAddressVersion: to.Ptr(armnetwork.IPVersionIPv4),
		// 					IPConfiguration: &armnetwork.IPConfiguration{
		// 						ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/vmss-tester/providers/Microsoft.Compute/virtualMachineScaleSets/vmss1/virtualMachines/3/networkInterfaces/nic1/ipConfigurations/ip1"),
		// 					},
		// 					DNSSettings: &armnetwork.PublicIPAddressDNSSettings{
		// 						DomainNameLabel: to.Ptr("vm3.testvmssacc"),
		// 						Fqdn: to.Ptr("vm3.testvmssacc.southeastasia.cloudapp.azure.com"),
		// 					},
		// 					IPAddress: to.Ptr("13.67.118.216"),
		// 					IdleTimeoutInMinutes: to.Ptr[int32](10),
		// 					ProvisioningState: to.Ptr(armnetwork.ProvisioningStateSucceeded),
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
