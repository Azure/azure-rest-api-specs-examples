
/**
 * Samples for NetworkInterfaces ListVirtualMachineScaleSetNetworkInterfaces.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01/VmssNetworkInterfaceListForvmssNetwork.json
     */
    /**
     * Sample code: List virtual machine scale set network interfaces.
     * 
     * @param manager Entry point to NetworkManager.
     */
    public static void
        listVirtualMachineScaleSetNetworkInterfaces(com.azure.resourcemanager.network.NetworkManager manager) {
        manager.serviceClient().getNetworkInterfaces().listVirtualMachineScaleSetNetworkInterfaces("rg1", "vmss1",
            com.azure.core.util.Context.NONE);
    }
}
