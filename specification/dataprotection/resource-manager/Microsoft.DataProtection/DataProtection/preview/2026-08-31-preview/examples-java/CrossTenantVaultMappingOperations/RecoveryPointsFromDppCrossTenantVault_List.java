
/**
 * Samples for RecoveryPointsFromDppCrossTenantVault List.
 */
public final class Main {
    /*
     * x-ms-original-file:
     * 2026-08-31-preview/CrossTenantVaultMappingOperations/RecoveryPointsFromDppCrossTenantVault_List.json
     */
    /**
     * Sample code: List recovery points from a cross-tenant vault.
     * 
     * @param manager Entry point to DataProtectionManager.
     */
    public static void listRecoveryPointsFromACrossTenantVault(
        com.azure.resourcemanager.dataprotection.DataProtectionManager manager) {
        manager.recoveryPointsFromDppCrossTenantVaults().list("000pikumar", "PratikPrivatePreviewVault1",
            "sampleCrossTenantMapping", "testInstance1", null, com.azure.core.util.Context.NONE);
    }
}
