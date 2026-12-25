
/**
 * Samples for PublicIpAddresses ListVirtualMachineScaleSetPublicIpAddresses.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01/VmssPublicIpListAllForvmssNetwork.json
     */
    /**
     * Sample code: ListVMSSPublicIP.
     * 
     * @param manager Entry point to NetworkManager.
     */
    public static void listVMSSPublicIP(com.azure.resourcemanager.network.NetworkManager manager) {
        manager.serviceClient().getPublicIpAddresses().listVirtualMachineScaleSetPublicIpAddresses("vmss-tester",
            "vmss1", com.azure.core.util.Context.NONE);
    }
}
