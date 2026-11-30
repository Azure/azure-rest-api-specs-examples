
/**
 * Samples for PriceSheet DownloadByBillingAccountPeriod.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/EAPriceSheetForBillingPeriod.json
     */
    /**
     * Sample code: EAPriceSheetForBillingPeriod.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void eAPriceSheetForBillingPeriod(com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.priceSheets().downloadByBillingAccountPeriod("0000000", "202305", com.azure.core.util.Context.NONE);
    }
}
