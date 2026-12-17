
/**
 * Samples for BackupJobsFromDppCrossTenantVault List.
 */
public final class Main {
    /*
     * x-ms-original-file:
     * 2026-08-31-preview/CrossTenantVaultMappingOperations/BackupJobsFromDppCrossTenantVault_List.json
     */
    /**
     * Sample code: List jobs from a cross-tenant vault.
     * 
     * @param manager Entry point to DataProtectionManager.
     */
    public static void
        listJobsFromACrossTenantVault(com.azure.resourcemanager.dataprotection.DataProtectionManager manager) {
        manager.backupJobsFromDppCrossTenantVaults().list("000pikumar", "PratikPrivatePreviewVault1",
            "sampleCrossTenantMapping", com.azure.core.util.Context.NONE);
    }
}
