const { ConsumptionManagementClient } = require("@azure/arm-consumption");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to list of recommendations for purchasing reserved instances.
 *
 * @summary list of recommendations for purchasing reserved instances.
 * x-ms-original-file: 2026-06-01/ReservationRecommendationsByResourceGroup.json
 */
async function reservationRecommendationsByResourceGroupLegacy() {
  const credential = new DefaultAzureCredential();
  const client = new ConsumptionManagementClient(credential);
  const resArray = new Array();
  for await (const item of client.reservationRecommendations.list(
    "subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/testGroup",
  )) {
    resArray.push(item);
  }

  console.log(resArray);
}
