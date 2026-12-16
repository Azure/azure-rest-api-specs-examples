
/**
 * Samples for Applications List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/Applications_List.json
     */
    /**
     * Sample code: Applications_List.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void
        applicationsList(com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.applications().list("resourceGroup1", "applicationGroup1", 10, true, 0,
            com.azure.core.util.Context.NONE);
    }
}
