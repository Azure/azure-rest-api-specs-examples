
/**
 * Samples for TopQueriesQueryText ListByQuery.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/GetQueryTextMax.json
     */
    /**
     * Sample code: Include query text.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void includeQueryText(com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getTopQueriesQueryTexts().listByQuery("Default-SQL-Group", "testsvr", "TestDB", "42",
            true, com.azure.core.util.Context.NONE);
    }
}
