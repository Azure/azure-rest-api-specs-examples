
/**
 * Samples for TopicTypes List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/TopicTypes_List.json
     */
    /**
     * Sample code: TopicTypes_List.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void topicTypesList(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.topicTypes().list(com.azure.core.util.Context.NONE);
    }
}
