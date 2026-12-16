
/**
 * Samples for Workspaces List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/Workspaces_ListBySubscription.json
     */
    /**
     * Sample code: Workspaces_ListBySubscription.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void workspacesListBySubscription(
        com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.workspaces().list(com.azure.core.util.Context.NONE);
    }
}
