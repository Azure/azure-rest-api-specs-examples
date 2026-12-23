
/**
 * Samples for MonitorOperation Upgrade.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-03-15-preview/Monitor_Upgrade.json
     */
    /**
     * Sample code: Monitor_Upgrade.
     * 
     * @param manager Entry point to ElasticManager.
     */
    public static void monitorUpgrade(com.azure.resourcemanager.elastic.ElasticManager manager) {
        manager.monitorOperations().upgrade("myResourceGroup", "myMonitor", null, com.azure.core.util.Context.NONE);
    }
}
