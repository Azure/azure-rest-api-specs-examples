
/**
 * Samples for PriceSheet DownloadByBillingAccount.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/EAPriceSheetForBillingPeriod.json
     */
    /**
     * Sample code: EAPriceSheetForBillingPeriod.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        eAPriceSheetForBillingPeriod(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.priceSheets().downloadByBillingAccount("0000000", "202311", com.azure.core.util.Context.NONE);
    }
}
