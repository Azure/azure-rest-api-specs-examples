
/**
 * Samples for Machines Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-02-preview/MachineGet_FlexNode.json
     */
    /**
     * Sample code: Get a FlexNode Machine.
     * 
     * @param manager Entry point to ContainerServiceManager.
     */
    public static void getAFlexNodeMachine(com.azure.resourcemanager.containerservice.ContainerServiceManager manager) {
        manager.serviceClient().getMachines().getWithResponse("rg1", "clustername1", "flexnode1", "flexnode-machine1",
            com.azure.core.util.Context.NONE);
    }
}
