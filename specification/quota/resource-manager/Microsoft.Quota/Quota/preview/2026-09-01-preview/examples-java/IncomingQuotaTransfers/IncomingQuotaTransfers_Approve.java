
import com.azure.resourcemanager.quota.models.IncomingQuotaTransferApproveRequest;

/**
 * Samples for IncomingQuotaTransfers Approve.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/IncomingQuotaTransfers/IncomingQuotaTransfers_Approve.json
     */
    /**
     * Sample code: IncomingQuotaTransfers_Approve.
     * 
     * @param manager Entry point to QuotaManager.
     */
    public static void incomingQuotaTransfersApprove(com.azure.resourcemanager.quota.QuotaManager manager) {
        manager.incomingQuotaTransfers().approve("Microsoft.Compute", "eastus", "12345678-1234-1234-1234-1234567890ab",
            "abc123", new IncomingQuotaTransferApproveRequest().withComment("Approved by capacity team."),
            com.azure.core.util.Context.NONE);
    }
}
