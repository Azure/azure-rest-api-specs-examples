
import com.azure.resourcemanager.networkcloud.models.Cluster;
import com.azure.resourcemanager.networkcloud.models.CyberArkSecretArchiveProviderConfiguration;
import com.azure.resourcemanager.networkcloud.models.SecretArchiveSettings;
import java.util.HashMap;
import java.util.Map;

/**
 * Samples for Clusters Update.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/Clusters_Patch_SecretArchive.json
     */
    /**
     * Sample code: Patch cluster secret archive with CyberArk provider.
     * 
     * @param manager Entry point to NetworkCloudManager.
     */
    public static void patchClusterSecretArchiveWithCyberArkProvider(
        com.azure.resourcemanager.networkcloud.NetworkCloudManager manager) {
        Cluster resource = manager.clusters()
            .getByResourceGroupWithResponse("resourceGroupName", "clusterName", com.azure.core.util.Context.NONE)
            .getValue();
        resource.update().withTags(mapOf("key1", "fakeTokenPlaceholder", "key2", "fakeTokenPlaceholder"))
            .withSecretArchiveSettings(new SecretArchiveSettings().withEncryptionPublicKey("fakeTokenPlaceholder")
                .withProviderConfiguration(new CyberArkSecretArchiveProviderConfiguration()
                    .withApplicationId("EdgeCredentials").withSafeName("Azure-Local-Credentials").withFolderName("Root")
                    .withObjectNameTemplate("{namespace}-{name}"))
                .withVaultUri("https://cyberark.customer.com/PasswordVault/api"))
            .apply();
    }

    // Use "Map.of" if available
    @SuppressWarnings("unchecked")
    private static <T> Map<String, T> mapOf(Object... inputs) {
        Map<String, T> map = new HashMap<>();
        for (int i = 0; i < inputs.length; i += 2) {
            String key = (String) inputs[i];
            T value = (T) inputs[i + 1];
            map.put(key, value);
        }
        return map;
    }
}
