
import com.azure.resourcemanager.networkcloud.models.Cluster;
import com.azure.resourcemanager.networkcloud.models.HashiCorpVaultSecretArchiveProviderConfiguration;
import com.azure.resourcemanager.networkcloud.models.KeyValueVersion;
import com.azure.resourcemanager.networkcloud.models.SecretArchiveSettings;
import com.azure.resourcemanager.networkcloud.models.VaultAuthenticationMethod;
import java.util.HashMap;
import java.util.Map;

/**
 * Samples for Clusters Update.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/Clusters_Patch_SecretArchive_HashiCorpVault.json
     */
    /**
     * Sample code: Patch cluster secret archive with HashiCorp Vault provider.
     * 
     * @param manager Entry point to NetworkCloudManager.
     */
    public static void patchClusterSecretArchiveWithHashiCorpVaultProvider(
        com.azure.resourcemanager.networkcloud.NetworkCloudManager manager) {
        Cluster resource = manager.clusters()
            .getByResourceGroupWithResponse("resourceGroupName", "clusterName", com.azure.core.util.Context.NONE)
            .getValue();
        resource.update().withTags(mapOf("key1", "fakeTokenPlaceholder", "key2", "fakeTokenPlaceholder"))
            .withSecretArchiveSettings(new SecretArchiveSettings().withEncryptionPublicKey("fakeTokenPlaceholder")
                .withProviderConfiguration(new HashiCorpVaultSecretArchiveProviderConfiguration()
                    .withMountPath("secret").withKeyValueVersion(KeyValueVersion.V2).withNamespace("edge-credentials")
                    .withPathTemplate("azure-local/{namespace}/{name}")
                    .withAuthenticationMethod(VaultAuthenticationMethod.APP_ROLE)
                    .withApplicationRoleId("edge-credentials-role").withAuthenticationMountPath("approle"))
                .withVaultUri("https://vault.customer.com:8200"))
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
