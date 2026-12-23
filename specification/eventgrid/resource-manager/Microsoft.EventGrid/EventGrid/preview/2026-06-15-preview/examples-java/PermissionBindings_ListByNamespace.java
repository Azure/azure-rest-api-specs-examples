
/**
 * Samples for PermissionBindings ListByNamespace.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/PermissionBindings_ListByNamespace.json
     */
    /**
     * Sample code: PermissionBindings_ListByNamespace.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void permissionBindingsListByNamespace(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.permissionBindings().listByNamespace("examplerg", "namespace123", null, null,
            com.azure.core.util.Context.NONE);
    }
}
