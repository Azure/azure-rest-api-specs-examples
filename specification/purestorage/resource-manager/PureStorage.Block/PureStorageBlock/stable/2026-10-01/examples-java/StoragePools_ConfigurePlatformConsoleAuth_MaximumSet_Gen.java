
import com.azure.resourcemanager.purestorageblock.models.PlatformConsoleRole;
import com.azure.resourcemanager.purestorageblock.models.SshPlatformConsoleAuthConfig;

/**
 * Samples for StoragePools ConfigurePlatformConsoleAuth.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/StoragePools_ConfigurePlatformConsoleAuth_MaximumSet_Gen.json
     */
    /**
     * Sample code: StoragePools_ConfigurePlatformConsoleAuth.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void storagePoolsConfigurePlatformConsoleAuth(
        com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.storagePools().configurePlatformConsoleAuthWithResponse(
            "rgpurestorage", "storagepool-01", new SshPlatformConsoleAuthConfig().withUsername("alice")
                .withPublicKey("fakeTokenPlaceholder").withRole(PlatformConsoleRole.STORAGE_ADMIN),
            com.azure.core.util.Context.NONE);
    }
}
