const { ConsumptionManagementClient } = require("@azure/arm-consumption");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to details of a reservation recommendation for what-if analysis of reserved instances.
 *
 * @summary details of a reservation recommendation for what-if analysis of reserved instances.
 * x-ms-original-file: 2026-06-01/ReservationRecommendationDetailsByBillingProfile.json
 */
async function reservationRecommendationsByBillingProfileModern() {
  const credential = new DefaultAzureCredential();
  const client = new ConsumptionManagementClient(credential);
  const result = await client.reservationRecommendationDetails.get(
    "providers/Microsoft.Billing/billingAccounts/00000000-0000-0000-0000-00000000:00000000-0000-0000-0000-00000000/billingProfiles/00000000-0000-0000-0000-00000000",
    "Shared",
    "australiaeast",
    "P1Y",
    "Last7Days",
    "Standard_B2s",
    { filter: "properties/subscriptionId eq 00000000-0000-0000-0000-00000000" },
  );
  console.log(result);
}
