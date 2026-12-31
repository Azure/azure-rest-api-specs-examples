
import com.azure.resourcemanager.sql.fluent.models.ManagedInstanceServerProtectionSettingsInner;
import com.azure.resourcemanager.sql.models.BlockDropWhenImmutablePitrBackupInRetention;
import com.azure.resourcemanager.sql.models.ServerProtectionSettingsName;
import com.azure.resourcemanager.sql.models.ServerProtectionSettingsProperties;

/**
 * Samples for ManagedInstanceServerProtectionSettingsOperation CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/ManagedServerProtectionSettingsCreateOrUpdateOptInBlockServerDrop.json
     */
    /**
     * Sample code: Opt in block server drop.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void optInBlockServerDrop(com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getManagedInstanceServerProtectionSettingsOperations().createOrUpdate("rg", "testsvr",
            ServerProtectionSettingsName.DEFAULT,
            new ManagedInstanceServerProtectionSettingsInner().withProperties(new ServerProtectionSettingsProperties()
                .withBlockDropWhenImmutablePitrBackupInRetention(BlockDropWhenImmutablePitrBackupInRetention.ENABLED)),
            com.azure.core.util.Context.NONE);
    }
}
