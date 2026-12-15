package armazurestackhci_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/azurestackhci/armazurestackhci/v3"
)

// Generated from example definition: 2027-01-01/ClusterJobs_CreateOrUpdate_ConfigureLocalAvailabilityZone.json
func ExampleClusterJobsClient_BeginCreateOrUpdate_clusterJobsCreateOrUpdateConfigureLocalAvailabilityZone() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armazurestackhci.NewClientFactory("fd3c3665-1729-4b7b-9a38-238e83b0f98b", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewClusterJobsClient().BeginCreateOrUpdate(ctx, "test-rg", "myCluster", "ConfigureLocalAvailabilityZone", armazurestackhci.ClusterJob{
		Properties: &armazurestackhci.HciConfigureLocalAvailabilityZoneJobProperties{
			JobType:        to.Ptr(armazurestackhci.HciJobTypeConfigureLocalAvailabilityZone),
			DeploymentMode: to.Ptr(armazurestackhci.DeploymentModeDeploy),
			LocalAvailabilityZoneConfiguration: &armazurestackhci.LocalAvailabilityZoneConfiguration{
				Prefix: to.Ptr("Rack"),
				Zones: []*armazurestackhci.LocalAvailabilityZoneEntry{
					{
						Nodes: []*string{
							to.Ptr("ASRR1N42R13U17"),
							to.Ptr("ASRR1N42R13U18"),
						},
					},
					{
						Nodes: []*string{
							to.Ptr("ASRR1N42R13U19"),
							to.Ptr("ASRR1N42R13U20"),
						},
					},
					{
						Nodes: []*string{
							to.Ptr("ASRR1N42R13U21"),
							to.Ptr("ASRR1N42R13U22"),
						},
					},
					{
						Nodes: []*string{
							to.Ptr("ASRR1N42R13U23"),
							to.Ptr("ASRR1N42R13U24"),
						},
					},
				},
			},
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
	// res = armazurestackhci.ClusterJobsClientCreateOrUpdateResponse{
	// 	ClusterJob: armazurestackhci.ClusterJob{
	// 		ID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/test-rg/providers/Microsoft.AzureStackHCI/clusters/myCluster/jobs/ConfigureLocalAvailabilityZone"),
	// 		Name: to.Ptr("ConfigureLocalAvailabilityZone"),
	// 		Type: to.Ptr("Microsoft.AzureStackHCI/clusters/jobs"),
	// 		SystemData: &armazurestackhci.SystemData{
	// 			CreatedBy: to.Ptr("user@microsoft.com"),
	// 			CreatedByType: to.Ptr(armazurestackhci.CreatedByTypeUser),
	// 			CreatedAt: to.Ptr(time.Date(2024, time.January, 29, 10, 43, 27, 947157400, time.UTC)),
	// 			LastModifiedBy: to.Ptr("user@microsoft.com"),
	// 			LastModifiedByType: to.Ptr(armazurestackhci.CreatedByTypeUser),
	// 			LastModifiedAt: to.Ptr(time.Date(2024, time.January, 29, 10, 43, 27, 947157400, time.UTC)),
	// 		},
	// 		Properties: &armazurestackhci.HciConfigureLocalAvailabilityZoneJobProperties{
	// 			JobType: to.Ptr(armazurestackhci.HciJobTypeConfigureLocalAvailabilityZone),
	// 			DeploymentMode: to.Ptr(armazurestackhci.DeploymentModeDeploy),
	// 			LocalAvailabilityZoneConfiguration: &armazurestackhci.LocalAvailabilityZoneConfiguration{
	// 				Prefix: to.Ptr("Rack"),
	// 				Zones: []*armazurestackhci.LocalAvailabilityZoneEntry{
	// 					{
	// 						Nodes: []*string{
	// 							to.Ptr("ASRR1N42R13U17"),
	// 							to.Ptr("ASRR1N42R13U18"),
	// 						},
	// 					},
	// 					{
	// 						Nodes: []*string{
	// 							to.Ptr("ASRR1N42R13U19"),
	// 							to.Ptr("ASRR1N42R13U20"),
	// 						},
	// 					},
	// 					{
	// 						Nodes: []*string{
	// 							to.Ptr("ASRR1N42R13U21"),
	// 							to.Ptr("ASRR1N42R13U22"),
	// 						},
	// 					},
	// 					{
	// 						Nodes: []*string{
	// 							to.Ptr("ASRR1N42R13U23"),
	// 							to.Ptr("ASRR1N42R13U24"),
	// 						},
	// 					},
	// 				},
	// 			},
	// 			ReportedProperties: &armazurestackhci.JobReportedProperties{
	// 				ValidationStatus: &armazurestackhci.EceActionStatus{
	// 					Status: to.Ptr("Error"),
	// 					Steps: []*armazurestackhci.DeploymentStep{
	// 						{
	// 							FullStepIndex: to.Ptr("0"),
	// 							Name: to.Ptr("Local Availability Zone Configuration"),
	// 							Description: to.Ptr("Configure Local Availability Zones."),
	// 							StartTimeUTC: to.Ptr("2023-06-09T00:08:19"),
	// 							EndTimeUTC: to.Ptr("2023-06-09T04:01:47"),
	// 							Status: to.Ptr("Error"),
	// 							Exception: []*string{
	// 								to.Ptr("exception1"),
	// 								to.Ptr("exception2"),
	// 							},
	// 							Steps: []*armazurestackhci.DeploymentStep{
	// 								{
	// 									FullStepIndex: to.Ptr("0.1"),
	// 									Name: to.Ptr("Before Cloud Deployment"),
	// 									Description: to.Ptr("Before Cloud Deployment"),
	// 									StartTimeUTC: to.Ptr("2023-06-09T00:08:23"),
	// 									EndTimeUTC: to.Ptr("2023-06-09T01:10:10"),
	// 									Exception: []*string{
	// 										to.Ptr("exception1"),
	// 										to.Ptr("exception2"),
	// 									},
	// 									Steps: []*armazurestackhci.DeploymentStep{
	// 									},
	// 								},
	// 							},
	// 						},
	// 					},
	// 				},
	// 				DeploymentStatus: &armazurestackhci.EceActionStatus{
	// 					Status: to.Ptr("Error"),
	// 					Steps: []*armazurestackhci.DeploymentStep{
	// 						{
	// 							FullStepIndex: to.Ptr("0"),
	// 							Name: to.Ptr("Local Availability Zone Configuration"),
	// 							Description: to.Ptr("Configure Local Availability Zones."),
	// 							StartTimeUTC: to.Ptr("2023-06-09T00:08:19"),
	// 							EndTimeUTC: to.Ptr("2023-06-09T04:01:47"),
	// 							Status: to.Ptr("Error"),
	// 							Exception: []*string{
	// 								to.Ptr("exception1"),
	// 								to.Ptr("exception2"),
	// 							},
	// 							Steps: []*armazurestackhci.DeploymentStep{
	// 								{
	// 									FullStepIndex: to.Ptr("0.1"),
	// 									Name: to.Ptr("Before Cloud Deployment"),
	// 									Description: to.Ptr("Before Cloud Deployment"),
	// 									StartTimeUTC: to.Ptr("2023-06-09T00:08:23"),
	// 									EndTimeUTC: to.Ptr("2023-06-09T01:10:10"),
	// 									Exception: []*string{
	// 										to.Ptr("exception1"),
	// 										to.Ptr("exception2"),
	// 									},
	// 									Steps: []*armazurestackhci.DeploymentStep{
	// 									},
	// 								},
	// 							},
	// 						},
	// 					},
	// 				},
	// 			},
	// 			ProvisioningState: to.Ptr(armazurestackhci.ProvisioningStateSucceeded),
	// 			Status: to.Ptr(armazurestackhci.JobStatusNotSpecified),
	// 		},
	// 	},
	// }
}
