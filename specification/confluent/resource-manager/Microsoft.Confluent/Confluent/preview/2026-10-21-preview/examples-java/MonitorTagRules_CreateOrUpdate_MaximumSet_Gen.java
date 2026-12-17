
import com.azure.resourcemanager.confluent.models.FilteringTag;
import com.azure.resourcemanager.confluent.models.LogRules;
import com.azure.resourcemanager.confluent.models.MonitorTagRuleProperties;
import com.azure.resourcemanager.confluent.models.TagAction;
import java.util.Arrays;

/**
 * Samples for MonitorTagRules CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-21-preview/MonitorTagRules_CreateOrUpdate_MaximumSet_Gen.json
     */
    /**
     * Sample code: MonitorTagRules_CreateOrUpdate_MaximumSet.
     * 
     * @param manager Entry point to ConfluentManager.
     */
    public static void
        monitorTagRulesCreateOrUpdateMaximumSet(com.azure.resourcemanager.confluent.ConfluentManager manager) {
        manager.monitorTagRules().define("logRules")
            .withExistingMonitor("rgconfluent", "myOrganization", "productionLogs")
            .withProperties(new MonitorTagRuleProperties().withLogRules(new LogRules().withSendAadLogs(true)
                .withSendSubscriptionLogs(true).withSendActivityLogs(true)
                .withFilteringTags(Arrays.asList(
                    new FilteringTag().withName("environment").withValue("production").withAction(TagAction.INCLUDE),
                    new FilteringTag().withName("dataClassification").withValue("restricted")
                        .withAction(TagAction.EXCLUDE)))))
            .create();
    }
}
