
/**
 * Samples for ApplicationGroups GetByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/ApplicationGroups_Get.json
     */
    /**
     * Sample code: ApplicationGroup_Get.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void
        applicationGroupGet(com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.applicationGroups().getByResourceGroupWithResponse("resourceGroup1", "applicationGroup1",
            com.azure.core.util.Context.NONE);
    }
}
