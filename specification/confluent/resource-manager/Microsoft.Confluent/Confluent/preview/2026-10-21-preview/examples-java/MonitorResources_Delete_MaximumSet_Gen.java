
/**
 * Samples for MonitorResources Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-21-preview/MonitorResources_Delete_MaximumSet_Gen.json
     */
    /**
     * Sample code: MonitorResources_Delete_MaximumSet.
     * 
     * @param manager Entry point to ConfluentManager.
     */
    public static void monitorResourcesDeleteMaximumSet(com.azure.resourcemanager.confluent.ConfluentManager manager) {
        manager.monitorResources().delete("rgconfluent", "myOrganization", "productionLogs",
            com.azure.core.util.Context.NONE);
    }
}
