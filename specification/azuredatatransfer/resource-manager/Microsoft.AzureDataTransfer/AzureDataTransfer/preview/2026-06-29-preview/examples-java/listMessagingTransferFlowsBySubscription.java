
/**
 * Samples for MessagingTransferFlows List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-29-preview/listMessagingTransferFlowsBySubscription.json
     */
    /**
     * Sample code: Lists the messaging transfer flows in a subscription.
     * 
     * @param manager Entry point to DataTransferManager.
     */
    public static void listsTheMessagingTransferFlowsInASubscription(
        com.azure.resourcemanager.datatransfer.DataTransferManager manager) {
        manager.messagingTransferFlows().list(com.azure.core.util.Context.NONE);
    }
}
