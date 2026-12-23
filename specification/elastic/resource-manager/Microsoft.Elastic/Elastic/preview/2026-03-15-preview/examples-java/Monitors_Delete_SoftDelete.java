
/**
 * Samples for Monitors Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-03-15-preview/Monitors_Delete_SoftDelete.json
     */
    /**
     * Sample code: Monitors_Delete_SoftDelete.
     * 
     * @param manager Entry point to ElasticManager.
     */
    public static void monitorsDeleteSoftDelete(com.azure.resourcemanager.elastic.ElasticManager manager) {
        manager.monitors().delete("myResourceGroup", "myMonitor", true, com.azure.core.util.Context.NONE);
    }
}
