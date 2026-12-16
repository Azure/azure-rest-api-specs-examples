
import com.azure.resourcemanager.azurestackhci.models.DeploymentMode;
import com.azure.resourcemanager.azurestackhci.models.GpuCreatePartitionJobProperties;

/**
 * Samples for ClusterJobs CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2027-01-01/ClusterJobs_CreateOrUpdate_GpuCreatePartition.json
     */
    /**
     * Sample code: ClusterJobs_CreateOrUpdate_GpuCreatePartitionJob.
     * 
     * @param manager Entry point to AzureStackHciManager.
     */
    public static void clusterJobsCreateOrUpdateGpuCreatePartitionJob(
        com.azure.resourcemanager.azurestackhci.AzureStackHciManager manager) {
        manager.clusterJobs().define("gpuCreatePartition").withExistingCluster("test-rg", "myCluster")
            .withProperties(
                new GpuCreatePartitionJobProperties().withDeploymentMode(DeploymentMode.DEPLOY).withPartitionCount(4))
            .create();
    }
}
