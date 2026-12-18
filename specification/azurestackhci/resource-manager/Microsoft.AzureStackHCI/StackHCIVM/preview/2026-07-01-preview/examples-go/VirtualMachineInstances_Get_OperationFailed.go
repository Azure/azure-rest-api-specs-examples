package armazurestackhcivm_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/azurestackhci/armazurestackhcivm"
)

// Generated from example definition: 2026-07-01-preview/VirtualMachineInstances_Get_OperationFailed.json
func ExampleVirtualMachineInstancesClient_Get_getVirtualMachineInstanceWithFailedOperation() {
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
	// 		ID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/testrg/providers/Microsoft.HybridCompute/machines/DemoVM/providers/Microsoft.AzureStackHCI/virtualMachineInstances/default"),
	// 		ExtendedLocation: &armazurestackhcivm.ExtendedLocation{
	// 			Name: to.Ptr("/subscriptions/a95612cb-f1fa-4daa-a4fd-272844fa512c/resourceGroups/dogfoodarc/providers/Microsoft.ExtendedLocation/customLocations/dogfood-location"),
	// 			Type: to.Ptr(armazurestackhcivm.ExtendedLocationTypesCustomLocation),
	// 		},
	// 		Properties: &armazurestackhcivm.VirtualMachineInstanceProperties{
	// 			ProvisioningState: to.Ptr(armazurestackhcivm.ProvisioningStateEnumFailed),
	// 			Status: &armazurestackhcivm.VirtualMachineInstanceStatus{
	// 				ErrorCode: to.Ptr("InsufficientMemory"),
	// 				ErrorMessage: to.Ptr("There is not enough available memory to start the virtual machine."),
	// 				ProvisioningStatus: &armazurestackhcivm.VirtualMachineInstanceStatusProvisioningStatus{
	// 					OperationID: to.Ptr("0c802886-a0ed-41e9-8e6c-b7610a6dfc55"),
	// 					Status: to.Ptr(armazurestackhcivm.StatusFailed),
	// 				},
	// 				OperationDetails: []*armazurestackhcivm.OperationStepResult{
	// 					{
	// 						Name: to.Ptr("CreateVirtualMachine"),
	// 						Status: to.Ptr(armazurestackhcivm.StatusSucceeded),
	// 						CompletedTime: to.Ptr(time.Date(2026, time.July, 1, 12, 0, 0, 0, time.UTC)),
	// 					},
	// 					{
	// 						Name: to.Ptr("LaunchVirtualMachine"),
	// 						Status: to.Ptr(armazurestackhcivm.StatusFailed),
	// 						Message: to.Ptr("There is not enough available memory to start the virtual machine."),
	// 						CompletedTime: to.Ptr(time.Date(2026, time.July, 1, 12, 1, 0, 0, time.UTC)),
	// 					},
	// 				},
	// 			},
	// 		},
	// 	},
	// }
}
