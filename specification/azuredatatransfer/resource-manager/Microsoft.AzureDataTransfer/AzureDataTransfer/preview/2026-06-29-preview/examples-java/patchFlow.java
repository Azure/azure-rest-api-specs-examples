
import com.azure.resourcemanager.datatransfer.models.Flow;

/**
 * Samples for Flows Update.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-29-preview/patchFlow.json
     */
    /**
     * Sample code: Updates the flow resource.
     * 
     * @param manager Entry point to DataTransferManager.
     */
    public static void updatesTheFlowResource(com.azure.resourcemanager.datatransfer.DataTransferManager manager) {
        Flow resource = manager.flows()
            .getWithResponse("testRG", "testConnection", "testFlow", com.azure.core.util.Context.NONE).getValue();
        resource.update().apply();
    }
}
