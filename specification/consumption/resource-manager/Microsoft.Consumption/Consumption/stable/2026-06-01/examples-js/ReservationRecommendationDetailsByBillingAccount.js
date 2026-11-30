const { ConsumptionManagementClient } = require("@azure/arm-consumption");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to details of a reservation recommendation for what-if analysis of reserved instances.
 *
 * @summary details of a reservation recommendation for what-if analysis of reserved instances.
 * x-ms-original-file: 2026-06-01/ReservationRecommendationDetailsByBillingAccount.json
 */
async function reservationRecommendationsByBillingAccountLegacy() {
  const credential = new DefaultAzureCredential();
  const client = new ConsumptionManagementClient(credential);
  const result = await client.reservationRecommendationDetails.get(
    "providers/Microsoft.Billing/billingAccounts/00000000",
    "Shared",
    "eastus",
    "P1Y",
    "Last60Days",
    "Standard_DS14_v2",
    { filter: "properties/subscriptionId eq 00000000-0000-0000-0000-00000000" },
  );
  console.log(result);
}
