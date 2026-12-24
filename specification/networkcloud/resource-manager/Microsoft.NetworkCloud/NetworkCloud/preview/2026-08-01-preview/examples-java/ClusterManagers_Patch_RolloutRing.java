
import com.azure.resourcemanager.networkcloud.models.ClusterManager;
import com.azure.resourcemanager.networkcloud.models.ClusterManagerPatchProperties;
import java.util.HashMap;
import java.util.Map;

/**
 * Samples for ClusterManagers Update.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/ClusterManagers_Patch_RolloutRing.json
     */
    /**
     * Sample code: Patch cluster manager rolloutRing.
     * 
     * @param manager Entry point to NetworkCloudManager.
     */
    public static void
        patchClusterManagerRolloutRing(com.azure.resourcemanager.networkcloud.NetworkCloudManager manager) {
        ClusterManager resource = manager.clusterManagers()
            .getByResourceGroupWithResponse("resourceGroupName", "clusterManagerName", com.azure.core.util.Context.NONE)
            .getValue();
        resource.update().withProperties(new ClusterManagerPatchProperties().withRolloutRing(2)).apply();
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
