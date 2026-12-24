
/**
 * Samples for Channels Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/Channels_Delete.json
     */
    /**
     * Sample code: Channels_Delete.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void channelsDelete(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.channels().delete("examplerg", "examplePartnerNamespaceName1", "exampleEventChannelName1",
            com.azure.core.util.Context.NONE);
    }
}
