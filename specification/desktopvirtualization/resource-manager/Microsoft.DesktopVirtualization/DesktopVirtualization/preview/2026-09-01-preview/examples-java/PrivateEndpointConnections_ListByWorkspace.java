
/**
 * Samples for PrivateEndpointConnections ListByWorkspace.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/PrivateEndpointConnections_ListByWorkspace.json
     */
    /**
     * Sample code: PrivateEndpointConnections_ListByWorkspace.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void privateEndpointConnectionsListByWorkspace(
        com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.privateEndpointConnections().listByWorkspace("resourceGroup1", "workspace1",
            com.azure.core.util.Context.NONE);
    }
}
