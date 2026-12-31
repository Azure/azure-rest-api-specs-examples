package armcontainerservice_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/containerservice/armcontainerservice/v10"
)

// Generated from example definition: 2026-10-02-preview/AgentPoolsCreate_PerNICDualStackPublicIP.json
func ExampleAgentPoolsClient_BeginCreateOrUpdate_createAgentPoolWithSecondaryNICIPv4AndIPv6PublicIPsInAnExistingDualStackCluster() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armcontainerservice.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewAgentPoolsClient().BeginCreateOrUpdate(ctx, "rg1", "dualstackcluster", "agentpool1", armcontainerservice.AgentPool{
		Properties: &armcontainerservice.ManagedClusterAgentPoolProfileProperties{
			Count:  to.Ptr[int32](1),
			OSType: to.Ptr(armcontainerservice.OSTypeLinux),
			VMSize: to.Ptr("Standard_D8s_v3"),
			NetworkProfile: &armcontainerservice.AgentPoolNetworkProfile{
				SecondaryNetworkInterfaces: []*armcontainerservice.AgentPoolNetworkInterface{
					{
						Type:         to.Ptr(armcontainerservice.AgentPoolNetworkInterfaceTypeStandard),
						VnetSubnetID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/virtualNetworks/myVNet/subnets/secondary-dual-stack-subnet"),
						PublicIPAddressConfigurations: []*armcontainerservice.AgentPoolNICPublicIPAddressConfiguration{
							{
								PublicIPAddressVersion: to.Ptr(armcontainerservice.AgentPoolNICPublicIPAddressVersionIPv4),
								PublicIPPrefixID:       to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/publicIPPrefixes/myPrefixIPv4"),
							},
							{
								PublicIPAddressVersion: to.Ptr(armcontainerservice.AgentPoolNICPublicIPAddressVersionIPv6),
								PublicIPPrefixID:       to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/publicIPPrefixes/myPrefixIPv6"),
							},
						},
					},
				},
			},
			Type: to.Ptr(armcontainerservice.AgentPoolTypeVirtualMachineScaleSets),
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
	// res = armcontainerservice.AgentPoolsClientCreateOrUpdateResponse{
	// 	AgentPool: armcontainerservice.AgentPool{
	// 		Name: to.Ptr("agentpool1"),
	// 		Type: to.Ptr("Microsoft.ContainerService/managedClusters/agentPools"),
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.ContainerService/managedClusters/dualstackcluster/agentPools/agentpool1"),
	// 		Properties: &armcontainerservice.ManagedClusterAgentPoolProfileProperties{
	// 			Count: to.Ptr[int32](1),
	// 			OSType: to.Ptr(armcontainerservice.OSTypeLinux),
	// 			ProvisioningState: to.Ptr("Succeeded"),
	// 			VMSize: to.Ptr("Standard_D8s_v3"),
	// 			NetworkProfile: &armcontainerservice.AgentPoolNetworkProfile{
	// 				SecondaryNetworkInterfaces: []*armcontainerservice.AgentPoolNetworkInterface{
	// 					{
	// 						Type: to.Ptr(armcontainerservice.AgentPoolNetworkInterfaceTypeStandard),
	// 						VnetSubnetID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/virtualNetworks/myVNet/subnets/secondary-dual-stack-subnet"),
	// 						PublicIPAddressConfigurations: []*armcontainerservice.AgentPoolNICPublicIPAddressConfiguration{
	// 							{
	// 								PublicIPAddressVersion: to.Ptr(armcontainerservice.AgentPoolNICPublicIPAddressVersionIPv4),
	// 								PublicIPPrefixID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/publicIPPrefixes/myPrefixIPv4"),
	// 							},
	// 							{
	// 								PublicIPAddressVersion: to.Ptr(armcontainerservice.AgentPoolNICPublicIPAddressVersionIPv6),
	// 								PublicIPPrefixID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/publicIPPrefixes/myPrefixIPv6"),
	// 							},
	// 						},
	// 					},
	// 				},
	// 			},
	// 			Type: to.Ptr(armcontainerservice.AgentPoolTypeVirtualMachineScaleSets),
	// 		},
	// 	},
	// }
}
