package armcontainerservice_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/containerservice/armcontainerservice/v10"
)

// Generated from example definition: 2026-10-02-preview/AgentPoolsCreate_CustomNodeConfig.json
func ExampleAgentPoolsClient_BeginCreateOrUpdate_createAgentPoolWithKubeletConfigAndLinuxOSConfig() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armcontainerservice.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewAgentPoolsClient().BeginCreateOrUpdate(ctx, "rg1", "clustername1", "agentpool1", armcontainerservice.AgentPool{
		Properties: &armcontainerservice.ManagedClusterAgentPoolProfileProperties{
			Count: to.Ptr[int32](3),
			KubeletConfig: &armcontainerservice.KubeletConfig{
				AllowedUnsafeSysctls: []*string{
					to.Ptr("kernel.msg*"),
					to.Ptr("net.core.somaxconn"),
				},
				CPUCfsQuota:                        to.Ptr(true),
				CPUCfsQuotaPeriod:                  to.Ptr("200ms"),
				CPUManagerPolicy:                   to.Ptr("static"),
				EvictionMaxPodGracePeriodInSeconds: to.Ptr[int32](60),
				FailSwapOn:                         to.Ptr(false),
				HardEvictionThreshold: &armcontainerservice.HardEvictionThreshold{
					MemoryAvailable:  to.Ptr("500Mi"),
					NodeFsAvailable:  to.Ptr("15%"),
					NodeFsInodesFree: to.Ptr("10%"),
				},
				ImageGcHighThreshold: to.Ptr[int32](90),
				ImageGcLowThreshold:  to.Ptr[int32](70),
				KubeReserved: &armcontainerservice.KubeReserved{
					CPUMillicores: to.Ptr[int32](200),
					MemoryMB:      to.Ptr[int32](1024),
				},
				SoftEvictionGracePeriod: &armcontainerservice.SoftEvictionGracePeriod{
					MemoryAvailable:  to.Ptr("1m30s"),
					NodeFsAvailable:  to.Ptr("2m"),
					NodeFsInodesFree: to.Ptr("2m"),
				},
				SoftEvictionThreshold: &armcontainerservice.SoftEvictionThreshold{
					MemoryAvailable:  to.Ptr("750Mi"),
					NodeFsAvailable:  to.Ptr("20%"),
					NodeFsInodesFree: to.Ptr("15%"),
				},
				TopologyManagerPolicy: to.Ptr("best-effort"),
			},
			LinuxOSConfig: &armcontainerservice.LinuxOSConfig{
				SwapFileSizeMB: to.Ptr[int32](1500),
				Sysctls: &armcontainerservice.SysctlConfig{
					KernelThreadsMax:        to.Ptr[int32](99999),
					NetCoreWmemDefault:      to.Ptr[int32](12345),
					NetIPv4IPLocalPortRange: to.Ptr("20000 60000"),
					NetIPv4TCPTwReuse:       to.Ptr(true),
				},
				TransparentHugePageDefrag:  to.Ptr("madvise"),
				TransparentHugePageEnabled: to.Ptr("always"),
			},
			OrchestratorVersion: to.Ptr(""),
			OSType:              to.Ptr(armcontainerservice.OSTypeLinux),
			VMSize:              to.Ptr("Standard_DS2_v2"),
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
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.ContainerService/managedClusters/clustername1/agentPools/agentpool1"),
	// 		Properties: &armcontainerservice.ManagedClusterAgentPoolProfileProperties{
	// 			Count: to.Ptr[int32](3),
	// 			CurrentOrchestratorVersion: to.Ptr("1.17.8"),
	// 			KubeletConfig: &armcontainerservice.KubeletConfig{
	// 				AllowedUnsafeSysctls: []*string{
	// 					to.Ptr("kernel.msg*"),
	// 					to.Ptr("net.core.somaxconn"),
	// 				},
	// 				CPUCfsQuota: to.Ptr(true),
	// 				CPUCfsQuotaPeriod: to.Ptr("200ms"),
	// 				CPUManagerPolicy: to.Ptr("static"),
	// 				EvictionMaxPodGracePeriodInSeconds: to.Ptr[int32](60),
	// 				FailSwapOn: to.Ptr(false),
	// 				HardEvictionThreshold: &armcontainerservice.HardEvictionThreshold{
	// 					MemoryAvailable: to.Ptr("500Mi"),
	// 					NodeFsAvailable: to.Ptr("15%"),
	// 					NodeFsInodesFree: to.Ptr("10%"),
	// 				},
	// 				ImageGcHighThreshold: to.Ptr[int32](90),
	// 				ImageGcLowThreshold: to.Ptr[int32](70),
	// 				KubeReserved: &armcontainerservice.KubeReserved{
	// 					CPUMillicores: to.Ptr[int32](200),
	// 					MemoryMB: to.Ptr[int32](1024),
	// 				},
	// 				SeccompDefault: to.Ptr(armcontainerservice.SeccompDefaultUnconfined),
	// 				SoftEvictionGracePeriod: &armcontainerservice.SoftEvictionGracePeriod{
	// 					MemoryAvailable: to.Ptr("1m30s"),
	// 					NodeFsAvailable: to.Ptr("2m"),
	// 					NodeFsInodesFree: to.Ptr("2m"),
	// 				},
	// 				SoftEvictionThreshold: &armcontainerservice.SoftEvictionThreshold{
	// 					MemoryAvailable: to.Ptr("750Mi"),
	// 					NodeFsAvailable: to.Ptr("20%"),
	// 					NodeFsInodesFree: to.Ptr("15%"),
	// 				},
	// 				TopologyManagerPolicy: to.Ptr("best-effort"),
	// 			},
	// 			LinuxOSConfig: &armcontainerservice.LinuxOSConfig{
	// 				SwapFileSizeMB: to.Ptr[int32](1500),
	// 				Sysctls: &armcontainerservice.SysctlConfig{
	// 					KernelThreadsMax: to.Ptr[int32](99999),
	// 					NetCoreWmemDefault: to.Ptr[int32](12345),
	// 					NetIPv4IPLocalPortRange: to.Ptr("20000 60000"),
	// 					NetIPv4TCPTwReuse: to.Ptr(true),
	// 				},
	// 				TransparentHugePageDefrag: to.Ptr("madvise"),
	// 				TransparentHugePageEnabled: to.Ptr("always"),
	// 			},
	// 			MaxPods: to.Ptr[int32](110),
	// 			OrchestratorVersion: to.Ptr("1.17.8"),
	// 			OSType: to.Ptr(armcontainerservice.OSTypeLinux),
	// 			ProvisioningState: to.Ptr("Succeeded"),
	// 			VMSize: to.Ptr("Standard_DS2_v2"),
	// 		},
	// 	},
	// }
}
