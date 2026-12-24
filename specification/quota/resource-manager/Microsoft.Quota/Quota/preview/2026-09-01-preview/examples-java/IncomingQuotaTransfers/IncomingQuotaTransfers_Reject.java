
import com.azure.resourcemanager.quota.models.IncomingQuotaTransferRejectRequest;

/**
 * Samples for IncomingQuotaTransfers Reject.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/IncomingQuotaTransfers/IncomingQuotaTransfers_Reject.json
     */
    /**
     * Sample code: IncomingQuotaTransfers_Reject.
     * 
     * @param manager Entry point to QuotaManager.
     */
    public static void incomingQuotaTransfersReject(com.azure.resourcemanager.quota.QuotaManager manager) {
        manager.incomingQuotaTransfers().rejectWithResponse("Microsoft.Compute", "eastus",
            "12345678-1234-1234-1234-1234567890ab", "abc123",
            new IncomingQuotaTransferRejectRequest().withReason("Recipient capacity already satisfied."),
            com.azure.core.util.Context.NONE);
    }
}
