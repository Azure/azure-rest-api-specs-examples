
/**
 * Samples for HostPools Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/HostPools_Delete.json
     */
    /**
     * Sample code: HostPools_Delete.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void
        hostPoolsDelete(com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.hostPools().deleteWithResponse("resourceGroup1", "hostPool1", true, com.azure.core.util.Context.NONE);
    }
}
