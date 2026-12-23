
/**
 * Samples for DomainTopics CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/DomainTopics_CreateOrUpdate.json
     */
    /**
     * Sample code: DomainTopics_CreateOrUpdate.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void domainTopicsCreateOrUpdate(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.domainTopics().createOrUpdate("examplerg", "exampledomain1", "exampledomaintopic1",
            com.azure.core.util.Context.NONE);
    }
}
