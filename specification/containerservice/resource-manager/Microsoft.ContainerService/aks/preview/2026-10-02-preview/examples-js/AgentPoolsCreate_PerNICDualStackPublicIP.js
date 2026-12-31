const { ContainerServiceClient } = require("@azure/arm-containerservice");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to creates or updates an agent pool in the specified managed cluster.
 *
 * @summary creates or updates an agent pool in the specified managed cluster.
 * x-ms-original-file: 2026-10-02-preview/AgentPoolsCreate_PerNICDualStackPublicIP.json
 */
async function createAgentPoolWithSecondaryNICIPv4AndIPv6PublicIPsInAnExistingDualStackCluster() {
  const credential = new DefaultAzureCredential();
  const subscriptionId = "00000000-0000-0000-0000-000000000000";
  const client = new ContainerServiceClient(credential, subscriptionId);
  const result = await client.agentPools.createOrUpdate("rg1", "dualstackcluster", "agentpool1", {
    count: 1,
    osType: "Linux",
    vmSize: "Standard_D8s_v3",
    networkProfile: {
      secondaryNetworkInterfaces: [
        {
          type: "Standard",
          vnetSubnetId:
            "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/virtualNetworks/myVNet/subnets/secondary-dual-stack-subnet",
          publicIPAddressConfigurations: [
            {
              publicIPAddressVersion: "IPv4",
              publicIPPrefixID:
                "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/publicIPPrefixes/myPrefixIPv4",
            },
            {
              publicIPAddressVersion: "IPv6",
              publicIPPrefixID:
                "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/publicIPPrefixes/myPrefixIPv6",
            },
          ],
        },
      ],
    },
    typePropertiesType: "VirtualMachineScaleSets",
  });
  console.log(result);
}
