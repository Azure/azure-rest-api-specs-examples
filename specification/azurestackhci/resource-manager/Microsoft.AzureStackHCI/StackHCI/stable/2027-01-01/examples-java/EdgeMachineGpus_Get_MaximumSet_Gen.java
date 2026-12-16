
/**
 * Samples for EdgeMachineGpus Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2027-01-01/EdgeMachineGpus_Get_MaximumSet_Gen.json
     */
    /**
     * Sample code: EdgeMachineGpus_Get.
     * 
     * @param manager Entry point to AzureStackHciManager.
     */
    public static void edgeMachineGpusGet(com.azure.resourcemanager.azurestackhci.AzureStackHciManager manager) {
        manager.edgeMachineGpus().getWithResponse("test-rg", "EdgeMachine01", "gpu-001",
            com.azure.core.util.Context.NONE);
    }
}
