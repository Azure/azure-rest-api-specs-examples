
/**
 * Samples for SystemTopics List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/SystemTopics_ListBySubscription.json
     */
    /**
     * Sample code: SystemTopics_ListBySubscription.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void systemTopicsListBySubscription(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.systemTopics().list(null, null, com.azure.core.util.Context.NONE);
    }
}
