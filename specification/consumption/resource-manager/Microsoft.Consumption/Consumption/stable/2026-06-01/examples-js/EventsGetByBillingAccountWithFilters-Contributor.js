const { ConsumptionManagementClient } = require("@azure/arm-consumption");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to lists the events that decrements Azure credits or Microsoft Azure consumption commitment for a billing account or a billing profile for a given start and end date.
 *
 * @summary lists the events that decrements Azure credits or Microsoft Azure consumption commitment for a billing account or a billing profile for a given start and end date.
 * x-ms-original-file: 2026-06-01/EventsGetByBillingAccountWithFilters-Contributor.json
 */
async function eventsGetByBillingAccountWithFiltersContributorJson() {
  const credential = new DefaultAzureCredential();
  const client = new ConsumptionManagementClient(credential);
  const resArray = new Array();
  for await (const item of client.eventsOperations.listByBillingAccount("1234:5678", {
    filter: "lotid eq 'G202001083926600XXXXX' AND lotsource eq 'consumptioncommitment'",
  })) {
    resArray.push(item);
  }

  console.log(resArray);
}
