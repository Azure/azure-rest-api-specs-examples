package armmanagednetworkfabric_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/managednetworkfabric/armmanagednetworkfabric/v3"
)

// Generated from example definition: 2026-01-15-preview/Fabrics_Create_Managed.json
func ExampleFabricsClient_BeginCreate_fabricsCreateManagedMaximumSetGen() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armmanagednetworkfabric.NewClientFactory("1234ABCD-0A1B-1234-5678-123456ABCDEF", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewFabricsClient().BeginCreate(ctx, "example-rg", "example-managed-fabric", armmanagednetworkfabric.Fabric{
		Location: to.Ptr("eastus"),
		Tags: map[string]*string{
			"environment": to.Ptr("production"),
		},
		Properties: &armmanagednetworkfabric.FabricProperties{
			ManagementMode:          to.Ptr(armmanagednetworkfabric.ManagementModeManaged),
			ControllerType:          to.Ptr(armmanagednetworkfabric.ControllerTypeCiscoACI),
			OperationPolicy:         to.Ptr(armmanagednetworkfabric.OperationPolicyValidateOnly),
			ControllerEndpoint:      to.Ptr("https://apic.factory.local"),
			ControllerCredentialRef: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.KeyVault/vaults/fabric-kv/secrets/apic-creds"),
			EdgeConnectorID:         to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/edgeConnectors/example-edgeConnector"),
			InfrastructureNetworks: &armmanagednetworkfabric.InfrastructureNetworks{
				Management: &armmanagednetworkfabric.InfraNetwork{
					VlanID:        to.Ptr[int32](39),
					IPv4Subnet:    to.Ptr("10.2.0.0/24"),
					IPv4Gateway:   to.Ptr("10.2.0.1"),
					IPv4StartAddr: to.Ptr("10.2.0.20"),
					IPv4EndAddr:   to.Ptr("10.2.0.99"),
					Mtu:           to.Ptr[int32](9000),
				},
				Pxe: &armmanagednetworkfabric.InfraNetwork{
					VlanID:        to.Ptr[int32](40),
					IPv4Subnet:    to.Ptr("10.2.1.0/24"),
					IPv4Gateway:   to.Ptr("10.2.1.1"),
					IPv4StartAddr: to.Ptr("10.2.1.20"),
					IPv4EndAddr:   to.Ptr("10.2.1.99"),
					Mtu:           to.Ptr[int32](9000),
				},
				Bmc: &armmanagednetworkfabric.InfraNetwork{
					VlanID:        to.Ptr[int32](41),
					IPv4Subnet:    to.Ptr("10.2.2.0/24"),
					IPv4Gateway:   to.Ptr("10.2.2.1"),
					IPv4StartAddr: to.Ptr("10.2.2.11"),
					IPv4EndAddr:   to.Ptr("10.2.2.99"),
					Mtu:           to.Ptr[int32](1500),
				},
				Storage: &armmanagednetworkfabric.InfraNetwork{
					VlanID:        to.Ptr[int32](42),
					IPv4Subnet:    to.Ptr("10.2.3.0/24"),
					IPv4Gateway:   to.Ptr("10.2.3.1"),
					IPv4StartAddr: to.Ptr("10.2.3.20"),
					IPv4EndAddr:   to.Ptr("10.2.3.179"),
					Mtu:           to.Ptr[int32](9000),
				},
				StorageMgmt: &armmanagednetworkfabric.InfraNetworkOptionalIP{
					VlanID: to.Ptr[int32](37),
					Mtu:    to.Ptr[int32](9000),
				},
			},
			InfrastructureServices: &armmanagednetworkfabric.InfrastructureServices{
				PlatformProxy: &armmanagednetworkfabric.PlatformProxy{
					HTTPProxy:  to.Ptr("http://10.2.0.60:3128"),
					HTTPSProxy: to.Ptr("http://10.2.0.60:3128"),
					NoProxy: []*string{
						to.Ptr("10.2.0.0/24"),
						to.Ptr("10.2.1.0/24"),
						to.Ptr("10.2.2.0/24"),
						to.Ptr("10.2.3.0/24"),
						to.Ptr("localhost"),
						to.Ptr("169.254.169.254"),
						to.Ptr(".svc"),
					},
				},
				NtpServers: []*string{
					to.Ptr("10.2.0.100"),
				},
				DNSServers: []*string{
					to.Ptr("10.2.0.50"),
				},
			},
			RackCount: to.Ptr[int32](2),
			FabricSKU: to.Ptr("2-rack-ha"),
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
	// res = armmanagednetworkfabric.FabricsClientCreateResponse{
	// 	Fabric: armmanagednetworkfabric.Fabric{
	// 		ID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/fabrics/example-managed-fabric"),
	// 		Name: to.Ptr("example-managed-fabric"),
	// 		Type: to.Ptr("Microsoft.ManagedNetworkFabric/fabrics"),
	// 		Location: to.Ptr("eastus"),
	// 		Tags: map[string]*string{
	// 			"environment": to.Ptr("production"),
	// 		},
	// 		SystemData: &armmanagednetworkfabric.SystemData{
	// 			CreatedBy: to.Ptr("example@contoso.com"),
	// 			CreatedByType: to.Ptr(armmanagednetworkfabric.CreatedByTypeUser),
	// 			CreatedAt: to.Ptr(time.Date(2026, time.April, 15, 0, 0, 0, 0, time.UTC)),
	// 			LastModifiedBy: to.Ptr("example@contoso.com"),
	// 			LastModifiedByType: to.Ptr(armmanagednetworkfabric.CreatedByTypeUser),
	// 			LastModifiedAt: to.Ptr(time.Date(2026, time.April, 15, 0, 0, 0, 0, time.UTC)),
	// 		},
	// 		Properties: &armmanagednetworkfabric.FabricProperties{
	// 			ManagementMode: to.Ptr(armmanagednetworkfabric.ManagementModeManaged),
	// 			ControllerType: to.Ptr(armmanagednetworkfabric.ControllerTypeCiscoACI),
	// 			OperationPolicy: to.Ptr(armmanagednetworkfabric.OperationPolicyValidateOnly),
	// 			ControllerEndpoint: to.Ptr("https://apic.factory.local"),
	// 			ControllerCredentialRef: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.KeyVault/vaults/fabric-kv/secrets/apic-creds"),
	// 			EdgeConnectorID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/edgeConnectors/example-edgeConnector"),
	// 			InfrastructureNetworks: &armmanagednetworkfabric.InfrastructureNetworks{
	// 				Management: &armmanagednetworkfabric.InfraNetwork{
	// 					VlanID: to.Ptr[int32](39),
	// 					IPv4Subnet: to.Ptr("10.2.0.0/24"),
	// 					IPv4Gateway: to.Ptr("10.2.0.1"),
	// 					IPv4StartAddr: to.Ptr("10.2.0.20"),
	// 					IPv4EndAddr: to.Ptr("10.2.0.99"),
	// 					Mtu: to.Ptr[int32](9000),
	// 				},
	// 				Pxe: &armmanagednetworkfabric.InfraNetwork{
	// 					VlanID: to.Ptr[int32](40),
	// 					IPv4Subnet: to.Ptr("10.2.1.0/24"),
	// 					IPv4Gateway: to.Ptr("10.2.1.1"),
	// 					IPv4StartAddr: to.Ptr("10.2.1.20"),
	// 					IPv4EndAddr: to.Ptr("10.2.1.99"),
	// 					Mtu: to.Ptr[int32](9000),
	// 				},
	// 				Bmc: &armmanagednetworkfabric.InfraNetwork{
	// 					VlanID: to.Ptr[int32](41),
	// 					IPv4Subnet: to.Ptr("10.2.2.0/24"),
	// 					IPv4Gateway: to.Ptr("10.2.2.1"),
	// 					IPv4StartAddr: to.Ptr("10.2.2.11"),
	// 					IPv4EndAddr: to.Ptr("10.2.2.99"),
	// 					Mtu: to.Ptr[int32](1500),
	// 				},
	// 				Storage: &armmanagednetworkfabric.InfraNetwork{
	// 					VlanID: to.Ptr[int32](42),
	// 					IPv4Subnet: to.Ptr("10.2.3.0/24"),
	// 					IPv4Gateway: to.Ptr("10.2.3.1"),
	// 					IPv4StartAddr: to.Ptr("10.2.3.20"),
	// 					IPv4EndAddr: to.Ptr("10.2.3.179"),
	// 					Mtu: to.Ptr[int32](9000),
	// 				},
	// 				StorageMgmt: &armmanagednetworkfabric.InfraNetworkOptionalIP{
	// 					VlanID: to.Ptr[int32](37),
	// 					Mtu: to.Ptr[int32](9000),
	// 				},
	// 			},
	// 			InfrastructureServices: &armmanagednetworkfabric.InfrastructureServices{
	// 				PlatformProxy: &armmanagednetworkfabric.PlatformProxy{
	// 					HTTPProxy: to.Ptr("http://10.2.0.60:3128"),
	// 					HTTPSProxy: to.Ptr("http://10.2.0.60:3128"),
	// 					NoProxy: []*string{
	// 						to.Ptr("10.2.0.0/24"),
	// 						to.Ptr("10.2.1.0/24"),
	// 						to.Ptr("10.2.2.0/24"),
	// 						to.Ptr("10.2.3.0/24"),
	// 						to.Ptr("localhost"),
	// 						to.Ptr("169.254.169.254"),
	// 						to.Ptr(".svc"),
	// 					},
	// 				},
	// 				NtpServers: []*string{
	// 					to.Ptr("10.2.0.100"),
	// 				},
	// 				DNSServers: []*string{
	// 					to.Ptr("10.2.0.50"),
	// 				},
	// 			},
	// 			RackCount: to.Ptr[int32](2),
	// 			FabricSKU: to.Ptr("2-rack-ha"),
	// 			ProvisioningState: to.Ptr(armmanagednetworkfabric.ProvisioningStateSucceeded),
	// 		},
	// 	},
	// }
}
