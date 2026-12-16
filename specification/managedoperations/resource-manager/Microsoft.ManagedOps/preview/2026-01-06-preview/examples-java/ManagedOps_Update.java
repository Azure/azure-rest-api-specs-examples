
import com.azure.resourcemanager.managedops.models.ManagedOp;

/**
 * Samples for ManagedOps Update.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-01-06-preview/ManagedOps_Update.json
     */
    /**
     * Sample code: ManagedOps_Update.
     * 
     * @param manager Entry point to ManagedOpsManager.
     */
    public static void managedOpsUpdate(com.azure.resourcemanager.managedops.ManagedOpsManager manager) {
        ManagedOp resource
            = manager.managedOps().getWithResponse("default", com.azure.core.util.Context.NONE).getValue();
        resource.update().apply();
    }
}
