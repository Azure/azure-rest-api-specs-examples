
/**
 * Samples for PartnerConfigurations List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/PartnerConfigurations_ListBySubscription.json
     */
    /**
     * Sample code: PartnerConfigurations_ListBySubscription.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void
        partnerConfigurationsListBySubscription(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.partnerConfigurations().list(null, null, com.azure.core.util.Context.NONE);
    }
}
