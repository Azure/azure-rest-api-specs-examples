
/**
 * Samples for PrivateLinkResources ListByWorkspace.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/PrivateLinkResources_ListByWorkspace.json
     */
    /**
     * Sample code: PrivateLinkResources_ListByWorkspace.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void privateLinkResourcesListByWorkspace(
        com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.privateLinkResources().listByWorkspace("resourceGroup1", "workspace1", null, null, null,
            com.azure.core.util.Context.NONE);
    }
}
