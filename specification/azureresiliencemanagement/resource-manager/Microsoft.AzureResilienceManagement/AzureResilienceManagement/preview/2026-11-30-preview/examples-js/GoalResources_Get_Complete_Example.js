const { AzureResilienceManagementClient } = require("@azure/arm-resiliencemanagement");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to gets a goal resource.
 *
 * @summary gets a goal resource.
 * x-ms-original-file: 2026-11-30-preview/GoalResources_Get_Complete_Example.json
 */
async function goalResourcesGetCompleteExample() {
  const credential = new DefaultAzureCredential();
  const client = new AzureResilienceManagementClient(credential);
  const result = await client.goalResources.get(
    "production-sg",
    "resiliencyGoalAssignment",
    "web-app-resource",
  );
  console.log(result);
}
