const { AzureQuotaExtensionAPI } = require("@azure/arm-quota");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to get the current usage of a resource.
 *
 * @summary get the current usage of a resource.
 * x-ms-original-file: 2026-09-01-preview/getComputeOneSkuUsages.json
 */
async function quotasUsagesRequestForCompute() {
  const credential = new DefaultAzureCredential();
  const client = new AzureQuotaExtensionAPI(credential);
  const result = await client.usages.get(
    "standardNDSFamily",
    "subscriptions/00000000-0000-0000-0000-000000000000/providers/Microsoft.Compute/locations/eastus",
  );
  console.log(result);
}
