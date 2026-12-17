
/**
 * Samples for ManagedOps Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-01-06-preview/ManagedOps_Delete.json
     */
    /**
     * Sample code: ManagedOps_Delete.
     * 
     * @param manager Entry point to ManagedOpsManager.
     */
    public static void managedOpsDelete(com.azure.resourcemanager.managedops.ManagedOpsManager manager) {
        manager.managedOps().delete("default", com.azure.core.util.Context.NONE);
    }
}
