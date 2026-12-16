
import com.azure.resourcemanager.confluent.models.MonitorTagRuleProperties;

/**
 * Samples for MonitorTagRules CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-21-preview/MonitorTagRules_CreateOrUpdate_MinimumSet_Gen.json
     */
    /**
     * Sample code: MonitorTagRules_CreateOrUpdate_MinimumSet.
     * 
     * @param manager Entry point to ConfluentManager.
     */
    public static void
        monitorTagRulesCreateOrUpdateMinimumSet(com.azure.resourcemanager.confluent.ConfluentManager manager) {
        manager.monitorTagRules().define("logRules")
            .withExistingMonitor("rgconfluent", "myOrganization", "productionLogs")
            .withProperties(new MonitorTagRuleProperties()).create();
    }
}
