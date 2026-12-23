
/**
 * Samples for IncomingQuotaTransfers List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/IncomingQuotaTransfers/IncomingQuotaTransfers_List.json
     */
    /**
     * Sample code: IncomingQuotaTransfers_List.
     * 
     * @param manager Entry point to QuotaManager.
     */
    public static void incomingQuotaTransfersList(com.azure.resourcemanager.quota.QuotaManager manager) {
        manager.incomingQuotaTransfers().list("Microsoft.Compute", "eastus", com.azure.core.util.Context.NONE);
    }
}
