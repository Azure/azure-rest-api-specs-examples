
/**
 * Samples for CaCertificates Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/CaCertificates_Get.json
     */
    /**
     * Sample code: CaCertificates_Get.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void caCertificatesGet(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.caCertificates().getWithResponse("examplerg", "exampleNamespaceName1", "exampleCACertificateName1",
            com.azure.core.util.Context.NONE);
    }
}
