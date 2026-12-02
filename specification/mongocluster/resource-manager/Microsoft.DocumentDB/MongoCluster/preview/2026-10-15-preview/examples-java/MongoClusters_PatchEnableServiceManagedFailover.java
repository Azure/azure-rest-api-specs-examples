
import com.azure.resourcemanager.mongocluster.models.MongoCluster;
import com.azure.resourcemanager.mongocluster.models.MongoClusterUpdateProperties;
import com.azure.resourcemanager.mongocluster.models.ServiceManagedFailoverMode;
import com.azure.resourcemanager.mongocluster.models.ServiceManagedFailoverProperties;
import java.util.HashMap;
import java.util.Map;

/**
 * Samples for MongoClusters Update.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-15-preview/MongoClusters_PatchEnableServiceManagedFailover.json
     */
    /**
     * Sample code: Enables service-managed failover on a primary DocumentDB cluster with a cross-region replica.
     * 
     * @param manager Entry point to MongoClusterManager.
     */
    public static void enablesServiceManagedFailoverOnAPrimaryDocumentDBClusterWithACrossRegionReplica(
        com.azure.resourcemanager.mongocluster.MongoClusterManager manager) {
        MongoCluster resource = manager.mongoClusters()
            .getByResourceGroupWithResponse("TestResourceGroup", "myMongoCluster", com.azure.core.util.Context.NONE)
            .getValue();
        resource.update().withProperties(new MongoClusterUpdateProperties().withServiceManagedFailover(
            new ServiceManagedFailoverProperties().withMode(ServiceManagedFailoverMode.ENABLED))).apply();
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
