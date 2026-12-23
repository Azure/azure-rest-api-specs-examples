
/**
 * Samples for PartnerDestinations Activate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/PartnerDestinations_Activate.json
     */
    /**
     * Sample code: PartnerDestinations_Activate.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void partnerDestinationsActivate(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.partnerDestinations().activateWithResponse("examplerg", "examplePartnerDestination1",
            com.azure.core.util.Context.NONE);
    }
}
