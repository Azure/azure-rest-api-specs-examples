
/**
 * Samples for PublicIpAddresses ListVirtualMachineScaleSetVMPublicIpAddresses.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01/VmssVmPublicIpListForvmssNetwork.json
     */
    /**
     * Sample code: ListVMSSVMPublicIP.
     * 
     * @param manager Entry point to NetworkManager.
     */
    public static void listVMSSVMPublicIP(com.azure.resourcemanager.network.NetworkManager manager) {
        manager.serviceClient().getPublicIpAddresses().listVirtualMachineScaleSetVMPublicIpAddresses("vmss-tester",
            "vmss1", "1", "nic1", "ip1", com.azure.core.util.Context.NONE);
    }
}
