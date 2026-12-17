
/**
 * Samples for ManagedOps Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-01-06-preview/ManagedOps_Get.json
     */
    /**
     * Sample code: ManagedOps_Get.
     * 
     * @param manager Entry point to ManagedOpsManager.
     */
    public static void managedOpsGet(com.azure.resourcemanager.managedops.ManagedOpsManager manager) {
        manager.managedOps().getWithResponse("default", com.azure.core.util.Context.NONE);
    }
}
