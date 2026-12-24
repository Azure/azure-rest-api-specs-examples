
import com.azure.resourcemanager.quota.models.QuotaTransferCancelRequest;

/**
 * Samples for QuotaTransfers Cancel.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/QuotaTransfers/QuotaTransfers_Cancel.json
     */
    /**
     * Sample code: QuotaTransfers_Cancel.
     * 
     * @param manager Entry point to QuotaManager.
     */
    public static void quotaTransfersCancel(com.azure.resourcemanager.quota.QuotaManager manager) {
        manager.quotaTransfers().cancelWithResponse("Microsoft.Compute", "eastus", "compute-stdDv5-uplift-101",
            new QuotaTransferCancelRequest().withReason("Donor changed plans before recipient acted."),
            com.azure.core.util.Context.NONE);
    }
}
