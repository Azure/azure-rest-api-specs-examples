package armazurestackhci_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/azurestackhci/armazurestackhci/v3"
)

// Generated from example definition: 2027-01-01/ListCapacitySettingsByCluster.json
func ExampleCapacitySettingsClient_NewListByClustersPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armazurestackhci.NewClientFactory("fd3c3665-1729-4b7b-9a38-238e83b0f98b", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewCapacitySettingsClient().NewListByClustersPager("test-rg", "myCluster", nil)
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
		// page = armazurestackhci.CapacitySettingsClientListByClustersResponse{
		// 	CapacitySettingListResult: armazurestackhci.CapacitySettingListResult{
		// 		Value: []*armazurestackhci.CapacitySetting{
		// 			{
		// 				ID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/test-rg/providers/Microsoft.AzureStackHCI/clusters/myCluster/capacitySettings/default"),
		// 				Name: to.Ptr("default"),
		// 				Type: to.Ptr("Microsoft.AzureStackHCI/clusters/capacitySettings"),
		// 				Properties: &armazurestackhci.CapacitySettingProperties{
		// 					AppliedPolicy: &armazurestackhci.AppliedCapacityPolicy{
		// 						CPUOvercommitRatio: to.Ptr[float32](1),
		// 						FailureDomainReservationCount: to.Ptr[int32](0),
		// 						ReservedNodes: []*string{
		// 						},
		// 						SystemReservationRatio: to.Ptr[float32](0.1),
		// 					},
		// 					ReportedCapacity: &armazurestackhci.ReportedCapacitySnapshot{
		// 						LastUpdated: to.Ptr(time.Date(2026, time.May, 10, 0, 0, 0, 0, time.UTC)),
		// 						Storage: &armazurestackhci.CapacityStorageSnapshot{
		// 							TotalBytes: to.Ptr[int64](4398046511104),
		// 							ConsumedBytes: to.Ptr[int64](549755813888),
		// 							EffectiveAvailableBytes: to.Ptr[int64](3848290697216),
		// 							LastUpdated: to.Ptr(time.Date(2026, time.May, 10, 0, 0, 0, 0, time.UTC)),
		// 							Volumes: []*armazurestackhci.CapacityVolumeSnapshot{
		// 								{
		// 									ID: to.Ptr("volume-1"),
		// 									Path: to.Ptr("C:\\ClusterStorage\\Volume1"),
		// 									SizeInBytes: to.Ptr("2199023255552"),
		// 									SizeRemainingInBytes: to.Ptr("1924145348608"),
		// 									SizeConsumedInBytes: to.Ptr("274877906944"),
		// 								},
		// 								{
		// 									ID: to.Ptr("volume-2"),
		// 									Path: to.Ptr("C:\\ClusterStorage\\Volume2"),
		// 									SizeInBytes: to.Ptr("2199023255552"),
		// 									SizeRemainingInBytes: to.Ptr("1924145348608"),
		// 									SizeConsumedInBytes: to.Ptr("274877906944"),
		// 								},
		// 							},
		// 						},
		// 						CPU: &armazurestackhci.CapacityCPUSnapshot{
		// 							PhysicalCoreCount: to.Ptr[int32](96),
		// 							LogicalCoreCount: to.Ptr[int32](192),
		// 							ProcessorCount: to.Ptr[int32](6),
		// 							SocketCount: to.Ptr[int32](6),
		// 							CPUOvercommitRatio: to.Ptr[float32](1),
		// 							TotalEffectiveVirtualCPUCapacity: to.Ptr[int32](192),
		// 							WorkloadAllocatedVirtualCPU: to.Ptr[int32](24),
		// 							PolicyReservedVirtualCPU: to.Ptr[int32](0),
		// 							AggregateAvailableVirtualCPU: to.Ptr[int32](144),
		// 							LastUpdated: to.Ptr(time.Date(2026, time.May, 10, 0, 0, 0, 0, time.UTC)),
		// 							SystemReservedVirtualCPU: to.Ptr[int64](24),
		// 						},
		// 						Memory: &armazurestackhci.CapacityMemorySnapshot{
		// 							TotalBytes: to.Ptr[int64](824633720832),
		// 							WorkloadAllocatedBytes: to.Ptr[int64](51539607552),
		// 							PolicyReservedBytes: to.Ptr[int64](51539607552),
		// 							AggregateAvailableBytes: to.Ptr[int64](721554505728),
		// 							LastUpdated: to.Ptr(time.Date(2026, time.May, 10, 0, 0, 0, 0, time.UTC)),
		// 							SystemReservedBytes: to.Ptr[int64](51539607552),
		// 						},
		// 						Gpu: &armazurestackhci.CapacityGpuSnapshot{
		// 							TotalGpuCount: to.Ptr[int32](6),
		// 							AssignableGpuCount: to.Ptr[int32](6),
		// 							ConsumedGpuCount: to.Ptr[int32](0),
		// 							TotalPartitionCount: to.Ptr[int32](12),
		// 							ConsumedPartitionCount: to.Ptr[int32](0),
		// 							EffectiveAvailablePartitionCount: to.Ptr[int32](12),
		// 							Groups: []*armazurestackhci.CapacityGpuGroup{
		// 								{
		// 									Type: to.Ptr("NVIDIA A2"),
		// 									Mode: to.Ptr("GpuP"),
		// 									PartitionSizeInMB: to.Ptr("4096"),
		// 									TotalAssignableGpuCount: to.Ptr("6"),
		// 									ReservedAssignableGpuCount: to.Ptr("0"),
		// 									ConsumedAssignableGpuCount: to.Ptr("0"),
		// 									TotalPartitionableGpuCount: to.Ptr("12"),
		// 									ReservedPartitionableGpuCount: to.Ptr("0"),
		// 									ConsumedPartitionableGpuCount: to.Ptr("0"),
		// 								},
		// 							},
		// 							LastUpdated: to.Ptr(time.Date(2026, time.May, 10, 0, 0, 0, 0, time.UTC)),
		// 						},
		// 						Networking: &armazurestackhci.CapacityNetworkingSnapshot{
		// 							TotalLogicalNetworkCount: to.Ptr[int32](2),
		// 							AvailableLogicalNetworkCount: to.Ptr[int32](2),
		// 							StaticLogicalNetworkCount: to.Ptr[int32](1),
		// 							DhcpLogicalNetworkCount: to.Ptr[int32](1),
		// 							TotalStaticIPAddressCount: to.Ptr[int32](254),
		// 							AllocatedStaticIPAddressCount: to.Ptr[int32](8),
		// 							EffectiveAvailableStaticIPAddressCount: to.Ptr[int32](246),
		// 							LastUpdated: to.Ptr(time.Date(2026, time.May, 10, 0, 0, 0, 0, time.UTC)),
		// 						},
		// 						Machines: []*armazurestackhci.CapacityMachineSnapshot{
		// 							{
		// 								MachineName: to.Ptr("machine-0"),
		// 								EdgeMachineResourceID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/test-rg/providers/Microsoft.AzureStackHCI/edgeMachines/machine-0"),
		// 								ArcMachineResourceID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/test-rg/providers/Microsoft.HybridCompute/machines/machine-0"),
		// 								MachineState: to.Ptr(armazurestackhci.CapacityMachineStateActive),
		// 								ConnectivityStatus: to.Ptr(armazurestackhci.CapacityMachineConnectivityStatusConnected),
		// 								CPU: &armazurestackhci.MachineCPUCapacity{
		// 									PhysicalCoreCount: to.Ptr[int32](32),
		// 									LogicalCoreCount: to.Ptr[int32](64),
		// 									ProcessorCount: to.Ptr[int32](2),
		// 									SocketCount: to.Ptr[int32](2),
		// 									EffectiveVirtualCPUCapacity: to.Ptr[int32](64),
		// 									SystemReservedVirtualCPU: to.Ptr[int32](8),
		// 									WorkloadAllocatedVirtualCPU: to.Ptr[int32](8),
		// 									PolicyReservedVirtualCPU: to.Ptr[int32](0),
		// 									AvailableVirtualCPU: to.Ptr[int32](48),
		// 								},
		// 								Memory: &armazurestackhci.MachineMemoryCapacity{
		// 									TotalBytes: to.Ptr[int64](274877906944),
		// 									SystemReservedBytes: to.Ptr[int64](17179869184),
		// 									WorkloadAllocatedBytes: to.Ptr[int64](17179869184),
		// 									PolicyReservedBytes: to.Ptr[int64](0),
		// 									AvailableBytes: to.Ptr[int64](240518168576),
		// 								},
		// 								Gpu: &armazurestackhci.MachineGpuCapacity{
		// 									TotalGpuCount: to.Ptr[int32](2),
		// 									AssignableGpuCount: to.Ptr[int32](2),
		// 									ConsumedGpuCount: to.Ptr[int32](0),
		// 									TotalPartitionCount: to.Ptr[int32](4),
		// 									ConsumedPartitionCount: to.Ptr[int32](0),
		// 									EffectiveAvailablePartitionCount: to.Ptr[int32](4),
		// 									Groups: []*armazurestackhci.CapacityGpuGroup{
		// 										{
		// 											Type: to.Ptr("NVIDIA A2"),
		// 											Mode: to.Ptr("GpuP"),
		// 											PartitionSizeInMB: to.Ptr("4096"),
		// 											TotalAssignableGpuCount: to.Ptr("2"),
		// 											ReservedAssignableGpuCount: to.Ptr("0"),
		// 											ConsumedAssignableGpuCount: to.Ptr("0"),
		// 											TotalPartitionableGpuCount: to.Ptr("4"),
		// 											ReservedPartitionableGpuCount: to.Ptr("0"),
		// 											ConsumedPartitionableGpuCount: to.Ptr("0"),
		// 										},
		// 									},
		// 								},
		// 							},
		// 						},
		// 						Workloads: []*armazurestackhci.CapacityWorkloadConsumption{
		// 							{
		// 								WorkloadID: to.Ptr("5e5c8a1e-0f4c-4b8a-9d3a-1a2b3c4d5e6f"),
		// 								WorkloadName: to.Ptr("vm-app-01"),
		// 								WorkloadType: to.Ptr("VirtualMachine"),
		// 								MachineName: to.Ptr("machine-0"),
		// 								WorkloadState: to.Ptr("Running"),
		// 								VirtualCPU: to.Ptr[int32](8),
		// 								MemoryBytes: to.Ptr[int64](17179869184),
		// 							},
		// 						},
		// 					},
		// 					ProvisioningState: to.Ptr(armazurestackhci.ProvisioningStateSucceeded),
		// 					LastUpdated: to.Ptr(time.Date(2026, time.May, 10, 0, 0, 0, 0, time.UTC)),
		// 				},
		// 				SystemData: &armazurestackhci.SystemData{
		// 					CreatedAt: to.Ptr(time.Date(2026, time.April, 1, 17, 18, 19, 123456700, time.UTC)),
		// 					CreatedBy: to.Ptr("system"),
		// 					CreatedByType: to.Ptr(armazurestackhci.CreatedByTypeApplication),
		// 					LastModifiedAt: to.Ptr(time.Date(2026, time.May, 10, 0, 0, 0, 0, time.UTC)),
		// 					LastModifiedBy: to.Ptr("system"),
		// 					LastModifiedByType: to.Ptr(armazurestackhci.CreatedByTypeApplication),
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
