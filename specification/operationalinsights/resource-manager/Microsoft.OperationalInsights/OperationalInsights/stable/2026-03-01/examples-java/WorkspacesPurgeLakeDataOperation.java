
/**
 * Samples for WorkspacePurge GetPurgeStatus.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-03-01/WorkspacesPurgeLakeDataOperation.json
     */
    /**
     * Sample code: WorkspacePurgeLakeDataOperation.
     * 
     * @param manager Entry point to LogAnalyticsManager.
     */
    public static void
        workspacePurgeLakeDataOperation(com.azure.resourcemanager.loganalytics.LogAnalyticsManager manager) {
        manager.workspacePurges().getPurgeStatusWithResponse("OIAutoRest5123", "aztest5048",
            "purgelakedata-7d7cf277-9113-4ab3-8359-d0364b74d01d", com.azure.core.util.Context.NONE);
    }
}
