
/**
 * Samples for HostPools GetByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/HostPools_Get.json
     */
    /**
     * Sample code: HostPools_Get.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void
        hostPoolsGet(com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.hostPools().getByResourceGroupWithResponse("resourceGroup1", "hostPool1",
            com.azure.core.util.Context.NONE);
    }
}
