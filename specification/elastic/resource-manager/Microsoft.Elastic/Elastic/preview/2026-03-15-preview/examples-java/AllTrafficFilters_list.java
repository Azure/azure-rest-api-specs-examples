
/**
 * Samples for AllTrafficFilters List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-03-15-preview/AllTrafficFilters_list.json
     */
    /**
     * Sample code: AllTrafficFilters_list.
     * 
     * @param manager Entry point to ElasticManager.
     */
    public static void allTrafficFiltersList(com.azure.resourcemanager.elastic.ElasticManager manager) {
        manager.allTrafficFilters().listWithResponse("myResourceGroup", "myMonitor", com.azure.core.util.Context.NONE);
    }
}
