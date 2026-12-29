const { NetworkManagementClient } = require("@azure/arm-network");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to creates or updates a Network Security Perimeter.
 *
 * @summary creates or updates a Network Security Perimeter.
 * x-ms-original-file: 2026-07-01/NetworkSecurityPerimeterPutGeoLinked.json
 */
async function createAGeoLinkedNetworkSecurityPerimeter() {
  const credential = new DefaultAzureCredential();
  const subscriptionId = "00000000-0000-0000-0000-000000000000";
  const client = new NetworkManagementClient(credential, subscriptionId);
  const result = await client.networkSecurityPerimeters.createOrUpdate("rg1", "nsp2", {
    location: "westus2",
    createMode: "GeoLinkedPerimeter",
    remotePerimeterId:
      "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/networkSecurityPerimeters/nsp1",
  });
  console.log(result);
}
