const { ConsumptionManagementClient } = require("@azure/arm-consumption");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to details of a reservation recommendation for what-if analysis of reserved instances.
 *
 * @summary details of a reservation recommendation for what-if analysis of reserved instances.
 * x-ms-original-file: 2026-06-01/ReservationRecommendationDetailsPrePurchasePlanBySubscription.json
 */
async function reservationRecommendationDetailsPrePurchasePlanBySubscription() {
  const credential = new DefaultAzureCredential();
  const client = new ConsumptionManagementClient(credential);
  const result = await client.reservationRecommendationDetails.get(
    "subscriptions/00000000-0000-0000-0000-000000000000",
    "Single",
    "westus",
    "P3Y",
    "Last30Days",
    "Standard_DS13_v2",
  );
  console.log(result);
}
