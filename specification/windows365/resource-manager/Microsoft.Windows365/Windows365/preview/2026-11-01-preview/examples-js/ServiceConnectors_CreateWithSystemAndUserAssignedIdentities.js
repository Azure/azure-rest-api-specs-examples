const { Windows365Client } = require("@azure/arm-windows365serviceconnector");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to create or replace a service connector resource.
 *
 * @summary create or replace a service connector resource.
 * x-ms-original-file: 2026-11-01-preview/ServiceConnectors_CreateWithSystemAndUserAssignedIdentities.json
 */
async function createAServiceConnectorWithSystemAssignedAndMultipleUserAssignedIdentities() {
  const credential = new DefaultAzureCredential();
  const subscriptionId = "00000000-0000-0000-0000-000000000000";
  const client = new Windows365Client(credential, subscriptionId);
  const result = await client.serviceConnector.createOrUpdate("rg1", "connector1", {
    location: "eastus2",
    identity: {
      type: "SystemAssigned, UserAssigned",
      userAssignedIdentities: {
        "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.ManagedIdentity/userAssignedIdentities/connector-identity-1":
          {},
        "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.ManagedIdentity/userAssignedIdentities/connector-identity-2":
          {},
      },
    },
    properties: {},
  });
  console.log(result);
}
