package armconfluent_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/confluent/armconfluent/v2"
)

// Generated from example definition: 2026-10-21-preview/MonitorResources_CreateOrUpdate_MaximumSet_Gen.json
func ExampleMonitorResourcesClient_BeginCreateOrUpdate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armconfluent.NewClientFactory("DC34558A-05D3-4370-AED8-75E60B381F94", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewMonitorResourcesClient().BeginCreateOrUpdate(ctx, "rgconfluent", "myOrganization", "productionLogs", armconfluent.MonitorResource{
		Location: to.Ptr("eastus"),
		Tags: map[string]*string{
			"environment": to.Ptr("production"),
		},
		Properties: &armconfluent.MonitorProperties{
			OrganizationID:  to.Ptr("org-xyz789"),
			EnvironmentID:   to.Ptr("env-abc123"),
			EnvironmentName: to.Ptr("Production"),
			ClusterID:       to.Ptr("lkc-def456"),
			ClusterName:     to.Ptr("Production Cluster"),
			TopicID:         to.Ptr("topic-ghi789"),
			TopicName:       to.Ptr("azure-logs"),
			Dictionary: []*armconfluent.KeyValuePair{
				{
					Key:   to.Ptr("source"),
					Value: to.Ptr("azure"),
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
	// res = armconfluent.MonitorResourcesClientCreateOrUpdateResponse{
	// 	MonitorResource: armconfluent.MonitorResource{
	// 		ID: to.Ptr("/subscriptions/DC34558A-05D3-4370-AED8-75E60B381F94/resourceGroups/rgconfluent/providers/Microsoft.Confluent/organizations/myOrganization/monitors/productionLogs"),
	// 		Name: to.Ptr("productionLogs"),
	// 		Type: to.Ptr("Microsoft.Confluent/organizations/monitors"),
	// 		Location: to.Ptr("eastus"),
	// 		Tags: map[string]*string{
	// 			"environment": to.Ptr("production"),
	// 		},
	// 		Properties: &armconfluent.MonitorProperties{
	// 			OrganizationID: to.Ptr("org-xyz789"),
	// 			EnvironmentID: to.Ptr("env-abc123"),
	// 			EnvironmentName: to.Ptr("Production"),
	// 			ClusterID: to.Ptr("lkc-def456"),
	// 			ClusterName: to.Ptr("Production Cluster"),
	// 			TopicID: to.Ptr("topic-ghi789"),
	// 			TopicName: to.Ptr("azure-logs"),
	// 			Dictionary: []*armconfluent.KeyValuePair{
	// 				{
	// 					Key: to.Ptr("source"),
	// 					Value: to.Ptr("azure"),
	// 				},
	// 			},
	// 			ProvisioningState: to.Ptr(armconfluent.ProvisionStateSucceeded),
	// 			MonitoringStatus: to.Ptr(armconfluent.MonitoringStatusDisabled),
	// 		},
	// 	},
	// }
}
