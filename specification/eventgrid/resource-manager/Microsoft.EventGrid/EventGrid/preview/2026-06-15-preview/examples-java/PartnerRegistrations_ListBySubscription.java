
/**
 * Samples for PartnerRegistrations List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/PartnerRegistrations_ListBySubscription.json
     */
    /**
     * Sample code: PartnerRegistrations_ListBySubscription.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void
        partnerRegistrationsListBySubscription(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.partnerRegistrations().list(null, null, com.azure.core.util.Context.NONE);
    }
}
