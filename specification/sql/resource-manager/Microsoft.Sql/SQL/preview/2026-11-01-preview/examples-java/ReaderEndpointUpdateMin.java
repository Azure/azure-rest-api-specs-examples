
import com.azure.resourcemanager.sql.models.ReaderEndpointUpdate;
import java.util.HashMap;
import java.util.Map;

/**
 * Samples for ReaderEndpoints Update.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/ReaderEndpointUpdateMin.json
     */
    /**
     * Sample code: Update a reader endpoint with no property changes.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void
        updateAReaderEndpointWithNoPropertyChanges(com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getReaderEndpoints().update("Default", "reader-endpoint-server",
            "reader-endpoint-test-1", new ReaderEndpointUpdate(), com.azure.core.util.Context.NONE);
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
