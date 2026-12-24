
/**
 * Samples for PermissionBindings Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/PermissionBindings_Get.json
     */
    /**
     * Sample code: PermissionBindings_Get.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void permissionBindingsGet(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.permissionBindings().getWithResponse("examplerg", "exampleNamespaceName1",
            "examplePermissionBindingName1", com.azure.core.util.Context.NONE);
    }
}
