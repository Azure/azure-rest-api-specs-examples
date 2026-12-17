
/**
 * Samples for Desktops List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/Desktops_List.json
     */
    /**
     * Sample code: Desktops_List.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void
        desktopsList(com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.desktops().list("resourceGroup1", "applicationGroup1", 10, true, 0, com.azure.core.util.Context.NONE);
    }
}
