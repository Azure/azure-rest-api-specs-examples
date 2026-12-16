
import com.azure.resourcemanager.dataprotection.models.CrossTenantVaultMappingProperties;
import java.util.Arrays;

/**
 * Samples for DppCrossTenantVaultMappings CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file:
     * 2026-08-31-preview/CrossTenantVaultMappingOperations/DppCrossTenantVaultMappings_CreateOrUpdate.json
     */
    /**
     * Sample code: Create or update a cross-tenant vault mapping.
     * 
     * @param manager Entry point to DataProtectionManager.
     */
    public static void
        createOrUpdateACrossTenantVaultMapping(com.azure.resourcemanager.dataprotection.DataProtectionManager manager) {
        manager.dppCrossTenantVaultMappings().define("sampleCrossTenantMapping")
            .withExistingBackupVault("000pikumar", "PratikPrivatePreviewVault1")
            .withProperties(new CrossTenantVaultMappingProperties().withSourceVaultId(
                "/subscriptions/f75d8d8b-6735-4697-82e1-1a7a3ff0d5d4/resourceGroups/sourceRG/providers/Microsoft.DataProtection/backupVaults/sourceVault")
                .withResourceGuardOperationRequests(Arrays.asList(
                    "/subscriptions/04cf684a-d41f-4550-9f70-7708a3a2283b/resourceGroups/000pikumar/providers/Microsoft.DataProtection/backupVaults/PratikPrivatePreviewVault1/backupResourceGuardProxies/swaggerExample")))
            .create();
    }
}
