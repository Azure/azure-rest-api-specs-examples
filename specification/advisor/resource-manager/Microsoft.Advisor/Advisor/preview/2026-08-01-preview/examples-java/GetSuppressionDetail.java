
/**
 * Samples for Suppressions Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/GetSuppressionDetail.json
     */
    /**
     * Sample code: GetSuppressionDetail.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void getSuppressionDetail(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.suppressions().getWithResponse("resourceUri",
            "2e7c72b2d7987ec224a1ebae03398b0fbdaa9a5a6a762e6fcf1c806599744b45",
            "2e7c72b2d7987ec224a1ebae03398b0fbdaa9a5a6a762e6fcf1c806599744b87", com.azure.core.util.Context.NONE);
    }
}
