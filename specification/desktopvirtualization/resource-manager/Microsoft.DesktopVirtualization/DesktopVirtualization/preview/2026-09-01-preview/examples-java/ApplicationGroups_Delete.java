
/**
 * Samples for ApplicationGroups Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/ApplicationGroups_Delete.json
     */
    /**
     * Sample code: ApplicationGroups_Delete.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void
        applicationGroupsDelete(com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.applicationGroups().deleteByResourceGroupWithResponse("resourceGroup1", "applicationGroup1",
            com.azure.core.util.Context.NONE);
    }
}
