
/**
 * Samples for PartnerDestinations Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/PartnerDestinations_Delete.json
     */
    /**
     * Sample code: PartnerDestinations_Delete.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void partnerDestinationsDelete(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.partnerDestinations().delete("examplerg", "examplePartnerDestinationName1",
            com.azure.core.util.Context.NONE);
    }
}
