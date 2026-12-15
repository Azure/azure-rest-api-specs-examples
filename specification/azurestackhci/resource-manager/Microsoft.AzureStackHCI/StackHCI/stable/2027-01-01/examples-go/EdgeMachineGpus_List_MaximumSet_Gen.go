package armazurestackhci_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/azurestackhci/armazurestackhci/v3"
)

// Generated from example definition: 2027-01-01/EdgeMachineGpus_List_MaximumSet_Gen.json
func ExampleEdgeMachineGPUsClient_NewListPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armazurestackhci.NewClientFactory("fd3c3665-1729-4b7b-9a38-238e83b0f98b", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewEdgeMachineGPUsClient().NewListPager("test-rg", "EdgeMachine01", nil)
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
		// page = armazurestackhci.EdgeMachineGPUsClientListResponse{
		// 	GPUList: armazurestackhci.GPUList{
		// 		Value: []*armazurestackhci.EdgeMachineGPU{
		// 			{
		// 				Properties: &armazurestackhci.EdgeMachineGpuProperties{
		// 					GpuID: to.Ptr("gpu-001"),
		// 					Manufacturer: to.Ptr("NVIDIA"),
		// 					Model: to.Ptr("GeForce RTX 4090"),
		// 					Status: to.Ptr("Available"),
		// 					PciLocation: to.Ptr("0000:01:00.0"),
		// 					Assignable: to.Ptr(true),
		// 					Partitionable: to.Ptr(true),
		// 					AssignmentStatus: to.Ptr("Unassigned"),
		// 					GpuMode: to.Ptr(armazurestackhci.GPUModeUnknown),
		// 					PartitionDetails: &armazurestackhci.GpuPartitionDetails{
		// 						PartitionableGpuName: to.Ptr("PartitionableGpu-001"),
		// 						PartitionSizeMb: to.Ptr("4096"),
		// 						TotalPartitions: to.Ptr[int32](8),
		// 						AvailablePartitions: to.Ptr[int32](6),
		// 						AssignedPartitions: to.Ptr[int32](2),
		// 						AvailableEncode: to.Ptr("90"),
		// 						AvailableDecode: to.Ptr("88"),
		// 						AvailableVram: to.Ptr("12 GB"),
		// 						TotalVram: to.Ptr("16 GB"),
		// 						ValidPartitionCount: []*string{
		// 							to.Ptr("2"),
		// 							to.Ptr("4"),
		// 							to.Ptr("8"),
		// 						},
		// 						Partitions: []*armazurestackhci.PartitionDetails{
		// 							{
		// 								UniqueID: to.Ptr("partition-001"),
		// 								PartitionID: to.Ptr[int32](1),
		// 								CurrentVram: to.Ptr("2 GB"),
		// 								CurrentEncode: to.Ptr("10"),
		// 								CurrentDecode: to.Ptr("12"),
		// 								WorkloadDetail: &armazurestackhci.WorkloadDetails{
		// 									WorkloadID: to.Ptr("vm-001"),
		// 									WorkloadName: to.Ptr("GPUVM01"),
		// 									WorkloadStatus: to.Ptr("Running"),
		// 									WorkloadType: to.Ptr("VirtualMachine"),
		// 									SlotLocation: to.Ptr("PartitionSlot-1"),
		// 								},
		// 							},
		// 						},
		// 					},
		// 					AcceleratorType: to.Ptr("Discrete"),
		// 					MemoryModel: to.Ptr("Dedicated VRAM"),
		// 					TotalMemoryInBytes: to.Ptr("17179869184"),
		// 					ProvisioningState: to.Ptr(armazurestackhci.ProvisioningStateSucceeded),
		// 				},
		// 				ID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/test-rg/providers/Microsoft.AzureStackHCI/edgeMachines/EdgeMachine01/gpus/default"),
		// 				Name: to.Ptr("default"),
		// 				Type: to.Ptr("zsrxohlcu"),
		// 				SystemData: &armazurestackhci.SystemData{
		// 					CreatedBy: to.Ptr("zsnvvvbj"),
		// 					CreatedByType: to.Ptr(armazurestackhci.CreatedByTypeUser),
		// 					CreatedAt: to.Ptr(time.Date(2024, time.July, 1, 17, 2, 21, 168000000, time.UTC)),
		// 					LastModifiedBy: to.Ptr("qxlrx"),
		// 					LastModifiedByType: to.Ptr(armazurestackhci.CreatedByTypeUser),
		// 					LastModifiedAt: to.Ptr(time.Date(2024, time.July, 1, 17, 2, 21, 168000000, time.UTC)),
		// 				},
		// 			},
		// 		},
		// 		NextLink: to.Ptr("https://microsoft.com/a"),
		// 	},
		// }
	}
}
