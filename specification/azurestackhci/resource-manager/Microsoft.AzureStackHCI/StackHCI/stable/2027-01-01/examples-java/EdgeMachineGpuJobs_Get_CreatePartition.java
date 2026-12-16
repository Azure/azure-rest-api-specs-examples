
/**
 * Samples for EdgeMachineGpuJobs Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2027-01-01/EdgeMachineGpuJobs_Get_CreatePartition.json
     */
    /**
     * Sample code: EdgeMachineGpuJobs_Get_CreatePartition.
     * 
     * @param manager Entry point to AzureStackHciManager.
     */
    public static void
        edgeMachineGpuJobsGetCreatePartition(com.azure.resourcemanager.azurestackhci.AzureStackHciManager manager) {
        manager.edgeMachineGpuJobs().getWithResponse("ArcInstance-rg", "machine1", "default", "CreatePartition",
            com.azure.core.util.Context.NONE);
    }
}
