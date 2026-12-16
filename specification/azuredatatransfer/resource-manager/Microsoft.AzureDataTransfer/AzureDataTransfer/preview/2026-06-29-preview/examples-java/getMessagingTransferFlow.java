
/**
 * Samples for MessagingTransferFlows GetByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-29-preview/getMessagingTransferFlow.json
     */
    /**
     * Sample code: Gets the messaging transfer flow.
     * 
     * @param manager Entry point to DataTransferManager.
     */
    public static void
        getsTheMessagingTransferFlow(com.azure.resourcemanager.datatransfer.DataTransferManager manager) {
        manager.messagingTransferFlows().getByResourceGroupWithResponse("testRG", "testMessagingTransferFlow",
            com.azure.core.util.Context.NONE);
    }
}
