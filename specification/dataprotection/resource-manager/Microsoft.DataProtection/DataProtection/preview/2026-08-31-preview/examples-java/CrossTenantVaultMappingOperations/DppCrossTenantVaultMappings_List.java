
/**
 * Samples for DppCrossTenantVaultMappings List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-31-preview/CrossTenantVaultMappingOperations/DppCrossTenantVaultMappings_List.json
     */
    /**
     * Sample code: List cross-tenant vault mappings in a vault.
     * 
     * @param manager Entry point to DataProtectionManager.
     */
    public static void
        listCrossTenantVaultMappingsInAVault(com.azure.resourcemanager.dataprotection.DataProtectionManager manager) {
        manager.dppCrossTenantVaultMappings().list("000pikumar", "PratikPrivatePreviewVault1",
            com.azure.core.util.Context.NONE);
    }
}
