
/**
 * Samples for DomainTopics Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/DomainTopics_Delete.json
     */
    /**
     * Sample code: DomainTopics_Delete.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void domainTopicsDelete(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.domainTopics().delete("examplerg", "exampledomain1", "exampledomaintopic1",
            com.azure.core.util.Context.NONE);
    }
}
