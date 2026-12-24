
/**
 * Samples for NetworkInterfaces GetVirtualMachineScaleSetNetworkInterface.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01/VmssNetworkInterfaceGetForvmssNetwork.json
     */
    /**
     * Sample code: Get virtual machine scale set network interface.
     * 
     * @param manager Entry point to NetworkManager.
     */
    public static void
        getVirtualMachineScaleSetNetworkInterface(com.azure.resourcemanager.network.NetworkManager manager) {
        manager.serviceClient().getNetworkInterfaces().getVirtualMachineScaleSetNetworkInterfaceWithResponse("rg1",
            "vmss1", "1", "nic1", null, com.azure.core.util.Context.NONE);
    }
}
