const { ConsumptionManagementClient } = require("@azure/arm-consumption");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to lists the usage details for the defined scope. Usage details are available via this API only for May 1, 2014 or later.
 *
 * **Note:Microsoft will be retiring the Consumption Usage Details API at some point in the future. We do not recommend that you take a new dependency on this API. Please use the Cost Details API instead. We will notify customers once a date for retirement has been determined.For Learn more,see [Generate Cost Details Report - Create Operation](https://learn.microsoft.com/en-us/rest/api/cost-management/generate-cost-details-report/create-operation?tabs=HTTP)**
 *
 * @summary lists the usage details for the defined scope. Usage details are available via this API only for May 1, 2014 or later.
 *
 * **Note:Microsoft will be retiring the Consumption Usage Details API at some point in the future. We do not recommend that you take a new dependency on this API. Please use the Cost Details API instead. We will notify customers once a date for retirement has been determined.For Learn more,see [Generate Cost Details Report - Create Operation](https://learn.microsoft.com/en-us/rest/api/cost-management/generate-cost-details-report/create-operation?tabs=HTTP)**
 * x-ms-original-file: 2026-06-01/UsageDetailsExpand.json
 */
async function usageDetailsExpandLegacy() {
  const credential = new DefaultAzureCredential();
  const client = new ConsumptionManagementClient(credential);
  const resArray = new Array();
  for await (const item of client.usageDetails.list(
    "subscriptions/00000000-0000-0000-0000-000000000000",
    { expand: "meterDetails,additionalInfo", filter: "tags eq 'dev:tools'", top: 1 },
  )) {
    resArray.push(item);
  }

  console.log(resArray);
}
