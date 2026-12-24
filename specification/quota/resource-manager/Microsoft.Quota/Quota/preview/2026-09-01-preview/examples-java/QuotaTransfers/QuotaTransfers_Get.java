
/**
 * Samples for QuotaTransfers Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/QuotaTransfers/QuotaTransfers_Get.json
     */
    /**
     * Sample code: QuotaTransfers_Get.
     * 
     * @param manager Entry point to QuotaManager.
     */
    public static void quotaTransfersGet(com.azure.resourcemanager.quota.QuotaManager manager) {
        manager.quotaTransfers().getWithResponse("Microsoft.Compute", "eastus", "compute-stdDv5-uplift-101",
            com.azure.core.util.Context.NONE);
    }
}
