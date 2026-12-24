
/**
 * Samples for MonitoredSubscriptions Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-03-15-preview/MonitoredSubscriptions_Delete.json
     */
    /**
     * Sample code: Monitors_DeleteMonitoredSubscriptions.
     * 
     * @param manager Entry point to ElasticManager.
     */
    public static void monitorsDeleteMonitoredSubscriptions(com.azure.resourcemanager.elastic.ElasticManager manager) {
        manager.monitoredSubscriptions().delete("myResourceGroup", "myMonitor", "default",
            com.azure.core.util.Context.NONE);
    }
}
