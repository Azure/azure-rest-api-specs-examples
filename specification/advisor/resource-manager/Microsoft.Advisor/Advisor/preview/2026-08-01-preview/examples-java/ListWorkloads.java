
/**
 * Samples for Workloads List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/ListWorkloads.json
     */
    /**
     * Sample code: GetWorkloads.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void getWorkloads(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.workloads().list(com.azure.core.util.Context.NONE);
    }
}
