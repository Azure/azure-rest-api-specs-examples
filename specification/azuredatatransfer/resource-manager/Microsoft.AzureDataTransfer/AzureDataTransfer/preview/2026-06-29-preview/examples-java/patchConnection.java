
import com.azure.resourcemanager.datatransfer.models.Connection;

/**
 * Samples for Connections Update.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-29-preview/patchConnection.json
     */
    /**
     * Sample code: Updates the connection resource.
     * 
     * @param manager Entry point to DataTransferManager.
     */
    public static void
        updatesTheConnectionResource(com.azure.resourcemanager.datatransfer.DataTransferManager manager) {
        Connection resource = manager.connections()
            .getByResourceGroupWithResponse("testRG", "testConnection", com.azure.core.util.Context.NONE).getValue();
        resource.update().apply();
    }
}
