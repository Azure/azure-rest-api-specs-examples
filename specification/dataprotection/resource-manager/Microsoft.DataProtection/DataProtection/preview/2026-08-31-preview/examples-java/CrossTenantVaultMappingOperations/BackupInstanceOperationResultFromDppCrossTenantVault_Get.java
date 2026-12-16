
/**
 * Samples for BackupInstanceOperationResultFromDppCrossTenantVault Get.
 */
public final class Main {
    /*
     * x-ms-original-file:
     * 2026-08-31-preview/CrossTenantVaultMappingOperations/BackupInstanceOperationResultFromDppCrossTenantVault_Get.
     * json
     */
    /**
     * Sample code: Get cross-tenant operation result.
     * 
     * @param manager Entry point to DataProtectionManager.
     */
    public static void
        getCrossTenantOperationResult(com.azure.resourcemanager.dataprotection.DataProtectionManager manager) {
        manager.backupInstanceOperationResultFromDppCrossTenantVaults().getWithResponse("000pikumar",
            "PratikPrivatePreviewVault1", "sampleCrossTenantMapping", "testInstance1",
            "YWUzNDFkMzQtZmM5Yy00OGE4LWE5ZDgtY2VhMDAwMDAwMDAw", com.azure.core.util.Context.NONE);
    }
}
