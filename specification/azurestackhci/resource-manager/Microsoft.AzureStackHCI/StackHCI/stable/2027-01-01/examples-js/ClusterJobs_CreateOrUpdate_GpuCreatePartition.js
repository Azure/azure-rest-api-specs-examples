const { AzureStackHCIClient } = require("@azure/arm-azurestackhci");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to create a ClusterJob
 *
 * @summary create a ClusterJob
 * x-ms-original-file: 2027-01-01/ClusterJobs_CreateOrUpdate_GpuCreatePartition.json
 */
async function clusterJobsCreateOrUpdateGpuCreatePartitionJob() {
  const credential = new DefaultAzureCredential();
  const subscriptionId = "fd3c3665-1729-4b7b-9a38-238e83b0f98b";
  const client = new AzureStackHCIClient(credential, subscriptionId);
  const result = await client.clusterJobs.createOrUpdate(
    "test-rg",
    "myCluster",
    "gpuCreatePartition",
    { properties: { jobType: "GpuCreatePartition", deploymentMode: "Deploy", partitionCount: 4 } },
  );
  console.log(result);
}
