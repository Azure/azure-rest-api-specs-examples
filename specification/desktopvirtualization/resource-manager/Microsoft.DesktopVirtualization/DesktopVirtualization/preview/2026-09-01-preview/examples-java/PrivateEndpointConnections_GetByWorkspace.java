
/**
 * Samples for PrivateEndpointConnections GetByWorkspace.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/PrivateEndpointConnections_GetByWorkspace.json
     */
    /**
     * Sample code: PrivateEndpointConnections_GetByWorkspace.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void privateEndpointConnectionsGetByWorkspace(
        com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.privateEndpointConnections().getByWorkspaceWithResponse("resourceGroup1", "workspace1",
            "workspace1.377103f1-5179-4bdf-8556-4cdd3207cc5b", com.azure.core.util.Context.NONE);
    }
}
