
/**
 * Samples for MonitoredResources List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-03-15-preview/MonitoredResources_List.json
     */
    /**
     * Sample code: MonitoredResources_List.
     * 
     * @param manager Entry point to ElasticManager.
     */
    public static void monitoredResourcesList(com.azure.resourcemanager.elastic.ElasticManager manager) {
        manager.monitoredResources().list("myResourceGroup", "myMonitor", com.azure.core.util.Context.NONE);
    }
}
