
/**
 * Samples for PartnerTopics Activate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/PartnerTopics_Activate.json
     */
    /**
     * Sample code: PartnerTopics_Activate.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void partnerTopicsActivate(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.partnerTopics().activateWithResponse("examplerg", "examplePartnerTopic1",
            com.azure.core.util.Context.NONE);
    }
}
