
/**
 * Samples for MessagingTransferFlows Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-29-preview/deleteMessagingTransferFlow.json
     */
    /**
     * Sample code: Deletes the messaging transfer flow.
     * 
     * @param manager Entry point to DataTransferManager.
     */
    public static void
        deletesTheMessagingTransferFlow(com.azure.resourcemanager.datatransfer.DataTransferManager manager) {
        manager.messagingTransferFlows().delete("testRG", "testMessagingTransferFlow",
            com.azure.core.util.Context.NONE);
    }
}
