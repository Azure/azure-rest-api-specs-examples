const { ContainerServiceClient } = require("@azure/arm-containerservice");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to get a specific machine in the specified agent pool.
 *
 * @summary get a specific machine in the specified agent pool.
 * x-ms-original-file: 2026-10-02-preview/MachineGet_FlexNode.json
 */
async function getAFlexNodeMachine() {
  const credential = new DefaultAzureCredential();
  const subscriptionId = "00000000-0000-0000-0000-000000000000";
  const client = new ContainerServiceClient(credential, subscriptionId);
  const result = await client.machines.get("rg1", "clustername1", "flexnode1", "flexnode-machine1");
  console.log(result);
}
