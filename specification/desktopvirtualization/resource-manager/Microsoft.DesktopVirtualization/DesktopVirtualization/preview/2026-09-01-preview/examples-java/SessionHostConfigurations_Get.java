
/**
 * Samples for SessionHostConfigurations Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/SessionHostConfigurations_Get.json
     */
    /**
     * Sample code: SessionHostConfigurations_Get.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void sessionHostConfigurationsGet(
        com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.sessionHostConfigurations().getWithResponse("resourceGroup1", "hostPool1",
            com.azure.core.util.Context.NONE);
    }
}
