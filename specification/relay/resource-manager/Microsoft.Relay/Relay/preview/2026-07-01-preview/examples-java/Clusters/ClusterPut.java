
import com.azure.resourcemanager.relay.models.RelayClusterProperties;
import com.azure.resourcemanager.relay.models.RelayClusterSku;
import com.azure.resourcemanager.relay.models.RelayClusterSkuName;
import com.azure.resourcemanager.relay.models.RelayClusterSkuTier;
import java.util.HashMap;
import java.util.Map;

/**
 * Samples for Clusters CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01-preview/Clusters/ClusterPut.json
     */
    /**
     * Sample code: ClusterPut.
     * 
     * @param manager Entry point to RelayManager.
     */
    public static void clusterPut(com.azure.resourcemanager.relay.RelayManager manager) {
        manager.clusters().define("testCluster").withRegion("South Central US")
            .withExistingResourceGroup("myResourceGroup")
            .withSku(new RelayClusterSku().withName(RelayClusterSkuName.DEDICATED)
                .withTier(RelayClusterSkuTier.DEDICATED).withCapacity(3))
            .withTags(mapOf("environment", "production"))
            .withProperties(new RelayClusterProperties().withZoneRedundant(true)).create();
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
