
import com.azure.resourcemanager.datatransfer.models.TransferFlowRequestBody;
import java.util.Arrays;

/**
 * Samples for Pipelines RejectTransferFlow.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-29-preview/rejectTransferFlow.json
     */
    /**
     * Sample code: Rejects pending transfer flow requests in a pipeline.
     * 
     * @param manager Entry point to DataTransferManager.
     */
    public static void rejectsPendingTransferFlowRequestsInAPipeline(
        com.azure.resourcemanager.datatransfer.DataTransferManager manager) {
        manager.pipelines().rejectTransferFlow("testRG", "testPipeline",
            new TransferFlowRequestBody().withId(Arrays.asList(
                "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/testRG/providers/Microsoft.AzureDataTransfer/storageTransferFlows/testStorageTransferFlow",
                "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/testRG/providers/Microsoft.AzureDataTransfer/messagingTransferFlows/testMessagingTransferFlow"))
                .withStatusReason("Example reason"),
            com.azure.core.util.Context.NONE);
    }
}
