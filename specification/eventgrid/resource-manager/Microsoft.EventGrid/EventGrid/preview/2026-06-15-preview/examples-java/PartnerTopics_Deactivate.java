
/**
 * Samples for PartnerTopics Deactivate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/PartnerTopics_Deactivate.json
     */
    /**
     * Sample code: PartnerTopics_Deactivate.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void partnerTopicsDeactivate(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.partnerTopics().deactivateWithResponse("examplerg", "examplePartnerTopic1",
            com.azure.core.util.Context.NONE);
    }
}
