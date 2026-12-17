package armazurestackhcivm_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/azurestackhci/armazurestackhcivm"
)

// Generated from example definition: 2026-07-01-preview/VirtualMachineInstances_Get.json
func ExampleVirtualMachineInstancesClient_Get_getVirtualMachineInstance() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armazurestackhcivm.NewClientFactory("<subscriptionID>", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewVirtualMachineInstancesClient().Get(ctx, "subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/testrg/providers/Microsoft.HybridCompute/machines/DemoVM", nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armazurestackhcivm.VirtualMachineInstancesClientGetResponse{
	// 	VirtualMachineInstance: armazurestackhcivm.VirtualMachineInstance{
	// 		Name: to.Ptr("default"),
	// 		Type: to.Ptr("Microsoft.AzureStackHCI/virtualMachineInstances"),
	// 		ExtendedLocation: &armazurestackhcivm.ExtendedLocation{
	// 			Name: to.Ptr("/subscriptions/a95612cb-f1fa-4daa-a4fd-272844fa512c/resourceGroups/dogfoodarc/providers/Microsoft.ExtendedLocation/customLocations/dogfood-location"),
	// 			Type: to.Ptr(armazurestackhcivm.ExtendedLocationTypesCustomLocation),
	// 		},
	// 		ID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/testrg/providers/Microsoft.HybridCompute/machines/DemoVM/providers/Microsoft.AzureStackHCI/virtualMachineInstances/default"),
	// 		Properties: &armazurestackhcivm.VirtualMachineInstanceProperties{
	// 			HardwareProfile: &armazurestackhcivm.VirtualMachineInstancePropertiesHardwareProfile{
	// 				VMSize: to.Ptr(armazurestackhcivm.VMSizeEnumDefault),
	// 			},
	// 			NetworkProfile: &armazurestackhcivm.VirtualMachineInstancePropertiesNetworkProfile{
	// 				NetworkInterfaces: []*armazurestackhcivm.NetworkInterfaceArmReference{
	// 					{
	// 						ID: to.Ptr("/subscriptions/a95612cb-f1fa-4daa-a4fd-272844fa512c/resourceGroups/dogfoodarc/providers/Microsoft.AzureStackHCI/networkInterfaces/test-nic"),
	// 					},
	// 				},
	// 			},
	// 			OSProfile: &armazurestackhcivm.VirtualMachineInstancePropertiesOsProfile{
	// 				AdminUsername: to.Ptr("localadmin"),
	// 				ComputerName: to.Ptr("luamaster"),
	// 			},
	// 			ProvisioningState: to.Ptr(armazurestackhcivm.ProvisioningStateEnumAccepted),
	// 			Status: &armazurestackhcivm.VirtualMachineInstanceStatus{
	// 				ProvisioningStatus: &armazurestackhcivm.VirtualMachineInstanceStatusProvisioningStatus{
	// 					OperationID: to.Ptr("0c802886-a0ed-41e9-8e6c-b7610a6dfc55"),
	// 					Status: to.Ptr(armazurestackhcivm.StatusInProgress),
	// 				},
	// 				OperationDetails: []*armazurestackhcivm.OperationStepResult{
	// 					{
	// 						Name: to.Ptr("CreateVirtualMachine"),
	// 						Status: to.Ptr(armazurestackhcivm.StatusSucceeded),
	// 						CompletedTime: to.Ptr(time.Date(2026, time.July, 1, 12, 0, 0, 0, time.UTC)),
	// 					},
	// 					{
	// 						Name: to.Ptr("LaunchVirtualMachine"),
	// 						Status: to.Ptr(armazurestackhcivm.StatusInProgress),
	// 					},
	// 				},
	// 			},
	// 			StorageProfile: &armazurestackhcivm.VirtualMachineInstancePropertiesStorageProfile{
	// 				ImageReference: &armazurestackhcivm.ImageArmReference{
	// 					ID: to.Ptr("/subscriptions/a95612cb-f1fa-4daa-a4fd-272844fa512c/resourceGroups/dogfoodarc/providers/Microsoft.AzureStackHCI/galleryImages/test-gallery-image"),
	// 				},
	// 				VMConfigStoragePathID: to.Ptr("/subscriptions/a95612cb-f1fa-4daa-a4fd-272844fa512c/resourceGroups/dogfoodarc/providers/Microsoft.AzureStackHCI/storageContainers/test-container"),
	// 			},
	// 		},
	// 	},
	// }
}
