package armazurestackhci_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/azurestackhci/armazurestackhci/v3"
)

// Generated from example definition: 2027-01-01/EdgeMachineGpuJobs_CreateOrUpdate_CreatePartition.json
func ExampleEdgeMachineGPUJobsClient_BeginCreateOrUpdate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armazurestackhci.NewClientFactory("fd3c3665-1729-4b7b-9a38-238e83b0f98b", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewEdgeMachineGPUJobsClient().BeginCreateOrUpdate(ctx, "ArcInstance-rg", "machine1", "default", "CreatePartition", armazurestackhci.EdgeMachineGPUJob{
		Properties: &armazurestackhci.CreatePartitionGpuJobProperties{
			JobType:        to.Ptr(armazurestackhci.EdgeMachineGPUJobTypeCreatePartition),
			DeploymentMode: to.Ptr(armazurestackhci.DeploymentModeValidate),
			PartitionCount: to.Ptr[int32](4),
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
	// res = armazurestackhci.EdgeMachineGPUJobsClientCreateOrUpdateResponse{
	// 	EdgeMachineGPUJob: armazurestackhci.EdgeMachineGPUJob{
	// 		Properties: &armazurestackhci.CreatePartitionGpuJobProperties{
	// 			GpuID: to.Ptr("default"),
	// 			JobType: to.Ptr(armazurestackhci.EdgeMachineGPUJobTypeCreatePartition),
	// 			DeploymentMode: to.Ptr(armazurestackhci.DeploymentModeValidate),
	// 			PartitionCount: to.Ptr[int32](4),
	// 			ProvisioningState: to.Ptr(armazurestackhci.ProvisioningStateSucceeded),
	// 			JobID: to.Ptr("egmijofqvbbkscxzfghmybzwdhfwny"),
	// 			StartTimeUTC: to.Ptr(time.Date(2024, time.December, 3, 11, 31, 42, 387000000, time.UTC)),
	// 			EndTimeUTC: to.Ptr(time.Date(2024, time.December, 3, 11, 31, 42, 387000000, time.UTC)),
	// 			Status: to.Ptr(armazurestackhci.JobStatusNotSpecified),
	// 			ReportedProperties: &armazurestackhci.JobReportedProperties{
	// 				PercentComplete: to.Ptr[int32](100),
	// 				ValidationStatus: &armazurestackhci.EceActionStatus{
	// 					Status: to.Ptr("Success"),
	// 					Steps: []*armazurestackhci.DeploymentStep{
	// 						{
	// 							FullStepIndex: to.Ptr("0"),
	// 							Name: to.Ptr("Validate partition creation"),
	// 							Description: to.Ptr("Validate GPU partition creation prerequisites."),
	// 							StartTimeUTC: to.Ptr("2024-12-03T11:31:42.387Z"),
	// 							EndTimeUTC: to.Ptr("2024-12-03T11:31:42.387Z"),
	// 							Status: to.Ptr("Success"),
	// 							Steps: []*armazurestackhci.DeploymentStep{
	// 							},
	// 						},
	// 					},
	// 				},
	// 				DeploymentStatus: &armazurestackhci.EceActionStatus{
	// 					Status: to.Ptr("Success"),
	// 					Steps: []*armazurestackhci.DeploymentStep{
	// 						{
	// 							FullStepIndex: to.Ptr("0"),
	// 							Name: to.Ptr("Create partitions"),
	// 							Description: to.Ptr("Create GPU partitions on the edge machine GPU."),
	// 							StartTimeUTC: to.Ptr("2024-12-03T11:31:42.387Z"),
	// 							EndTimeUTC: to.Ptr("2024-12-03T11:31:42.387Z"),
	// 							Status: to.Ptr("Success"),
	// 							Steps: []*armazurestackhci.DeploymentStep{
	// 							},
	// 						},
	// 					},
	// 				},
	// 			},
	// 		},
	// 		ID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/ArcInstance-rg/providers/Microsoft.AzureStackHCI/edgeMachines/machine-1/gpus/default/jobs/CreatePartition"),
	// 		Name: to.Ptr("CreatePartition"),
	// 		Type: to.Ptr("Microsoft.AzureStackHCI/edgeMachines/gpus/jobs"),
	// 		SystemData: &armazurestackhci.SystemData{
	// 			CreatedBy: to.Ptr("user1"),
	// 			CreatedByType: to.Ptr(armazurestackhci.CreatedByTypeUser),
	// 			CreatedAt: to.Ptr(time.Date(2024, time.November, 14, 10, 46, 55, 167000000, time.UTC)),
	// 			LastModifiedBy: to.Ptr("user2"),
	// 			LastModifiedByType: to.Ptr(armazurestackhci.CreatedByTypeUser),
	// 			LastModifiedAt: to.Ptr(time.Date(2024, time.November, 14, 10, 46, 55, 167000000, time.UTC)),
	// 		},
	// 	},
	// }
}
