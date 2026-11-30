const { ConsumptionManagementClient } = require("@azure/arm-consumption");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to provides the aggregate cost of a management group and all child management groups by current billing period.
 *
 * @summary provides the aggregate cost of a management group and all child management groups by current billing period.
 * x-ms-original-file: 2026-06-01/AggregatedCostByManagementGroup.json
 */
async function aggregatedCostByManagementGroup() {
  const credential = new DefaultAzureCredential();
  const client = new ConsumptionManagementClient(credential);
  const result = await client.aggregatedCost.getByManagementGroup("managementGroupForTest");
  console.log(result);
}
