
/**
 * Samples for PriceSheet Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/PriceSheet.json
     */
    /**
     * Sample code: PriceSheet.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void priceSheet(com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.priceSheets().getWithResponse(null, null, null, com.azure.core.util.Context.NONE);
    }
}
