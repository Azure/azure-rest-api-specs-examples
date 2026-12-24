
/**
 * Samples for TopicSpaces Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/TopicSpaces_Get.json
     */
    /**
     * Sample code: TopicSpaces_Get.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void topicSpacesGet(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.topicSpaces().getWithResponse("examplerg", "exampleNamespaceName1", "exampleTopicSpaceName1",
            com.azure.core.util.Context.NONE);
    }
}
