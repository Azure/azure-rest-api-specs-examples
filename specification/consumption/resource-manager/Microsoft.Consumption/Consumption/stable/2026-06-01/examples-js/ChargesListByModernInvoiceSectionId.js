const { ConsumptionManagementClient } = require("@azure/arm-consumption");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to lists the charges based for the defined scope.
 *
 * @summary lists the charges based for the defined scope.
 * x-ms-original-file: 2026-06-01/ChargesListByModernInvoiceSectionId.json
 */
async function chargesListByInvoiceSectionIdModern() {
  const credential = new DefaultAzureCredential();
  const client = new ConsumptionManagementClient(credential);
  const result = await client.charges.list(
    "providers/Microsoft.Billing/BillingAccounts/1234:56789/invoiceSections/97531",
  );
  console.log(result);
}
