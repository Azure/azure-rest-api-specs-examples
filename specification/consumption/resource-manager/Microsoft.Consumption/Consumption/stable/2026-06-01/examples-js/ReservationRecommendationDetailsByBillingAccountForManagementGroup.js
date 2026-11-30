const { ConsumptionManagementClient } = require("@azure/arm-consumption");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to details of a reservation recommendation for what-if analysis of reserved instances.
 *
 * @summary details of a reservation recommendation for what-if analysis of reserved instances.
 * x-ms-original-file: 2026-06-01/ReservationRecommendationDetailsByBillingAccountForManagementGroup.json
 */
async function reservationRecommendationDetailsByBillingAccountForManagementGroup() {
  const credential = new DefaultAzureCredential();
  const client = new ConsumptionManagementClient(credential);
  const result = await client.reservationRecommendationDetails.get(
    "providers/Microsoft.Billing/billingAccounts/00000000",
    "ManagementGroup",
    "westus",
    "P3Y",
    "Last30Days",
    "Standard_DS13_v2",
    {
      managementGroupId:
        "/providers/Microsoft.Management/managementGroups/00000000-0000-0000-0000-000000000000",
    },
  );
  console.log(result);
}
