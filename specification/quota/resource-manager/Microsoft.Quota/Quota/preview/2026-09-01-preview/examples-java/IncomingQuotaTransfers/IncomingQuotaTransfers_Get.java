
/**
 * Samples for IncomingQuotaTransfers Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/IncomingQuotaTransfers/IncomingQuotaTransfers_Get.json
     */
    /**
     * Sample code: IncomingQuotaTransfers_Get.
     * 
     * @param manager Entry point to QuotaManager.
     */
    public static void incomingQuotaTransfersGet(com.azure.resourcemanager.quota.QuotaManager manager) {
        manager.incomingQuotaTransfers().getWithResponse("Microsoft.Compute", "eastus",
            "12345678-1234-1234-1234-1234567890ab", com.azure.core.util.Context.NONE);
    }
}
