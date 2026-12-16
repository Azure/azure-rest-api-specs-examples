
/**
 * Samples for ClusterJobs Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2027-01-01/ClusterJobs_Get_ConfigureLocalAvailabilityZoneJob.json
     */
    /**
     * Sample code: ClusterJobs_Get_ConfigureLocalAvailabilityZone.
     * 
     * @param manager Entry point to AzureStackHciManager.
     */
    public static void clusterJobsGetConfigureLocalAvailabilityZone(
        com.azure.resourcemanager.azurestackhci.AzureStackHciManager manager) {
        manager.clusterJobs().getWithResponse("test-rg", "myCluster", "ConfigureLocalAvailabilityZone",
            com.azure.core.util.Context.NONE);
    }
}
