
/**
 * Samples for QuotaTransfers List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/QuotaTransfers/QuotaTransfers_List.json
     */
    /**
     * Sample code: QuotaTransfers_List.
     * 
     * @param manager Entry point to QuotaManager.
     */
    public static void quotaTransfersList(com.azure.resourcemanager.quota.QuotaManager manager) {
        manager.quotaTransfers().list("Microsoft.Compute", "eastus", com.azure.core.util.Context.NONE);
    }
}
