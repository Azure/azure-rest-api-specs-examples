
/**
 * Samples for ActiveSessionHostConfigurations Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/ActiveSessionHostConfigurations_Get.json
     */
    /**
     * Sample code: ActiveSessionHostConfigurations_Get.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void activeSessionHostConfigurationsGet(
        com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.activeSessionHostConfigurations().getWithResponse("resourceGroup1", "hostPool1",
            com.azure.core.util.Context.NONE);
    }
}
