
/**
 * Samples for NetworkInterfaces ListVirtualMachineScaleSetIpConfigurations.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01/VmssNetworkInterfaceIpConfigListForvmssNetwork.json
     */
    /**
     * Sample code: List virtual machine scale set network interface ip configurations.
     * 
     * @param manager Entry point to NetworkManager.
     */
    public static void listVirtualMachineScaleSetNetworkInterfaceIpConfigurations(
        com.azure.resourcemanager.network.NetworkManager manager) {
        manager.serviceClient().getNetworkInterfaces().listVirtualMachineScaleSetIpConfigurations("rg1", "vmss1", "2",
            "nic1", null, com.azure.core.util.Context.NONE);
    }
}
