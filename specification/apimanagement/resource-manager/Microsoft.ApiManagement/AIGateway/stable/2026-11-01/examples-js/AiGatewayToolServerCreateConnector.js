const { ApiManagementClient } = require("@azure/arm-aigateway");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to create a AiGatewayToolServerResource
 *
 * @summary create a AiGatewayToolServerResource
 * x-ms-original-file: 2026-11-01/AiGatewayToolServerCreateConnector.json
 */
async function createAConnectorToolServer() {
  const credential = new DefaultAzureCredential();
  const subscriptionId = "00000000-0000-0000-0000-000000000000";
  const client = new ApiManagementClient(credential, subscriptionId);
  const result = await client.aiGatewayToolServerResources.createOrUpdate(
    "example-rg",
    "example-gateway",
    "default",
    "connector-tools",
    { properties: { displayName: "Connector tools", toolServerType: "connector" } },
  );
  console.log(result);
}
