
/**
 * Samples for DomainTopics ListByDomain.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/DomainTopics_ListByDomain.json
     */
    /**
     * Sample code: DomainTopics_ListByDomain.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void domainTopicsListByDomain(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.domainTopics().listByDomain("examplerg", "exampledomain2", null, null,
            com.azure.core.util.Context.NONE);
    }
}
