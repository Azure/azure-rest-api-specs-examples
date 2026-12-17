
/**
 * Samples for MonitorTagRules ListByMonitor.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-21-preview/MonitorTagRules_ListByMonitor_MaximumSet_Gen.json
     */
    /**
     * Sample code: MonitorTagRules_ListByMonitor_MaximumSet.
     * 
     * @param manager Entry point to ConfluentManager.
     */
    public static void
        monitorTagRulesListByMonitorMaximumSet(com.azure.resourcemanager.confluent.ConfluentManager manager) {
        manager.monitorTagRules().listByMonitor("rgconfluent", "myOrganization", "productionLogs",
            com.azure.core.util.Context.NONE);
    }
}
