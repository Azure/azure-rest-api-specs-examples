
/**
 * Samples for Configurations List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/ListConfigurations_ListBySubscription.json
     */
    /**
     * Sample code: GetConfigurations.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void getConfigurations(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.configurations().list(com.azure.core.util.Context.NONE);
    }
}
