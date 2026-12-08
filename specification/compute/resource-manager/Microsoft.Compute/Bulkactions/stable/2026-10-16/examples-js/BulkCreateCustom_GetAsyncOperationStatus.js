const { ComputeClient } = require("@azure/arm-compute-bulkactions");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to get the status of an async operation of a BulkCreateCustom.
 *
 * @summary get the status of an async operation of a BulkCreateCustom.
 * x-ms-original-file: 2026-10-16/BulkCreateCustom_GetAsyncOperationStatus.json
 */
async function getTheStatusOfACompletedBulkCreateCustomOperation() {
  const credential = new DefaultAzureCredential();
  const subscriptionId = "57018409-63ae-4ec4-91ef-57bafe128d74";
  const client = new ComputeClient(credential, subscriptionId);
  const result = await client.bulkCreateCustom.getAsyncOperationStatus(
    "eastus",
    "58553c25-b4f4-4210-bfee-e460a04d609f",
  );
  console.log(result);
}
