
/**
 * Samples for DppCrossTenantVaultMappingStatus Check.
 */
public final class Main {
    /*
     * x-ms-original-file:
     * 2026-08-31-preview/CrossTenantVaultMappingOperations/DppCrossTenantVaultMappingStatus_Check.json
     */
    /**
     * Sample code: Get cross-tenant vault mapping status.
     * 
     * @param manager Entry point to DataProtectionManager.
     */
    public static void
        getCrossTenantVaultMappingStatus(com.azure.resourcemanager.dataprotection.DataProtectionManager manager) {
        manager.dppCrossTenantVaultMappingStatus().checkWithResponse("000pikumar", "PratikPrivatePreviewVault1",
            com.azure.core.util.Context.NONE);
    }
}
