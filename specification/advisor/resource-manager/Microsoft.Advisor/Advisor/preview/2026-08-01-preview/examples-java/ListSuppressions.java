
/**
 * Samples for Suppressions List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/ListSuppressions.json
     */
    /**
     * Sample code: ListSuppressions.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void listSuppressions(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.suppressions().list(null, null, com.azure.core.util.Context.NONE);
    }
}
