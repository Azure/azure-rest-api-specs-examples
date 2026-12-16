
/**
 * Samples for ClusterJobs Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2027-01-01/ClusterJobs_Get_GpuCreatePartitionJob.json
     */
    /**
     * Sample code: ClusterJobs_Get_GpuCreatePartitionJob.
     * 
     * @param manager Entry point to AzureStackHciManager.
     */
    public static void
        clusterJobsGetGpuCreatePartitionJob(com.azure.resourcemanager.azurestackhci.AzureStackHciManager manager) {
        manager.clusterJobs().getWithResponse("test-rg", "myCluster", "gpuCreatePartition",
            com.azure.core.util.Context.NONE);
    }
}
