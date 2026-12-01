const { ConsumptionManagementClient } = require("@azure/arm-consumption");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to lists the charges based for the defined scope.
 *
 * @summary lists the charges based for the defined scope.
 * x-ms-original-file: 2026-06-01/ChargesListByModernBillingProfileInvoiceSection.json
 */
async function chargesListByBillingProfileInvoiceSectionModern() {
  const credential = new DefaultAzureCredential();
  const client = new ConsumptionManagementClient(credential);
  const result = await client.charges.list(
    "providers/Microsoft.Billing/billingAccounts/1234:56789/billingProfiles/42425/invoiceSections/67890",
    { startDate: "2019-09-01", endDate: "2019-10-31" },
  );
  console.log(result);
}
