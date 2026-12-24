
/**
 * Samples for DomainTopics Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/DomainTopics_Get.json
     */
    /**
     * Sample code: DomainTopics_Get.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void domainTopicsGet(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.domainTopics().getWithResponse("examplerg", "exampledomain2", "topic1",
            com.azure.core.util.Context.NONE);
    }
}
