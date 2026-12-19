const { AzureQuotaExtensionAPI } = require("@azure/arm-quota");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to get the current usage of a resource.
 *
 * @summary get the current usage of a resource.
 * x-ms-original-file: 2026-09-01-preview/getNetworkOneSkuUsages.json
 */
async function quotasUsagesRequestForNetwork() {
  const credential = new DefaultAzureCredential();
  const client = new AzureQuotaExtensionAPI(credential);
  const result = await client.usages.get(
    "MinPublicIpInterNetworkPrefixLength",
    "subscriptions/00000000-0000-0000-0000-000000000000/providers/Microsoft.Network/locations/eastus",
  );
  console.log(result);
}
