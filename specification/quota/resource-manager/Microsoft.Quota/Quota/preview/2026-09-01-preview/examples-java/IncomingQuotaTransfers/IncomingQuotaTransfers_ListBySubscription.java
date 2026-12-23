
/**
 * Samples for IncomingQuotaTransfers ListBySubscription.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/IncomingQuotaTransfers/IncomingQuotaTransfers_ListBySubscription.json
     */
    /**
     * Sample code: IncomingQuotaTransfers_ListBySubscription.
     * 
     * @param manager Entry point to QuotaManager.
     */
    public static void incomingQuotaTransfersListBySubscription(com.azure.resourcemanager.quota.QuotaManager manager) {
        manager.incomingQuotaTransfers().listBySubscription(com.azure.core.util.Context.NONE);
    }
}
