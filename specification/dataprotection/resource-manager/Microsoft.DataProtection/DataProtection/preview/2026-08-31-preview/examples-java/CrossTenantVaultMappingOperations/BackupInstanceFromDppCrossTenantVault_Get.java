
/**
 * Samples for BackupInstanceFromDppCrossTenantVault Get.
 */
public final class Main {
    /*
     * x-ms-original-file:
     * 2026-08-31-preview/CrossTenantVaultMappingOperations/BackupInstanceFromDppCrossTenantVault_Get.json
     */
    /**
     * Sample code: Get a backup instance from a cross-tenant vault.
     * 
     * @param manager Entry point to DataProtectionManager.
     */
    public static void getABackupInstanceFromACrossTenantVault(
        com.azure.resourcemanager.dataprotection.DataProtectionManager manager) {
        manager.backupInstanceFromDppCrossTenantVaults().getWithResponse("000pikumar", "PratikPrivatePreviewVault1",
            "sampleCrossTenantMapping", "testInstance1", com.azure.core.util.Context.NONE);
    }
}
