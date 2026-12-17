
/**
 * Samples for SessionHostManagements ListByHostPool.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/SessionHostManagements_ListByHostPool.json
     */
    /**
     * Sample code: SessionHostManagements_ListByHostPool.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void sessionHostManagementsListByHostPool(
        com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.sessionHostManagements().listByHostPool("resourceGroup1", "hostPool1",
            com.azure.core.util.Context.NONE);
    }
}
