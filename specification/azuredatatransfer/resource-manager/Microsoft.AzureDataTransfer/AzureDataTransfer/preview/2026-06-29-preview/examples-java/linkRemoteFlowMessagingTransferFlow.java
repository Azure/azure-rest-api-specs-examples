
/**
 * Samples for MessagingTransferFlows LinkRemoteFlow.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-29-preview/linkRemoteFlowMessagingTransferFlow.json
     */
    /**
     * Sample code: Links the messaging transfer flow to its remote messaging transfer flow.
     * 
     * @param manager Entry point to DataTransferManager.
     */
    public static void linksTheMessagingTransferFlowToItsRemoteMessagingTransferFlow(
        com.azure.resourcemanager.datatransfer.DataTransferManager manager) {
        manager.messagingTransferFlows().linkRemoteFlow("testRG", "testMessagingTransferFlow",
            com.azure.core.util.Context.NONE);
    }
}
