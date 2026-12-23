
/**
 * Samples for PartnerTopics Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/PartnerTopics_Delete.json
     */
    /**
     * Sample code: PartnerTopics_Delete.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void partnerTopicsDelete(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.partnerTopics().delete("examplerg", "examplePartnerTopicName1", com.azure.core.util.Context.NONE);
    }
}
