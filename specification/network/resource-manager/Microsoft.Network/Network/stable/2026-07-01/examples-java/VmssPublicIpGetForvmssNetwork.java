
/**
 * Samples for PublicIpAddresses GetVirtualMachineScaleSetPublicIpAddress.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01/VmssPublicIpGetForvmssNetwork.json
     */
    /**
     * Sample code: GetVMSSPublicIP.
     * 
     * @param manager Entry point to NetworkManager.
     */
    public static void getVMSSPublicIP(com.azure.resourcemanager.network.NetworkManager manager) {
        manager.serviceClient().getPublicIpAddresses().getVirtualMachineScaleSetPublicIpAddressWithResponse(
            "vmss-tester", "vmss1", "1", "nic1", "ip1", "pub1", null, com.azure.core.util.Context.NONE);
    }
}
