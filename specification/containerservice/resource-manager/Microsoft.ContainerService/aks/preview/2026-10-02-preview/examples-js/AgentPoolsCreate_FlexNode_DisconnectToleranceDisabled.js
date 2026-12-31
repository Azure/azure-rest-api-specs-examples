const { ContainerServiceClient } = require("@azure/arm-containerservice");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to creates or updates an agent pool in the specified managed cluster.
 *
 * @summary creates or updates an agent pool in the specified managed cluster.
 * x-ms-original-file: 2026-10-02-preview/AgentPoolsCreate_FlexNode_DisconnectToleranceDisabled.json
 */
async function createFlexNodeAgentPoolWithDisconnectToleranceDisabled() {
  const credential = new DefaultAzureCredential();
  const subscriptionId = "00000000-0000-0000-0000-000000000000";
  const client = new ContainerServiceClient(credential, subscriptionId);
  const result = await client.agentPools.createOrUpdate("rg1", "clustername1", "flexnode1", {
    mode: "User",
    orchestratorVersion: "1.32",
    typePropertiesType: "FlexNodes",
    flexNodesProfile: { disconnectTolerance: { enabled: false } },
  });
  console.log(result);
}
