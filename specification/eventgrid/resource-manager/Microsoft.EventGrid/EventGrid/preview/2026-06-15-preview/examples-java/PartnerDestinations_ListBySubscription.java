
/**
 * Samples for PartnerDestinations List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/PartnerDestinations_ListBySubscription.json
     */
    /**
     * Sample code: PartnerDestinations_ListBySubscription.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void
        partnerDestinationsListBySubscription(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.partnerDestinations().list(null, null, com.azure.core.util.Context.NONE);
    }
}
