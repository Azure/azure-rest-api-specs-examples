const { ApiManagementClient } = require("@azure/arm-aigateway");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to create a AiGatewayTelemetryExporterResource
 *
 * @summary create a AiGatewayTelemetryExporterResource
 * x-ms-original-file: 2026-11-01/AiGatewayTelemetryExporterCreateApplicationInsights.json
 */
async function createAnApplicationInsightsTelemetryExporter() {
  const credential = new DefaultAzureCredential();
  const subscriptionId = "00000000-0000-0000-0000-000000000000";
  const client = new ApiManagementClient(credential, subscriptionId);
  const result = await client.aiGatewayTelemetryExporterResources.createOrUpdate(
    "example-rg",
    "example-gateway",
    "default",
    "insights-exporter",
    {
      properties: {
        telemetryExporterType: "ApplicationInsights",
        payloadCapture: false,
        applicationInsights: {
          connectionString: "{connection-string}",
          resourceId:
            "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.Insights/components/example-insights",
        },
      },
    },
  );
  console.log(result);
}
