
import com.azure.resourcemanager.sql.models.ReaderEndpointUpdate;
import java.util.HashMap;
import java.util.Map;

/**
 * Samples for ReaderEndpoints Update.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/ReaderEndpointUpdateTags.json
     */
    /**
     * Sample code: Update only the tags of a reader endpoint.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void updateOnlyTheTagsOfAReaderEndpoint(com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getReaderEndpoints().update("Default", "reader-endpoint-server",
            "reader-endpoint-test-1",
            new ReaderEndpointUpdate()
                .withTags(mapOf("tagKey1", "fakeTokenPlaceholder", "tagKey2", "fakeTokenPlaceholder")),
            com.azure.core.util.Context.NONE);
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
