package armnetwork_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/network/armnetwork/v13"
)

// Generated from example definition: 2026-07-01/VmssNetworkInterfaceListForvmssNetwork.json
func ExampleInterfacesClient_NewListVirtualMachineScaleSetNetworkInterfacesPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armnetwork.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewInterfacesClient().NewListVirtualMachineScaleSetNetworkInterfacesPager("rg1", "vmss1", nil)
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
		// page = armnetwork.InterfacesClientListVirtualMachineScaleSetNetworkInterfacesResponse{
		// 	InterfaceListResult: armnetwork.InterfaceListResult{
		// 		Value: []*armnetwork.Interface{
		// 			{
		// 				Name: to.Ptr("nic1"),
		// 				ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Compute/virtualMachineScaleSets/vmss1/virtualMachines/0/networkInterfaces/nic1"),
		// 				Properties: &armnetwork.InterfacePropertiesFormat{
		// 					ProvisioningState: to.Ptr(armnetwork.ProvisioningStateSucceeded),
		// 					IPConfigurations: []*armnetwork.InterfaceIPConfiguration{
		// 						{
		// 							Name: to.Ptr("ip1"),
		// 							ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Compute/virtualMachineScaleSets/vmss1/virtualMachines/0/networkInterfaces/nic1/ipConfigurations/ip1"),
		// 							Properties: &armnetwork.InterfaceIPConfigurationPropertiesFormat{
		// 								ProvisioningState: to.Ptr(armnetwork.ProvisioningStateSucceeded),
		// 								PrivateIPAddress: to.Ptr("10.0.0.4"),
		// 								PrivateIPAllocationMethod: to.Ptr(armnetwork.IPAllocationMethodDynamic),
		// 								PublicIPAddress: &armnetwork.PublicIPAddress{
		// 									ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Compute/virtualMachineScaleSets/vmss1/virtualMachines/0/networkInterfaces/nic1/ipConfigurations/ip1/publicIPAddresses/pub1"),
		// 								},
		// 								Subnet: &armnetwork.Subnet{
		// 									ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/virtualNetworks/vnet1/subnets/subnet1"),
		// 								},
		// 								Primary: to.Ptr(true),
		// 								PrivateIPAddressVersion: to.Ptr(armnetwork.IPVersionIPv4),
		// 								LoadBalancerBackendAddressPools: []*armnetwork.BackendAddressPool{
		// 									{
		// 										ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/loadBalancers/lb1/backendAddressPools/addressPool1"),
		// 									},
		// 								},
		// 								LoadBalancerInboundNatRules: []*armnetwork.InboundNatRule{
		// 									{
		// 										ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/loadBalancers/lb1/inboundNatRules/natPool1.0"),
		// 									},
		// 								},
		// 							},
		// 						},
		// 					},
		// 					DNSSettings: &armnetwork.InterfaceDNSSettings{
		// 						DNSServers: []*string{
		// 						},
		// 						AppliedDNSServers: []*string{
		// 						},
		// 						InternalDomainNameSuffix: to.Ptr("ruw4wz3grewudjsyzrxj44pxod.cdmx.internal.cloudapp.net"),
		// 					},
		// 					MacAddress: to.Ptr("00-00-00-00-00-00"),
		// 					EnableAcceleratedNetworking: to.Ptr(false),
		// 					EnableIPForwarding: to.Ptr(false),
		// 					NetworkSecurityGroup: &armnetwork.SecurityGroup{
		// 						ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/networkSecurityGroups/nsg1"),
		// 					},
		// 					Primary: to.Ptr(true),
		// 					VirtualMachine: &armnetwork.SubResource{
		// 						ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Compute/virtualMachineScaleSets/vmss1/virtualMachines/0"),
		// 					},
		// 				},
		// 			},
		// 			{
		// 				Name: to.Ptr("nic1"),
		// 				ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Compute/virtualMachineScaleSets/vmss1/virtualMachines/1/networkInterfaces/nic1"),
		// 				Properties: &armnetwork.InterfacePropertiesFormat{
		// 					ProvisioningState: to.Ptr(armnetwork.ProvisioningStateSucceeded),
		// 					IPConfigurations: []*armnetwork.InterfaceIPConfiguration{
		// 						{
		// 							Name: to.Ptr("ip1"),
		// 							ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Compute/virtualMachineScaleSets/vmss1/virtualMachines/1/networkInterfaces/nic1/ipConfigurations/ip1"),
		// 							Properties: &armnetwork.InterfaceIPConfigurationPropertiesFormat{
		// 								ProvisioningState: to.Ptr(armnetwork.ProvisioningStateSucceeded),
		// 								PrivateIPAddress: to.Ptr("10.0.0.5"),
		// 								PrivateIPAllocationMethod: to.Ptr(armnetwork.IPAllocationMethodDynamic),
		// 								PublicIPAddress: &armnetwork.PublicIPAddress{
		// 									ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Compute/virtualMachineScaleSets/vmss1/virtualMachines/1/networkInterfaces/nic1/ipConfigurations/ip1/publicIPAddresses/pub1"),
		// 								},
		// 								Subnet: &armnetwork.Subnet{
		// 									ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/virtualNetworks/vnet1/subnets/subnet1"),
		// 								},
		// 								Primary: to.Ptr(true),
		// 								PrivateIPAddressVersion: to.Ptr(armnetwork.IPVersionIPv4),
		// 								LoadBalancerBackendAddressPools: []*armnetwork.BackendAddressPool{
		// 									{
		// 										ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/loadBalancers/lb1/backendAddressPools/addressPool1"),
		// 									},
		// 								},
		// 								LoadBalancerInboundNatRules: []*armnetwork.InboundNatRule{
		// 									{
		// 										ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/loadBalancers/lb1/inboundNatRules/natPool1.1"),
		// 									},
		// 								},
		// 							},
		// 						},
		// 					},
		// 					DNSSettings: &armnetwork.InterfaceDNSSettings{
		// 						DNSServers: []*string{
		// 						},
		// 						AppliedDNSServers: []*string{
		// 						},
		// 						InternalDomainNameSuffix: to.Ptr("ruw4wz3grewudjsyzrxj44pxod.cdmx.internal.cloudapp.net"),
		// 					},
		// 					MacAddress: to.Ptr("00-00-00-00-00-00"),
		// 					EnableAcceleratedNetworking: to.Ptr(false),
		// 					EnableIPForwarding: to.Ptr(false),
		// 					NetworkSecurityGroup: &armnetwork.SecurityGroup{
		// 						ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/networkSecurityGroups/nsg1"),
		// 					},
		// 					Primary: to.Ptr(true),
		// 					VirtualMachine: &armnetwork.SubResource{
		// 						ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Compute/virtualMachineScaleSets/vmss1/virtualMachines/1"),
		// 					},
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
