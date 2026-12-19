const { ApiManagementClient } = require("@azure/arm-aigateway");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to create a AiGatewayTelemetryExporterResource
 *
 * @summary create a AiGatewayTelemetryExporterResource
 * x-ms-original-file: 2026-11-01/AiGatewayTelemetryExporterCreateWithHeaders.json
 */
async function createAnOpenTelemetryExporterWithHeaderAuthentication() {
  const credential = new DefaultAzureCredential();
  const subscriptionId = "00000000-0000-0000-0000-000000000000";
  const client = new ApiManagementClient(credential, subscriptionId);
  const result = await client.aiGatewayTelemetryExporterResources.createOrUpdate(
    "example-rg",
    "example-gateway",
    "default",
    "otlp-exporter",
    {
      properties: {
        telemetryExporterType: "OpenTelemetry",
        payloadCapture: false,
        openTelemetry: { tracesEndpoint: { url: "https://collector.example.com/v1/traces" } },
        authentication: { headers: [{ name: "Authorization", value: "******" }] },
      },
    },
  );
  console.log(result);
}
