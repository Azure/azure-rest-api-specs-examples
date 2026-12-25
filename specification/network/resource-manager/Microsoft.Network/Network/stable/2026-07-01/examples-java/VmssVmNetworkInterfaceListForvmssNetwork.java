
/**
 * Samples for NetworkInterfaces ListVirtualMachineScaleSetVMNetworkInterfaces.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01/VmssVmNetworkInterfaceListForvmssNetwork.json
     */
    /**
     * Sample code: List virtual machine scale set vm network interfaces.
     * 
     * @param manager Entry point to NetworkManager.
     */
    public static void
        listVirtualMachineScaleSetVmNetworkInterfaces(com.azure.resourcemanager.network.NetworkManager manager) {
        manager.serviceClient().getNetworkInterfaces().listVirtualMachineScaleSetVMNetworkInterfaces("rg1", "vmss1",
            "1", com.azure.core.util.Context.NONE);
    }
}
