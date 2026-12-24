
/**
 * Samples for Domains Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/Domains_Delete.json
     */
    /**
     * Sample code: Domains_Delete.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void domainsDelete(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.domains().delete("examplerg", "exampledomain1", com.azure.core.util.Context.NONE);
    }
}
