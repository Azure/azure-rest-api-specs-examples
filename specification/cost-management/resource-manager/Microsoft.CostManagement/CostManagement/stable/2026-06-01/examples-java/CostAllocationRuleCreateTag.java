
import com.azure.resourcemanager.costmanagement.fluent.models.CostAllocationRuleDefinitionInner;
import com.azure.resourcemanager.costmanagement.models.CostAllocationPolicyType;
import com.azure.resourcemanager.costmanagement.models.CostAllocationProportion;
import com.azure.resourcemanager.costmanagement.models.CostAllocationResourceType;
import com.azure.resourcemanager.costmanagement.models.CostAllocationRuleDetails;
import com.azure.resourcemanager.costmanagement.models.CostAllocationRuleProperties;
import com.azure.resourcemanager.costmanagement.models.RuleStatus;
import com.azure.resourcemanager.costmanagement.models.SourceCostAllocationResource;
import com.azure.resourcemanager.costmanagement.models.TargetCostAllocationResource;
import java.util.Arrays;

/**
 * Samples for CostAllocationRules CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/CostAllocationRuleCreateTag.json
     */
    /**
     * Sample code: CostAllocationRulesCreateTag.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        costAllocationRulesCreateTag(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.costAllocationRules().createOrUpdateWithResponse("100", "testRule",
            new CostAllocationRuleDefinitionInner()
                .withProperties(new CostAllocationRuleProperties().withDescription("This is a testRule")
                    .withDetails(new CostAllocationRuleDetails()
                        .withSourceResources(Arrays
                            .asList(new SourceCostAllocationResource().withResourceType(CostAllocationResourceType.TAG)
                                .withName("category").withValues(Arrays.asList("devops"))))
                        .withTargetResources(Arrays.asList(new TargetCostAllocationResource()
                            .withResourceType(CostAllocationResourceType.DIMENSION).withName("ResourceGroupName")
                            .withValues(Arrays.asList(
                                new CostAllocationProportion().withName("destinationRG").withPercentage(33.33),
                                new CostAllocationProportion().withName("destinationRG2").withPercentage(33.33),
                                new CostAllocationProportion().withName("destinationRG3").withPercentage(33.34)))
                            .withPolicyType(CostAllocationPolicyType.FIXED_PROPORTION))))
                    .withStatus(RuleStatus.ACTIVE)),
            com.azure.core.util.Context.NONE);
    }
}
