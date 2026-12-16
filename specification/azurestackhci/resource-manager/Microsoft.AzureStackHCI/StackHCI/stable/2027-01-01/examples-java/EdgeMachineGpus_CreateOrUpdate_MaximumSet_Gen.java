
import com.azure.resourcemanager.azurestackhci.models.EdgeMachineGpuProperties;

/**
 * Samples for EdgeMachineGpus CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2027-01-01/EdgeMachineGpus_CreateOrUpdate_MaximumSet_Gen.json
     */
    /**
     * Sample code: EdgeMachineGpus_CreateOrUpdate.
     * 
     * @param manager Entry point to AzureStackHciManager.
     */
    public static void
        edgeMachineGpusCreateOrUpdate(com.azure.resourcemanager.azurestackhci.AzureStackHciManager manager) {
        manager.edgeMachineGpus().define("gpu-001").withExistingEdgeMachine("test-rg", "EdgeMachine01")
            .withProperties(new EdgeMachineGpuProperties()).create();
    }
}
