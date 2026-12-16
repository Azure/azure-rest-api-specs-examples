
/**
 * Samples for MessagingTransferFlows DisableTransfer.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-29-preview/disableTransferMessagingTransferFlow.json
     */
    /**
     * Sample code: Stops data transfer through the messaging transfer flow.
     * 
     * @param manager Entry point to DataTransferManager.
     */
    public static void stopsDataTransferThroughTheMessagingTransferFlow(
        com.azure.resourcemanager.datatransfer.DataTransferManager manager) {
        manager.messagingTransferFlows().disableTransfer("testRG", "testMessagingTransferFlow",
            com.azure.core.util.Context.NONE);
    }
}
