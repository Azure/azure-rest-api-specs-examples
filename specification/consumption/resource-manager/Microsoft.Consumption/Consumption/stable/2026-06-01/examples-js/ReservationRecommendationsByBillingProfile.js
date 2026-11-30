const { ConsumptionManagementClient } = require("@azure/arm-consumption");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to list of recommendations for purchasing reserved instances.
 *
 * @summary list of recommendations for purchasing reserved instances.
 * x-ms-original-file: 2026-06-01/ReservationRecommendationsByBillingProfile.json
 */
async function reservationRecommendationsByBillingProfileModern() {
  const credential = new DefaultAzureCredential();
  const client = new ConsumptionManagementClient(credential);
  const resArray = new Array();
  for await (const item of client.reservationRecommendations.list(
    "providers/Microsoft.Billing/billingAccounts/123456/billingProfiles/6420",
  )) {
    resArray.push(item);
  }

  console.log(resArray);
}
