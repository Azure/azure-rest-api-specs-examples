const { AzureStackHCIClient } = require("@azure/arm-azurestackhci");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to create a ClusterJob
 *
 * @summary create a ClusterJob
 * x-ms-original-file: 2027-01-01/ClusterJobs_CreateOrUpdate_ConfigureLocalAvailabilityZone.json
 */
async function clusterJobsCreateOrUpdateConfigureLocalAvailabilityZone() {
  const credential = new DefaultAzureCredential();
  const subscriptionId = "fd3c3665-1729-4b7b-9a38-238e83b0f98b";
  const client = new AzureStackHCIClient(credential, subscriptionId);
  const result = await client.clusterJobs.createOrUpdate(
    "test-rg",
    "myCluster",
    "ConfigureLocalAvailabilityZone",
    {
      properties: {
        jobType: "ConfigureLocalAvailabilityZone",
        deploymentMode: "Deploy",
        localAvailabilityZoneConfiguration: {
          prefix: "Rack",
          zones: [
            { nodes: ["ASRR1N42R13U17", "ASRR1N42R13U18"] },
            { nodes: ["ASRR1N42R13U19", "ASRR1N42R13U20"] },
            { nodes: ["ASRR1N42R13U21", "ASRR1N42R13U22"] },
            { nodes: ["ASRR1N42R13U23", "ASRR1N42R13U24"] },
          ],
        },
      },
    },
  );
  console.log(result);
}
