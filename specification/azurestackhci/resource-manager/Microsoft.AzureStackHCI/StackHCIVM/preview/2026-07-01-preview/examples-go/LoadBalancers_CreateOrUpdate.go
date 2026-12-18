package armazurestackhcivm_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/azurestackhci/armazurestackhcivm"
)

// Generated from example definition: 2026-07-01-preview/LoadBalancers_CreateOrUpdate.json
func ExampleLoadBalancersClient_BeginCreateOrUpdate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armazurestackhcivm.NewClientFactory("fd3c3665-1729-4b7b-9a38-238e83b0f98b", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewLoadBalancersClient().BeginCreateOrUpdate(ctx, "test-rg", "test-lb", armazurestackhcivm.LoadBalancer{
		ExtendedLocation: &armazurestackhcivm.ExtendedLocation{
			Name: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/dogfoodarc/providers/Microsoft.ExtendedLocation/customLocations/dogfood-location"),
			Type: to.Ptr(armazurestackhcivm.ExtendedLocationTypesCustomLocation),
		},
		Properties: &armazurestackhcivm.LoadBalancerProperties{
			FrontendIPConfigurations: []*armazurestackhcivm.FrontendIPConfiguration{
				{
					Name: to.Ptr("web-frontend"),
					Properties: &armazurestackhcivm.FrontendIPConfigurationProperties{
						PublicIPAddress: &armazurestackhcivm.PublicIPAddressArmReference{
							ResourceID: to.Ptr("/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/azure-local-rg/providers/Microsoft.AzureStackHCI/publicIPs/webPublicIP"),
						},
					},
				},
			},
			BackendAddressPools: []*armazurestackhcivm.BackendAddressPool{
				{
					Name: to.Ptr("web-backend"),
					Properties: &armazurestackhcivm.BackendAddressPoolProperties{
						VirtualNetwork: &armazurestackhcivm.VirtualNetworkArmReference{
							ResourceID: to.Ptr("/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/azure-local-rg/providers/Microsoft.AzureStackHCI/virtualNetworks/webVNet"),
						},
						LoadBalancerBackendAddresses: []*armazurestackhcivm.LoadBalancerBackendAddress{
							{
								Name: to.Ptr("web-server-1"),
								Properties: &armazurestackhcivm.LoadBalancerBackendAddressProperties{
									NetworkInterfaceIPConfiguration: &armazurestackhcivm.IPConfigurationArmReference{
										ResourceID: to.Ptr("/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/azure-local-rg/providers/Microsoft.AzureStackHCI/networkInterfaces/web-server-1-nic/ipConfigurations/primary"),
									},
									AdminState: to.Ptr(armazurestackhcivm.LoadBalancerBackendAddressAdminStateUp),
								},
							},
							{
								Name: to.Ptr("web-server-2"),
								Properties: &armazurestackhcivm.LoadBalancerBackendAddressProperties{
									NetworkInterfaceIPConfiguration: &armazurestackhcivm.IPConfigurationArmReference{
										ResourceID: to.Ptr("/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/azure-local-rg/providers/Microsoft.AzureStackHCI/networkInterfaces/web-server-2-nic/ipConfigurations/primary"),
									},
									AdminState: to.Ptr(armazurestackhcivm.LoadBalancerBackendAddressAdminStateUp),
								},
							},
						},
					},
				},
			},
			Probes: []*armazurestackhcivm.Probe{
				{
					Name: to.Ptr("http-probe"),
					Properties: &armazurestackhcivm.ProbeProperties{
						Protocol:          to.Ptr(armazurestackhcivm.LoadBalancerProbeProtocolHTTP),
						Port:              to.Ptr[int32](80),
						RequestPath:       to.Ptr("/health"),
						IntervalInSeconds: to.Ptr[int32](15),
						NumberOfProbes:    to.Ptr[int32](2),
					},
				},
			},
			LoadBalancingRules: []*armazurestackhcivm.LoadBalancerRule{
				{
					Name: to.Ptr("http-rule"),
					Properties: &armazurestackhcivm.LoadBalancerRuleProperties{
						FrontendIPConfiguration: &armazurestackhcivm.LoadBalancerFrontendIPConfigurationReference{
							Name: to.Ptr("web-frontend"),
						},
						BackendAddressPool: &armazurestackhcivm.LoadBalancerBackendAddressPoolReference{
							Name: to.Ptr("web-backend"),
						},
						Probe: &armazurestackhcivm.LoadBalancerProbeReference{
							Name: to.Ptr("http-probe"),
						},
						Protocol:             to.Ptr(armazurestackhcivm.LoadBalancerRuleTransportProtocolTCP),
						FrontendPort:         to.Ptr[int32](80),
						BackendPort:          to.Ptr[int32](80),
						LoadDistribution:     to.Ptr(armazurestackhcivm.LoadBalancerRuleSessionPersistenceTypeDefault),
						IdleTimeoutInMinutes: to.Ptr[int32](4),
					},
				},
				{
					Name: to.Ptr("https-rule"),
					Properties: &armazurestackhcivm.LoadBalancerRuleProperties{
						FrontendIPConfiguration: &armazurestackhcivm.LoadBalancerFrontendIPConfigurationReference{
							Name: to.Ptr("web-frontend"),
						},
						BackendAddressPool: &armazurestackhcivm.LoadBalancerBackendAddressPoolReference{
							Name: to.Ptr("web-backend"),
						},
						Protocol:             to.Ptr(armazurestackhcivm.LoadBalancerRuleTransportProtocolTCP),
						FrontendPort:         to.Ptr[int32](443),
						BackendPort:          to.Ptr[int32](443),
						LoadDistribution:     to.Ptr(armazurestackhcivm.LoadBalancerRuleSessionPersistenceTypeDefault),
						IdleTimeoutInMinutes: to.Ptr[int32](4),
					},
				},
			},
		},
		Location: to.Ptr("West US2"),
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
	// res = armazurestackhcivm.LoadBalancersClientCreateOrUpdateResponse{
	// 	LoadBalancer: armazurestackhcivm.LoadBalancer{
	// 		Name: to.Ptr("test-lb"),
	// 		Type: to.Ptr("Microsoft.AzureStackHCI/loadBalancers"),
	// 		ExtendedLocation: &armazurestackhcivm.ExtendedLocation{
	// 			Name: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/dogfoodarc/providers/Microsoft.ExtendedLocation/customLocations/dogfood-location"),
	// 			Type: to.Ptr(armazurestackhcivm.ExtendedLocationTypesCustomLocation),
	// 		},
	// 		ID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/dogfoodarc/providers/Microsoft.AzureStackHCI/loadBalancers/test-lb"),
	// 		Location: to.Ptr("West US2"),
	// 		Properties: &armazurestackhcivm.LoadBalancerProperties{
	// 			FrontendIPConfigurations: []*armazurestackhcivm.FrontendIPConfiguration{
	// 				{
	// 					Name: to.Ptr("web-frontend"),
	// 					Properties: &armazurestackhcivm.FrontendIPConfigurationProperties{
	// 						PublicIPAddress: &armazurestackhcivm.PublicIPAddressArmReference{
	// 							ResourceID: to.Ptr("/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/azure-local-rg/providers/Microsoft.AzureStackHCI/publicIPs/webPublicIP"),
	// 						},
	// 					},
	// 				},
	// 			},
	// 			BackendAddressPools: []*armazurestackhcivm.BackendAddressPool{
	// 				{
	// 					Name: to.Ptr("web-backend"),
	// 					Properties: &armazurestackhcivm.BackendAddressPoolProperties{
	// 						VirtualNetwork: &armazurestackhcivm.VirtualNetworkArmReference{
	// 							ResourceID: to.Ptr("/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/azure-local-rg/providers/Microsoft.AzureStackHCI/virtualNetworks/webVNet"),
	// 						},
	// 						LoadBalancerBackendAddresses: []*armazurestackhcivm.LoadBalancerBackendAddress{
	// 							{
	// 								Name: to.Ptr("web-server-1"),
	// 								Properties: &armazurestackhcivm.LoadBalancerBackendAddressProperties{
	// 									NetworkInterfaceIPConfiguration: &armazurestackhcivm.IPConfigurationArmReference{
	// 										ResourceID: to.Ptr("/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/azure-local-rg/providers/Microsoft.AzureStackHCI/networkInterfaces/web-server-1-nic/ipConfigurations/primary"),
	// 									},
	// 									AdminState: to.Ptr(armazurestackhcivm.LoadBalancerBackendAddressAdminStateUp),
	// 								},
	// 							},
	// 							{
	// 								Name: to.Ptr("web-server-2"),
	// 								Properties: &armazurestackhcivm.LoadBalancerBackendAddressProperties{
	// 									NetworkInterfaceIPConfiguration: &armazurestackhcivm.IPConfigurationArmReference{
	// 										ResourceID: to.Ptr("/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/azure-local-rg/providers/Microsoft.AzureStackHCI/networkInterfaces/web-server-2-nic/ipConfigurations/primary"),
	// 									},
	// 									AdminState: to.Ptr(armazurestackhcivm.LoadBalancerBackendAddressAdminStateUp),
	// 								},
	// 							},
	// 						},
	// 					},
	// 				},
	// 			},
	// 			Probes: []*armazurestackhcivm.Probe{
	// 				{
	// 					Name: to.Ptr("http-probe"),
	// 					Properties: &armazurestackhcivm.ProbeProperties{
	// 						Protocol: to.Ptr(armazurestackhcivm.LoadBalancerProbeProtocolHTTP),
	// 						Port: to.Ptr[int32](80),
	// 						RequestPath: to.Ptr("/health"),
	// 						IntervalInSeconds: to.Ptr[int32](15),
	// 						NumberOfProbes: to.Ptr[int32](2),
	// 					},
	// 				},
	// 			},
	// 			LoadBalancingRules: []*armazurestackhcivm.LoadBalancerRule{
	// 				{
	// 					Name: to.Ptr("http-rule"),
	// 					Properties: &armazurestackhcivm.LoadBalancerRuleProperties{
	// 						FrontendIPConfiguration: &armazurestackhcivm.LoadBalancerFrontendIPConfigurationReference{
	// 							Name: to.Ptr("web-frontend"),
	// 						},
	// 						BackendAddressPool: &armazurestackhcivm.LoadBalancerBackendAddressPoolReference{
	// 							Name: to.Ptr("web-backend"),
	// 						},
	// 						Probe: &armazurestackhcivm.LoadBalancerProbeReference{
	// 							Name: to.Ptr("http-probe"),
	// 						},
	// 						Protocol: to.Ptr(armazurestackhcivm.LoadBalancerRuleTransportProtocolTCP),
	// 						FrontendPort: to.Ptr[int32](80),
	// 						BackendPort: to.Ptr[int32](80),
	// 						LoadDistribution: to.Ptr(armazurestackhcivm.LoadBalancerRuleSessionPersistenceTypeDefault),
	// 						IdleTimeoutInMinutes: to.Ptr[int32](4),
	// 					},
	// 				},
	// 				{
	// 					Name: to.Ptr("https-rule"),
	// 					Properties: &armazurestackhcivm.LoadBalancerRuleProperties{
	// 						FrontendIPConfiguration: &armazurestackhcivm.LoadBalancerFrontendIPConfigurationReference{
	// 							Name: to.Ptr("web-frontend"),
	// 						},
	// 						BackendAddressPool: &armazurestackhcivm.LoadBalancerBackendAddressPoolReference{
	// 							Name: to.Ptr("web-backend"),
	// 						},
	// 						Protocol: to.Ptr(armazurestackhcivm.LoadBalancerRuleTransportProtocolTCP),
	// 						FrontendPort: to.Ptr[int32](443),
	// 						BackendPort: to.Ptr[int32](443),
	// 						LoadDistribution: to.Ptr(armazurestackhcivm.LoadBalancerRuleSessionPersistenceTypeDefault),
	// 						IdleTimeoutInMinutes: to.Ptr[int32](4),
	// 					},
	// 				},
	// 			},
	// 			ProvisioningState: to.Ptr(armazurestackhcivm.ProvisioningStateEnumAccepted),
	// 		},
	// 	},
	// }
}
