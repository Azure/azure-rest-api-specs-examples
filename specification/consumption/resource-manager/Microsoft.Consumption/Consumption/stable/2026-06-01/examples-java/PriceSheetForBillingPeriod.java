
/**
 * Samples for PriceSheet GetByBillingPeriod.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/PriceSheetForBillingPeriod.json
     */
    /**
     * Sample code: PriceSheetForBillingPeriod.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void priceSheetForBillingPeriod(com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.priceSheets().getByBillingPeriodWithResponse("201801", null, null, null,
            com.azure.core.util.Context.NONE);
    }
}
