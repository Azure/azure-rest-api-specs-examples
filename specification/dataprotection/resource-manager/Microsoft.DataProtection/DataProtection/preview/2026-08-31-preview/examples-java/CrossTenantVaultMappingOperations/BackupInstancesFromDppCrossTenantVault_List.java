
/**
 * Samples for BackupInstancesFromDppCrossTenantVault List.
 */
public final class Main {
    /*
     * x-ms-original-file:
     * 2026-08-31-preview/CrossTenantVaultMappingOperations/BackupInstancesFromDppCrossTenantVault_List.json
     */
    /**
     * Sample code: List backup instances from a cross-tenant vault.
     * 
     * @param manager Entry point to DataProtectionManager.
     */
    public static void listBackupInstancesFromACrossTenantVault(
        com.azure.resourcemanager.dataprotection.DataProtectionManager manager) {
        manager.backupInstancesFromDppCrossTenantVaults().list("000pikumar", "PratikPrivatePreviewVault1",
            "sampleCrossTenantMapping", com.azure.core.util.Context.NONE);
    }
}
