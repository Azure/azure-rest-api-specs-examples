
/**
 * Samples for TopQueriesQueryText ListByQuery.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/GetQueryTextMin.json
     */
    /**
     * Sample code: Do not include query text.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void doNotIncludeQueryText(com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getTopQueriesQueryTexts().listByQuery("Default-SQL-Group", "testsvr", "TestDB", "42",
            null, com.azure.core.util.Context.NONE);
    }
}
