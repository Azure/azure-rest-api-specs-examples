
/**
 * Samples for PrivateEndpointConnections Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-12-01/PrivateEndpointConnections_Delete.json
     */
    /**
     * Sample code: PrivateEndpointConnections_Delete.
     * 
     * @param manager Entry point to AzureMapsManager.
     */
    public static void privateEndpointConnectionsDelete(com.azure.resourcemanager.maps.AzureMapsManager manager) {
        manager.privateEndpointConnections().delete("myResourceGroup", "myMapsAccount", "privateEndpointConnectionName",
            com.azure.core.util.Context.NONE);
    }
}
