
/**
 * Samples for SessionHostManagementProvisioningStatuses Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/SessionHostManagements_SessionHostProvisioningStatuses_Get.json
     */
    /**
     * Sample code: SessionHostManagements_SessionHostProvisioningStatuses_Get.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void sessionHostManagementsSessionHostProvisioningStatusesGet(
        com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.sessionHostManagementProvisioningStatuses().getWithResponse("resourceGroup1", "hostPool1",
            com.azure.core.util.Context.NONE);
    }
}
