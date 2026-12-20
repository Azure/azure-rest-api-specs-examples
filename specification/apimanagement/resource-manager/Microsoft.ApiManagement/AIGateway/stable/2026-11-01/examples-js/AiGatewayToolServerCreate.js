const { ApiManagementClient } = require("@azure/arm-aigateway");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to create a AiGatewayToolServerResource
 *
 * @summary create a AiGatewayToolServerResource
 * x-ms-original-file: 2026-11-01/AiGatewayToolServerCreate.json
 */
async function createAnMCPToolServer() {
  const credential = new DefaultAzureCredential();
  const subscriptionId = "00000000-0000-0000-0000-000000000000";
  const client = new ApiManagementClient(credential, subscriptionId);
  const result = await client.aiGatewayToolServerResources.createOrUpdate(
    "example-rg",
    "example-gateway",
    "default",
    "weather-tools",
    {
      properties: {
        endpoints: [
          {
            id: "endpoint-1",
            namespace: "weather",
            kind: "mcp",
            mcp: { endpoint: { url: "https://example.invalid/mcp" }, transport: "streamableHttp" },
            authentication: { headers: [{ name: "x-api-key", value: "fake-example-key" }] },
            mode: "failClosed",
          },
          {
            id: "endpoint-2",
            namespace: "forecast",
            kind: "mcp",
            mcp: {
              endpoint: { url: "https://example.invalid/forecast/mcp" },
              transport: "streamableHttp",
            },
            authentication: {
              oauth2: {
                authorizationEndpoint: { url: "https://example.invalid/oauth/authorize" },
                tokenEndpoint: { url: "https://example.invalid/oauth/token" },
                clientId: "example-client",
                grantType: "authorizationCode",
                scopes: ["tools.read"],
                authorizationParameters: [{ name: "prompt", value: "consent" }],
                tokenParameters: [{ name: "audience", value: "https://example.invalid/forecast" }],
              },
            },
            mode: "failClosed",
          },
        ],
        displayName: "Weather tools",
        toolServerType: "mcp",
      },
    },
  );
  console.log(result);
}
