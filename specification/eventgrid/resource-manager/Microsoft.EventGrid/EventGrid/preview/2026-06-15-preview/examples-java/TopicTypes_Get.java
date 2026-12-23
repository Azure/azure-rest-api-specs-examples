
/**
 * Samples for TopicTypes Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/TopicTypes_Get.json
     */
    /**
     * Sample code: TopicTypes_Get.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void topicTypesGet(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.topicTypes().getWithResponse("Microsoft.Storage.StorageAccounts", com.azure.core.util.Context.NONE);
    }
}
