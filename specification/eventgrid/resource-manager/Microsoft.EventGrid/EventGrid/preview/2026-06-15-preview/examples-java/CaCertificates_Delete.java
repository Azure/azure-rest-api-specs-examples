
/**
 * Samples for CaCertificates Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/CaCertificates_Delete.json
     */
    /**
     * Sample code: CaCertificates_Delete.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void caCertificatesDelete(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.caCertificates().delete("examplerg", "exampleNamespaceName1", "exampleCACertificateName1",
            com.azure.core.util.Context.NONE);
    }
}
