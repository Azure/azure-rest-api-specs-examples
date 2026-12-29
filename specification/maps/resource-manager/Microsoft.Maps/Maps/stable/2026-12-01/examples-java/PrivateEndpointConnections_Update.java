
import com.azure.resourcemanager.maps.models.PrivateEndpointServiceConnectionStatus;
import com.azure.resourcemanager.maps.models.PrivateLinkServiceConnectionState;

/**
 * Samples for PrivateEndpointConnections Create.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-12-01/PrivateEndpointConnections_Update.json
     */
    /**
     * Sample code: PrivateEndpointConnections_Create.
     * 
     * @param manager Entry point to AzureMapsManager.
     */
    public static void privateEndpointConnectionsCreate(com.azure.resourcemanager.maps.AzureMapsManager manager) {
        manager.privateEndpointConnections().define("privateEndpointConnectionName")
            .withExistingAccount("myResourceGroup", "myMapsAccount")
            .withPrivateLinkServiceConnectionState(new PrivateLinkServiceConnectionState()
                .withStatus(PrivateEndpointServiceConnectionStatus.APPROVED).withDescription("Auto-Approved"))
            .create();
    }
}
