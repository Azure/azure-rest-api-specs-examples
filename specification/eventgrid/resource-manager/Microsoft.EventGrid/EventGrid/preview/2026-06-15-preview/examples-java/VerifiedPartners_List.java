
/**
 * Samples for VerifiedPartners List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/VerifiedPartners_List.json
     */
    /**
     * Sample code: VerifiedPartners_List.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void verifiedPartnersList(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.verifiedPartners().list(null, null, com.azure.core.util.Context.NONE);
    }
}
