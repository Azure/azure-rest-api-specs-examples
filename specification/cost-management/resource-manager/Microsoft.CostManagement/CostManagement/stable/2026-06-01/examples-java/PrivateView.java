
/**
 * Samples for Views Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/PrivateView.json
     */
    /**
     * Sample code: PrivateView.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void privateView(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.views().getWithResponse("swaggerExample", com.azure.core.util.Context.NONE);
    }
}
