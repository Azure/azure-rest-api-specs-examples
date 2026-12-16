
import com.azure.resourcemanager.advisor.fluent.models.ConfigDataInner;
import com.azure.resourcemanager.advisor.models.Category;
import com.azure.resourcemanager.advisor.models.ConfigurationName;
import com.azure.resourcemanager.advisor.models.CpuThreshold;
import com.azure.resourcemanager.advisor.models.DigestConfig;
import com.azure.resourcemanager.advisor.models.DigestConfigState;
import com.azure.resourcemanager.advisor.models.DurationModel;
import java.util.Arrays;

/**
 * Samples for Configurations CreateInSubscription.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/CreateConfiguration_CreateInSubscription.json
     */
    /**
     * Sample code: PutConfigurations.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void putConfigurations(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.configurations().createInSubscriptionWithResponse(ConfigurationName.DEFAULT, new ConfigDataInner()
            .withExclude(true).withLowCpuThreshold(CpuThreshold.FIVE).withDuration(DurationModel.SEVEN)
            .withDigests(Arrays.asList(new DigestConfig().withName("digestConfigName").withActionGroupResourceId(
                "/subscriptions/58c3f667-7a62-4bfd-a658-846493e9a493/resourceGroups/resourceGroup/providers/microsoft.insights/actionGroups/actionGroupName")
                .withFrequency(30)
                .withCategories(Arrays.asList(Category.HIGH_AVAILABILITY, Category.SECURITY, Category.PERFORMANCE,
                    Category.COST, Category.OPERATIONAL_EXCELLENCE))
                .withLanguage("en").withState(DigestConfigState.ACTIVE))),
            com.azure.core.util.Context.NONE);
    }
}
