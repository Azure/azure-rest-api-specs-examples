
import com.azure.resourcemanager.digitalassets.models.ZkpRollup;
import com.azure.resourcemanager.digitalassets.models.ZkpRollupPatchProperties;
import java.util.Arrays;
import java.util.HashMap;
import java.util.Map;

/**
 * Samples for ZkpRollups Update.
 */
public final class Main {
    /*
     * x-ms-original-file: 2025-09-01-preview/ZkpRollups_UpdateConfiguration.json
     */
    /**
     * Sample code: UpdateZkpRollupConfiguration.
     * 
     * @param manager Entry point to DigitalAssetsManager.
     */
    public static void
        updateZkpRollupConfiguration(com.azure.resourcemanager.digitalassets.DigitalAssetsManager manager) {
        ZkpRollup resource = manager.zkpRollups()
            .getByResourceGroupWithResponse("testrg", "Jack", com.azure.core.util.Context.NONE).getValue();
        resource.update().withProperties(new ZkpRollupPatchProperties()
            .withTokenOwnerAccounts(Arrays.asList("0x2222222222222222222222222222222222222222"))
            .withBootNodeId(
                "79be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f81798483ada7726a3c4655da4fbfc0e1108a8fd17b448a68554199c47d08ffb10d4b8")
            .withBootNodeIp("10.0.0.5").withBootNodeP2pPort(30304).withBootNodeRpcPort(8546)).apply();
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
