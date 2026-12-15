const { NetworkCloud } = require("@azure/arm-networkcloud");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to patch properties of the provided cluster manager, or update the tags assigned to the cluster manager. Properties and tag updates can be done independently.
 *
 * @summary patch properties of the provided cluster manager, or update the tags assigned to the cluster manager. Properties and tag updates can be done independently.
 * x-ms-original-file: 2026-08-01-preview/ClusterManagers_Patch_RolloutRing.json
 */
async function patchClusterManagerRolloutRing() {
  const credential = new DefaultAzureCredential();
  const subscriptionId = "123e4567-e89b-12d3-a456-426655440000";
  const client = new NetworkCloud(credential, subscriptionId);
  const result = await client.clusterManagers.update("resourceGroupName", "clusterManagerName", {
    clusterManagerUpdateParameters: { properties: { rolloutRing: 2 } },
  });
  console.log(result);
}
