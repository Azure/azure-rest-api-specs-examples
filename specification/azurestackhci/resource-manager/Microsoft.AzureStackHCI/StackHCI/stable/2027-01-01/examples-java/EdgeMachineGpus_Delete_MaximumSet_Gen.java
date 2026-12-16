
/**
 * Samples for EdgeMachineGpus Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2027-01-01/EdgeMachineGpus_Delete_MaximumSet_Gen.json
     */
    /**
     * Sample code: EdgeMachineGpus_Delete.
     * 
     * @param manager Entry point to AzureStackHciManager.
     */
    public static void edgeMachineGpusDelete(com.azure.resourcemanager.azurestackhci.AzureStackHciManager manager) {
        manager.edgeMachineGpus().delete("test-rg", "EdgeMachine01", "gpu-001", com.azure.core.util.Context.NONE);
    }
}
