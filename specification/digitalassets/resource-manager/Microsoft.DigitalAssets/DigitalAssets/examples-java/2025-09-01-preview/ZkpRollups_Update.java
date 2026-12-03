
import com.azure.resourcemanager.digitalassets.models.ZkpRollup;
import com.azure.resourcemanager.digitalassets.models.ZkpRollupIdentityUpdate;
import com.azure.resourcemanager.digitalassets.models.ZkpRollupPatchProperties;
import java.util.HashMap;
import java.util.Map;

/**
 * Samples for ZkpRollups Update.
 */
public final class Main {
    /*
     * x-ms-original-file: 2025-09-01-preview/ZkpRollups_Update.json
     */
    /**
     * Sample code: UpdateZkpRollupTagsIdentityAndBootNode.
     * 
     * @param manager Entry point to DigitalAssetsManager.
     */
    public static void
        updateZkpRollupTagsIdentityAndBootNode(com.azure.resourcemanager.digitalassets.DigitalAssetsManager manager) {
        ZkpRollup resource = manager.zkpRollups()
            .getByResourceGroupWithResponse("testrg", "Jack", com.azure.core.util.Context.NONE).getValue();
        resource.update().withTags(mapOf("env", "test"))
            .withIdentity(new ZkpRollupIdentityUpdate().withUserAssignedIdentities(mapOf(
                "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/testrg/providers/Microsoft.ManagedIdentity/userAssignedIdentities/additionalReader",
                null)))
            .withProperties(new ZkpRollupPatchProperties().withBootNodeIp("10.0.0.4")).apply();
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
