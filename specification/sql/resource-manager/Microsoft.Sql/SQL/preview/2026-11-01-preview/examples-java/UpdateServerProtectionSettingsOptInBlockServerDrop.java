
import com.azure.resourcemanager.sql.fluent.models.ServerProtectionSettingsInner;
import com.azure.resourcemanager.sql.models.BlockDropWhenImmutablePitrBackupInRetention;
import com.azure.resourcemanager.sql.models.ServerProtectionSettingsName;
import com.azure.resourcemanager.sql.models.ServerProtectionSettingsProperties;

/**
 * Samples for ServerProtectionSettingsOperation CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/UpdateServerProtectionSettingsOptInBlockServerDrop.json
     */
    /**
     * Sample code: Opt in block server drop.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void optInBlockServerDrop(com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getServerProtectionSettingsOperations().createOrUpdate("protection-rg",
            "protection-server", ServerProtectionSettingsName.DEFAULT,
            new ServerProtectionSettingsInner().withProperties(new ServerProtectionSettingsProperties()
                .withBlockDropWhenImmutablePitrBackupInRetention(BlockDropWhenImmutablePitrBackupInRetention.ENABLED)),
            com.azure.core.util.Context.NONE);
    }
}
