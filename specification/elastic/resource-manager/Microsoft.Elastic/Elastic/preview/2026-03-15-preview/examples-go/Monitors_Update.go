package armelastic_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/elastic/armelastic/v3"
)

// Generated from example definition: 2026-03-15-preview/Monitors_Update.json
func ExampleMonitorsClient_BeginUpdate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armelastic.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewMonitorsClient().BeginUpdate(ctx, "myResourceGroup", "myMonitor", armelastic.MonitorResourceUpdateParameters{}, nil)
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
	// res = armelastic.MonitorsClientUpdateResponse{
	// 	MonitorResource: armelastic.MonitorResource{
	// 		Name: to.Ptr("myMonitor"),
	// 		Type: to.Ptr("Microsoft.Elastic/monitors"),
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myResourceGroup/providers/Microsoft.Elastic/monitors/myMonitor"),
	// 		Kind: to.Ptr("elastic-hosted-deployment"),
	// 		Location: to.Ptr("West US 2"),
	// 		Properties: &armelastic.MonitorProperties{
	// 			ElasticProperties: &armelastic.Properties{
	// 				ElasticCloudDeployment: &armelastic.CloudDeployment{
	// 					Name: to.Ptr("deploymentname"),
	// 					AzureSubscriptionID: to.Ptr("00000000-0000-0000-0000-000000000000"),
	// 					DeploymentID: to.Ptr("deployment_id"),
	// 					ElasticsearchRegion: to.Ptr("azure-westus2"),
	// 					ElasticsearchServiceURL: to.Ptr("https://elasticsearchendpoint.com"),
	// 					KibanaServiceURL: to.Ptr("https://kibanaserviceurl.com"),
	// 					KibanaSsoURL: to.Ptr("https://kibanssourl.com"),
	// 				},
	// 				ElasticCloudUser: &armelastic.CloudUser{
	// 					ElasticCloudSsoDefaultURL: to.Ptr("https://examplessourl.com"),
	// 					EmailAddress: to.Ptr("alice@microsoft.com"),
	// 					ID: to.Ptr("myid123"),
	// 				},
	// 			},
	// 			HostingType: to.Ptr(armelastic.HostingTypeHosted),
	// 			LiftrResourceCategory: to.Ptr(armelastic.LiftrResourceCategoriesMonitorLogs),
	// 			LiftrResourcePreference: to.Ptr[int32](0),
	// 			MonitoringStatus: to.Ptr(armelastic.MonitoringStatusEnabled),
	// 			ProjectDetails: &armelastic.ProjectDetails{
	// 				ConfigurationType: to.Ptr(armelastic.ConfigurationTypeNotApplicable),
	// 				ProjectType: to.Ptr(armelastic.ProjectTypeNotApplicable),
	// 			},
	// 			ProvisioningState: to.Ptr(armelastic.ProvisioningStateSucceeded),
	// 		},
	// 		SKU: &armelastic.ResourceSKU{
	// 			Name: to.Ptr("free_Monthly"),
	// 		},
	// 		Tags: map[string]*string{
	// 			"Environment": to.Ptr("Dev"),
	// 		},
	// 	},
	// }
}
