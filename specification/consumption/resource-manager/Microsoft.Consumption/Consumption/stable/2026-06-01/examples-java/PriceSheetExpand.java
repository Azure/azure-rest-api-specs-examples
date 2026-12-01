
/**
 * Samples for PriceSheet GetByBillingPeriod.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/PriceSheetExpand.json
     */
    /**
     * Sample code: PriceSheetExpand.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void priceSheetExpand(com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.priceSheets().getByBillingPeriodWithResponse("201801", "meterDetails", null, null,
            com.azure.core.util.Context.NONE);
    }
}
