
/**
 * Samples for EdgeMachineGpuJobs List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2027-01-01/EdgeMachineGpuJobs_List_MaximumSet_Gen.json
     */
    /**
     * Sample code: EdgeMachineGpuJobs_List_MaximumSet_Gen.
     * 
     * @param manager Entry point to AzureStackHciManager.
     */
    public static void
        edgeMachineGpuJobsListMaximumSetGen(com.azure.resourcemanager.azurestackhci.AzureStackHciManager manager) {
        manager.edgeMachineGpuJobs().list("ArcInstance-rg", "machine1", "default", com.azure.core.util.Context.NONE);
    }
}
