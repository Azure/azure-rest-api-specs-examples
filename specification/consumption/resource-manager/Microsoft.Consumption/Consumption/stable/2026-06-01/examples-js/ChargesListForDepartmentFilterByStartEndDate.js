const { ConsumptionManagementClient } = require("@azure/arm-consumption");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to lists the charges based for the defined scope.
 *
 * @summary lists the charges based for the defined scope.
 * x-ms-original-file: 2026-06-01/ChargesListForDepartmentFilterByStartEndDate.json
 */
async function chargesListByDepartmentLegacy() {
  const credential = new DefaultAzureCredential();
  const client = new ConsumptionManagementClient(credential);
  const result = await client.charges.list(
    "providers/Microsoft.Billing/BillingAccounts/1234/departments/42425",
    { filter: "usageStart eq '2018-04-01' AND usageEnd eq '2018-05-30'" },
  );
  console.log(result);
}
