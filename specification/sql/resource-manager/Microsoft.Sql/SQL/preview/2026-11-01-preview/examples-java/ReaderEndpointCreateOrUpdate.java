
import com.azure.resourcemanager.sql.fluent.models.ReaderEndpointInner;
import com.azure.resourcemanager.sql.models.ReaderEndpointPrimaryInfo;
import java.util.Arrays;
import java.util.HashMap;
import java.util.Map;

/**
 * Samples for ReaderEndpoints CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/ReaderEndpointCreateOrUpdate.json
     */
    /**
     * Sample code: Create or update a reader endpoint with all properties.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void
        createOrUpdateAReaderEndpointWithAllProperties(com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getReaderEndpoints().createOrUpdate("Default", "reader-endpoint-server",
            "reader-endpoint-test-1",
            new ReaderEndpointInner().withTags(mapOf("tagKey1", "fakeTokenPlaceholder"))
                .withReaderEndpointPrimaryInfo(new ReaderEndpointPrimaryInfo().withPrimaryDatabaseId(
                    "/subscriptions/00000000-1111-2222-3333-444444444444/resourceGroups/Default/providers/Microsoft.Sql/servers/primary-server/databases/primary-database")
                    .withPrimaryServerId(
                        "/subscriptions/00000000-1111-2222-3333-444444444444/resourceGroups/Default/providers/Microsoft.Sql/servers/primary-server"))
                .withDatabases(Arrays.asList(
                    "/subscriptions/00000000-1111-2222-3333-444444444444/resourceGroups/Default/providers/Microsoft.Sql/servers/reader-endpoint-server/databases/testdb",
                    "/subscriptions/00000000-1111-2222-3333-444444444444/resourceGroups/Default/providers/Microsoft.Sql/servers/reader-endpoint-server/databases/testdb2")),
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
