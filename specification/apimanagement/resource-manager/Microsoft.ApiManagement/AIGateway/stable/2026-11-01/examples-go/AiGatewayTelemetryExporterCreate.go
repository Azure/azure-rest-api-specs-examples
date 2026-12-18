package armaigateway_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/aigateway/armaigateway"
)

// Generated from example definition: 2026-11-01/AiGatewayTelemetryExporterCreate.json
func ExampleTelemetryExporterResourcesClient_CreateOrUpdate_createOrUpdateAnAiGatewayTelemetryExporter() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armaigateway.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewTelemetryExporterResourcesClient().CreateOrUpdate(ctx, "example-rg", "example-gateway", "default", "otlp-exporter", armaigateway.TelemetryExporterResource{
		Properties: &armaigateway.TelemetryExporterProperties{
			TelemetryExporterType: to.Ptr(armaigateway.TelemetryExporterKindOpenTelemetry),
			PayloadCapture:        to.Ptr(false),
			OpenTelemetry: &armaigateway.OpenTelemetryConfiguration{
				MetricsEndpoint: &armaigateway.DestinationEndpoint{
					URL: to.Ptr("https://collector.example.com/v1/metrics"),
				},
				LogsEndpoint: &armaigateway.DestinationEndpoint{
					URL: to.Ptr("https://collector.example.com/v1/logs"),
				},
				TracesEndpoint: &armaigateway.DestinationEndpoint{
					URL: to.Ptr("https://collector.example.com/v1/traces"),
				},
			},
			Authentication: &armaigateway.TelemetryAuthentication{
				ManagedIdentity: &armaigateway.TelemetryManagedIdentity{
					Resource: to.Ptr("https://monitor.azure.com/"),
					ClientID: to.Ptr("11111111-1111-1111-1111-111111111111"),
				},
			},
			Telemetry: &armaigateway.TelemetryConfiguration{
				Attributes: []*armaigateway.TelemetryAttributeMapping{
					{
						Source: &armaigateway.TelemetryAttributeSource{
							Kind:  to.Ptr("claims"),
							Value: to.Ptr("oid"),
						},
						Signals: []*armaigateway.TelemetrySignal{
							to.Ptr(armaigateway.TelemetrySignalLogs),
							to.Ptr(armaigateway.TelemetrySignalTraces),
							to.Ptr(armaigateway.TelemetrySignalMetrics),
						},
					},
				},
			},
		},
	}, nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armaigateway.TelemetryExporterResourcesClientCreateOrUpdateResponse{
	// 	TelemetryExporterResource: armaigateway.TelemetryExporterResource{
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.ApiManagement/aigateways/example-gateway/workspaces/default/telemetryExporters/otlp-exporter"),
	// 		Name: to.Ptr("otlp-exporter"),
	// 		Type: to.Ptr("Microsoft.ApiManagement/aigateways/workspaces/telemetryExporters"),
	// 		Properties: &armaigateway.TelemetryExporterProperties{
	// 			ProvisioningState: to.Ptr(armaigateway.ProvisioningStateSucceeded),
	// 			TelemetryExporterType: to.Ptr(armaigateway.TelemetryExporterKindOpenTelemetry),
	// 			PayloadCapture: to.Ptr(false),
	// 			OpenTelemetry: &armaigateway.OpenTelemetryConfiguration{
	// 				MetricsEndpoint: &armaigateway.DestinationEndpoint{
	// 					URL: to.Ptr("https://collector.example.com/v1/metrics"),
	// 				},
	// 				LogsEndpoint: &armaigateway.DestinationEndpoint{
	// 					URL: to.Ptr("https://collector.example.com/v1/logs"),
	// 				},
	// 				TracesEndpoint: &armaigateway.DestinationEndpoint{
	// 					URL: to.Ptr("https://collector.example.com/v1/traces"),
	// 				},
	// 			},
	// 			Authentication: &armaigateway.TelemetryAuthentication{
	// 				ManagedIdentity: &armaigateway.TelemetryManagedIdentity{
	// 					Resource: to.Ptr("https://monitor.azure.com/"),
	// 					ClientID: to.Ptr("11111111-1111-1111-1111-111111111111"),
	// 				},
	// 			},
	// 			Telemetry: &armaigateway.TelemetryConfiguration{
	// 				Attributes: []*armaigateway.TelemetryAttributeMapping{
	// 					{
	// 						Source: &armaigateway.TelemetryAttributeSource{
	// 							Kind: to.Ptr("claims"),
	// 							Value: to.Ptr("oid"),
	// 						},
	// 						Signals: []*armaigateway.TelemetrySignal{
	// 							to.Ptr(armaigateway.TelemetrySignalLogs),
	// 							to.Ptr(armaigateway.TelemetrySignalTraces),
	// 							to.Ptr(armaigateway.TelemetrySignalMetrics),
	// 						},
	// 					},
	// 				},
	// 			},
	// 		},
	// 	},
	// }
}
