
/**
 * Samples for OperationStatusBackupVaultContext Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-31-preview/GetOperationStatusVaultContext.json
     */
    /**
     * Sample code: Get OperationStatus.
     * 
     * @param manager Entry point to DataProtectionManager.
     */
    public static void getOperationStatus(com.azure.resourcemanager.dataprotection.DataProtectionManager manager) {
        manager.operationStatusBackupVaultContexts().getWithResponse("SampleResourceGroup", "swaggerExample",
            "MjkxOTMyODMtYTE3My00YzJjLTg5NjctN2E4MDIxNDA3NjA2OzdjNGE2ZWRjLWJjMmItNDRkYi1hYzMzLWY1YzEwNzk5Y2EyOA==",
            com.azure.core.util.Context.NONE);
    }
}
