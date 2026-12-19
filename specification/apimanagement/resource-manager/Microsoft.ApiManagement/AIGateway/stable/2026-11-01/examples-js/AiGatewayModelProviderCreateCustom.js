const { ApiManagementClient } = require("@azure/arm-aigateway");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to create a AiGatewayModelProviderResource
 *
 * @summary create a AiGatewayModelProviderResource
 * x-ms-original-file: 2026-11-01/AiGatewayModelProviderCreateCustom.json
 */
async function createACustomModelProviderWithAPIKeyAuthentication() {
  const credential = new DefaultAzureCredential();
  const subscriptionId = "00000000-0000-0000-0000-000000000000";
  const client = new ApiManagementClient(credential, subscriptionId);
  const result = await client.aiGatewayModelProviderResources.createOrUpdate(
    "example-rg",
    "example-gateway",
    "default",
    "custom-provider",
    {
      properties: {
        modelProviderType: "Custom",
        displayName: "Custom provider",
        custom: { endpoint: { url: "https://api.contoso.com/v1" } },
        authentication: { headers: [{ name: "api-key", value: "{api-key}" }] },
      },
    },
  );
  console.log(result);
}
