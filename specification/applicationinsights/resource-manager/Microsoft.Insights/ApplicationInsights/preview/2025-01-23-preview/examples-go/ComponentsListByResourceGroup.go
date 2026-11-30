package armapplicationinsights_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/applicationinsights/armapplicationinsights/v2"
)

// Generated from example definition: 2025-01-23-preview/ComponentsListByResourceGroup.json
func ExampleComponentsClient_NewListByResourceGroupPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armapplicationinsights.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewComponentsClient().NewListByResourceGroupPager("my-resource-group", nil)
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
		// page = armapplicationinsights.ComponentsClientListByResourceGroupResponse{
		// 	ComponentListResult: armapplicationinsights.ComponentListResult{
		// 		Value: []*armapplicationinsights.Component{
		// 			{
		// 				Name: to.Ptr("my-component"),
		// 				Type: to.Ptr("Microsoft.Insights/components"),
		// 				ID: to.Ptr("/subscriptions/subid/resourceGroups/my-resource-group/providers/Microsoft.Insights/components/my-component"),
		// 				Kind: to.Ptr("web"),
		// 				Location: to.Ptr("South Central US"),
		// 				Properties: &armapplicationinsights.ComponentProperties{
		// 					AppID: to.Ptr("16526d1a-dfba-4362-a9e9-123456789abc"),
		// 					ApplicationID: to.Ptr("my-component"),
		// 					ApplicationType: to.Ptr(armapplicationinsights.ApplicationTypeWeb),
		// 					AzureMonitorWorkspaceIngestionMode: to.Ptr(armapplicationinsights.AzureMonitorWorkspaceIngestionModeEnabled),
		// 					AzureMonitorWorkspaceResourceID: to.Ptr("/subscriptions/subid/resourcegroups/my-resource-group/providers/microsoft.monitor/accounts/my-azure-monitor-workspace"),
		// 					ConnectionString: to.Ptr("InstrumentationKey=dc5931c7-a7ad-4ad0-89d6-123456789abc"),
		// 					CreationDate: to.Ptr(time.Date(2017, time.February, 14, 12, 24, 5, 4121300, time.UTC)),
		// 					DataCollectionRuleResourceID: to.Ptr("/subscriptions/subid/resourcegroups/my-resource-group/providers/microsoft.insights/dataCollectionRules/my-data-collection-rule"),
		// 					DisableIPMasking: to.Ptr(false),
		// 					FlowType: to.Ptr(armapplicationinsights.FlowTypeBluefield),
		// 					HockeyAppID: to.Ptr(""),
		// 					HockeyAppToken: to.Ptr(""),
		// 					IngestionMode: to.Ptr(armapplicationinsights.IngestionModeLogAnalytics),
		// 					InstrumentationKey: to.Ptr("dc5931c7-a7ad-4ad0-89d6-123456789abc"),
		// 					OTLPLogsEndpoint: to.Ptr("https://my-dce-abcd.southcentralus-1.ingest.monitor.azure.com/dataCollectionRules/dcr-0123456789abcdef0123456789abcdef/streams/Microsoft-OTLP-Logs/otlp/v1/logs"),
		// 					OTLPMetricsEndpoint: to.Ptr("https://my-dce-abcd.southcentralus-1.metrics.ingest.monitor.azure.com/dataCollectionRules/dcr-0123456789abcdef0123456789abcdef/streams/Microsoft-OtelMetrics/otlp/v1/metrics"),
		// 					OTLPTracesEndpoint: to.Ptr("https://my-dce-abcd.southcentralus-1.ingest.monitor.azure.com/dataCollectionRules/dcr-0123456789abcdef0123456789abcdef/streams/Microsoft-OTLP-Traces/otlp/v1/traces"),
		// 					RequestSource: to.Ptr(armapplicationinsights.RequestSourceRest),
		// 					SamplingPercentage: to.Ptr[float64](100),
		// 					TenantID: to.Ptr("f438d567-7177-4fe1-a5e3-123456789abc"),
		// 					WorkspaceResourceID: to.Ptr("/subscriptions/subid/resourcegroups/my-resource-group/providers/microsoft.operationalinsights/workspaces/my-workspace"),
		// 					ProvisioningState: to.Ptr("Succeeded"),
		// 					PublicNetworkAccessForIngestion: to.Ptr(armapplicationinsights.PublicNetworkAccessTypeEnabled),
		// 					PublicNetworkAccessForQuery: to.Ptr(armapplicationinsights.PublicNetworkAccessTypeEnabled),
		// 				},
		// 				Tags: map[string]*string{
		// 					"key": to.Ptr("value"),
		// 				},
		// 			},
		// 			{
		// 				Name: to.Ptr("my-other-component"),
		// 				Type: to.Ptr("Microsoft.Insights/components"),
		// 				ID: to.Ptr("/subscriptions/subid/resourceGroups/my-other-resource-group/providers/Microsoft.Insights/components/my-other-component"),
		// 				Kind: to.Ptr("web"),
		// 				Location: to.Ptr("South Central US"),
		// 				Properties: &armapplicationinsights.ComponentProperties{
		// 					AppID: to.Ptr("887f4bfd-b5fd-40d7-9fc3-123456789abc"),
		// 					ApplicationID: to.Ptr("my-other-component"),
		// 					ApplicationType: to.Ptr(armapplicationinsights.ApplicationTypeWeb),
		// 					AzureMonitorWorkspaceIngestionMode: to.Ptr(armapplicationinsights.AzureMonitorWorkspaceIngestionModeEnabled),
		// 					AzureMonitorWorkspaceResourceID: to.Ptr("/subscriptions/subid/resourcegroups/my-resource-group/providers/microsoft.monitor/accounts/my-azure-monitor-workspace"),
		// 					ConnectionString: to.Ptr("InstrumentationKey=bc095013-3cf2-45ac-ab47-123456789abc"),
		// 					CreationDate: to.Ptr(time.Date(2017, time.January, 24, 1, 5, 38, 593406100, time.UTC)),
		// 					DataCollectionRuleResourceID: to.Ptr("/subscriptions/subid/resourcegroups/my-resource-group/providers/microsoft.insights/dataCollectionRules/my-data-collection-rule"),
		// 					DisableIPMasking: to.Ptr(false),
		// 					FlowType: to.Ptr(armapplicationinsights.FlowTypeBluefield),
		// 					HockeyAppID: to.Ptr(""),
		// 					HockeyAppToken: to.Ptr(""),
		// 					IngestionMode: to.Ptr(armapplicationinsights.IngestionModeLogAnalytics),
		// 					InstrumentationKey: to.Ptr("bc095013-3cf2-45ac-ab47-123456789abc"),
		// 					OTLPLogsEndpoint: to.Ptr("https://my-dce-abcd.southcentralus-1.ingest.monitor.azure.com/dataCollectionRules/dcr-0123456789abcdef0123456789abcdef/streams/Microsoft-OTLP-Logs/otlp/v1/logs"),
		// 					OTLPMetricsEndpoint: to.Ptr("https://my-dce-abcd.southcentralus-1.metrics.ingest.monitor.azure.com/dataCollectionRules/dcr-0123456789abcdef0123456789abcdef/streams/Microsoft-OtelMetrics/otlp/v1/metrics"),
		// 					OTLPTracesEndpoint: to.Ptr("https://my-dce-abcd.southcentralus-1.ingest.monitor.azure.com/dataCollectionRules/dcr-0123456789abcdef0123456789abcdef/streams/Microsoft-OTLP-Traces/otlp/v1/traces"),
		// 					RequestSource: to.Ptr(armapplicationinsights.RequestSourceRest),
		// 					SamplingPercentage: to.Ptr[float64](50),
		// 					TenantID: to.Ptr("f438d567-7177-4fe1-a5e3-123456789abc"),
		// 					WorkspaceResourceID: to.Ptr("/subscriptions/subid/resourcegroups/my-resource-group/providers/microsoft.operationalinsights/workspaces/my-workspace"),
		// 					ProvisioningState: to.Ptr("Succeeded"),
		// 					PublicNetworkAccessForIngestion: to.Ptr(armapplicationinsights.PublicNetworkAccessTypeEnabled),
		// 					PublicNetworkAccessForQuery: to.Ptr(armapplicationinsights.PublicNetworkAccessTypeEnabled),
		// 				},
		// 				Tags: map[string]*string{
		// 					"key": to.Ptr("value"),
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
