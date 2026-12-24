
/**
 * Samples for Monitors Create.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-03-15-preview/Monitors_Create.json
     */
    /**
     * Sample code: Monitors_Create.
     * 
     * @param manager Entry point to ElasticManager.
     */
    public static void monitorsCreate(com.azure.resourcemanager.elastic.ElasticManager manager) {
        manager.monitors().define("myMonitor").withRegion((String) null).withExistingResourceGroup("myResourceGroup")
            .create();
    }
}
