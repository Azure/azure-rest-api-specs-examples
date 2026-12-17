
/**
 * Samples for SessionHostConfigurations ListByHostPool.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/SessionHostConfigurations_ListByHostPool.json
     */
    /**
     * Sample code: SessionHostConfigurations_ListByHostPool.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void sessionHostConfigurationsListByHostPool(
        com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.sessionHostConfigurations().listByHostPool("resourceGroup1", "hostPool1",
            com.azure.core.util.Context.NONE);
    }
}
