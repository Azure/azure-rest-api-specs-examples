
/**
 * Samples for EdgeMachineGpus List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2027-01-01/EdgeMachineGpus_List_MaximumSet_Gen.json
     */
    /**
     * Sample code: EdgeMachineGpus_List.
     * 
     * @param manager Entry point to AzureStackHciManager.
     */
    public static void edgeMachineGpusList(com.azure.resourcemanager.azurestackhci.AzureStackHciManager manager) {
        manager.edgeMachineGpus().list("test-rg", "EdgeMachine01", com.azure.core.util.Context.NONE);
    }
}
