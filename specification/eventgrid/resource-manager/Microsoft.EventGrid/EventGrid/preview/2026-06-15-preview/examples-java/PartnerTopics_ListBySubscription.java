
/**
 * Samples for PartnerTopics List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/PartnerTopics_ListBySubscription.json
     */
    /**
     * Sample code: PartnerTopics_ListBySubscription.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void partnerTopicsListBySubscription(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.partnerTopics().list(null, null, com.azure.core.util.Context.NONE);
    }
}
