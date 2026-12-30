
/**
 * Samples for TopQueryStatistics ListByQuery.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/GetQueryStatistics.json
     */
    /**
     * Sample code: Obtain query execution statistics.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void obtainQueryExecutionStatistics(com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getTopQueryStatistics().listByQuery("Default-SQL-Group", "testsvr", "TestDB", "42",
            com.azure.core.util.Context.NONE);
    }
}
