
/**
 * Samples for MonitorTagRules Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-21-preview/MonitorTagRules_Delete_MaximumSet_Gen.json
     */
    /**
     * Sample code: MonitorTagRules_Delete_MaximumSet.
     * 
     * @param manager Entry point to ConfluentManager.
     */
    public static void monitorTagRulesDeleteMaximumSet(com.azure.resourcemanager.confluent.ConfluentManager manager) {
        manager.monitorTagRules().deleteWithResponse("rgconfluent", "myOrganization", "productionLogs", "logRules",
            com.azure.core.util.Context.NONE);
    }
}
