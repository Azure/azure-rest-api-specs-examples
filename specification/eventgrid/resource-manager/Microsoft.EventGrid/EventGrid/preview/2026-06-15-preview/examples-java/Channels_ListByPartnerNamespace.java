
/**
 * Samples for Channels ListByPartnerNamespace.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/Channels_ListByPartnerNamespace.json
     */
    /**
     * Sample code: Channels_ListByPartnerNamespace.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void channelsListByPartnerNamespace(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.channels().listByPartnerNamespace("examplerg", "examplePartnerNamespaceName1", null, null,
            com.azure.core.util.Context.NONE);
    }
}
