
/**
 * Samples for MessagingTransferFlows ListByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-29-preview/listMessagingTransferFlowsByResourceGroup.json
     */
    /**
     * Sample code: Lists the messaging transfer flows in a resource group.
     * 
     * @param manager Entry point to DataTransferManager.
     */
    public static void listsTheMessagingTransferFlowsInAResourceGroup(
        com.azure.resourcemanager.datatransfer.DataTransferManager manager) {
        manager.messagingTransferFlows().listByResourceGroup("testRG", com.azure.core.util.Context.NONE);
    }
}
