
/**
 * Samples for SessionHostManagements Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/SessionHostManagements_Get.json
     */
    /**
     * Sample code: SessionHostManagements_Get.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void sessionHostManagementsGet(
        com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.sessionHostManagements().getWithResponse("resourceGroup1", "hostPool1",
            com.azure.core.util.Context.NONE);
    }
}
