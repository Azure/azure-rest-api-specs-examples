
/**
 * Samples for QuotaTransfers Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/QuotaTransfers/QuotaTransfers_Delete.json
     */
    /**
     * Sample code: QuotaTransfers_Delete.
     * 
     * @param manager Entry point to QuotaManager.
     */
    public static void quotaTransfersDelete(com.azure.resourcemanager.quota.QuotaManager manager) {
        manager.quotaTransfers().deleteWithResponse("Microsoft.Compute", "eastus", "compute-stdDv5-uplift-101",
            com.azure.core.util.Context.NONE);
    }
}
