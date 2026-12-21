const { Windows365Client } = require("@azure/arm-windows365serviceconnector");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to update a service connector resource.
 *
 * @summary update a service connector resource.
 * x-ms-original-file: 2026-11-01-preview/ServiceConnectors_ClearTargetResourceIdentityMappings.json
 */
async function updateAServiceConnectorToClearAllTargetResourceIdentityMappings() {
  const credential = new DefaultAzureCredential();
  const subscriptionId = "00000000-0000-0000-0000-000000000000";
  const client = new Windows365Client(credential, subscriptionId);
  const result = await client.serviceConnector.update("rg1", "connector1", {
    properties: { targetResourceIdentityMappings: [] },
  });
  console.log(result);
}
