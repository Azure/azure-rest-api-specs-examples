
/**
 * Samples for PrivateLinkResources ListByHostPool.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/PrivateLinkResources_ListByHostPool.json
     */
    /**
     * Sample code: PrivateLinkResources_ListByHostPool.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void privateLinkResourcesListByHostPool(
        com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.privateLinkResources().listByHostPool("resourceGroup1", "hostPool1", null, null, null,
            com.azure.core.util.Context.NONE);
    }
}
