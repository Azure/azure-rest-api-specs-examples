
/**
 * Samples for EdgeMachineGpuJobs Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2027-01-01/EdgeMachineGpuJobs_Delete_MaximumSet.json
     */
    /**
     * Sample code: EdgeMachineGpuJobs_Delete_MaximumSet.
     * 
     * @param manager Entry point to AzureStackHciManager.
     */
    public static void
        edgeMachineGpuJobsDeleteMaximumSet(com.azure.resourcemanager.azurestackhci.AzureStackHciManager manager) {
        manager.edgeMachineGpuJobs().delete("ArcInstance-rg", "machine1", "default", "CreatePartition",
            com.azure.core.util.Context.NONE);
    }
}
