const { AzureResilienceManagementClient } = require("@azure/arm-resiliencemanagement");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to list DrillResource resources by Drill
 *
 * @summary list DrillResource resources by Drill
 * x-ms-original-file: 2026-11-30-preview/DrillResources_List_Regional.json
 */
async function drillResourcesListRegional() {
  const credential = new DefaultAzureCredential();
  const client = new AzureResilienceManagementClient(credential);
  const resArray = new Array();
  for await (const item of client.drillResources.list("sampleServiceGroupName", "regionalDrill")) {
    resArray.push(item);
  }

  console.log(resArray);
}
