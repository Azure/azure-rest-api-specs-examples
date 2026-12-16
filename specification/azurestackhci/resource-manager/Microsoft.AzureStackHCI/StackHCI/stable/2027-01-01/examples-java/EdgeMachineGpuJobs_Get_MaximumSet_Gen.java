
/**
 * Samples for EdgeMachineGpuJobs Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2027-01-01/EdgeMachineGpuJobs_Get_MaximumSet_Gen.json
     */
    /**
     * Sample code: EdgeMachineGpuJobs_Get.
     * 
     * @param manager Entry point to AzureStackHciManager.
     */
    public static void edgeMachineGpuJobsGet(com.azure.resourcemanager.azurestackhci.AzureStackHciManager manager) {
        manager.edgeMachineGpuJobs().getWithResponse("ArcInstance-rg", "machine1", "gpu-001", "CreatePartition",
            com.azure.core.util.Context.NONE);
    }
}
