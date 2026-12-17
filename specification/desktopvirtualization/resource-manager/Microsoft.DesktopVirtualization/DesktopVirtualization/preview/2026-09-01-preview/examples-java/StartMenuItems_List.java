
/**
 * Samples for StartMenuItems List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/StartMenuItems_List.json
     */
    /**
     * Sample code: StartMenuItems_List.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void
        startMenuItemsList(com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.startMenuItems().list("resourceGroup1", "applicationGroup1", null, null, null,
            com.azure.core.util.Context.NONE);
    }
}
