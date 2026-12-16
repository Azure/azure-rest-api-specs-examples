
/**
 * Samples for Applications Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/Applications_Get.json
     */
    /**
     * Sample code: Applications_Get.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void
        applicationsGet(com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.applications().getWithResponse("resourceGroup1", "applicationGroup1", "application1",
            com.azure.core.util.Context.NONE);
    }
}
