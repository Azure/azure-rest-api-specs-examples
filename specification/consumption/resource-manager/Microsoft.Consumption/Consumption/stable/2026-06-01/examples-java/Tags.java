
/**
 * Samples for Tags Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/Tags.json
     */
    /**
     * Sample code: Tags_Get.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void tagsGet(com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.tags().getWithResponse("providers/Microsoft.CostManagement/billingAccounts/1234",
            com.azure.core.util.Context.NONE);
    }
}
