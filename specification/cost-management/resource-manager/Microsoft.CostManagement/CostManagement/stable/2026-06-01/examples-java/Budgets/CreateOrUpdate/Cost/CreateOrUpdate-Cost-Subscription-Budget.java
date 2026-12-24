
import com.azure.resourcemanager.costmanagement.models.BudgetComparisonExpression;
import com.azure.resourcemanager.costmanagement.models.BudgetFilter;
import com.azure.resourcemanager.costmanagement.models.BudgetFilterProperties;
import com.azure.resourcemanager.costmanagement.models.BudgetNotificationOperatorType;
import com.azure.resourcemanager.costmanagement.models.BudgetOperatorType;
import com.azure.resourcemanager.costmanagement.models.BudgetTimePeriod;
import com.azure.resourcemanager.costmanagement.models.CategoryType;
import com.azure.resourcemanager.costmanagement.models.CultureCode;
import com.azure.resourcemanager.costmanagement.models.Notification;
import com.azure.resourcemanager.costmanagement.models.ThresholdType;
import com.azure.resourcemanager.costmanagement.models.TimeGrainType;
import java.time.OffsetDateTime;
import java.util.Arrays;
import java.util.HashMap;
import java.util.Map;

/**
 * Samples for Budgets CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/Budgets/CreateOrUpdate/Cost/CreateOrUpdate-Cost-Subscription-Budget.json
     */
    /**
     * Sample code: CreateOrUpdate-Cost-Subscription-Budget.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        createOrUpdateCostSubscriptionBudget(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.budgets().define("TestBudget").withExistingScope("subscriptions/00000000-0000-0000-0000-000000000000")
            .withETag("\"1d34d016a593709\"").withCategory(CategoryType.COST).withAmount(100.65D)
            .withTimeGrain(TimeGrainType.MONTHLY)
            .withTimePeriod(new BudgetTimePeriod().withStartDate(OffsetDateTime.parse("2023-04-01T00:00:00Z"))
                .withEndDate(OffsetDateTime.parse("2024-10-31T00:00:00Z")))
            .withFilter(new BudgetFilter().withAnd(Arrays.asList(
                new BudgetFilterProperties().withDimensions(new BudgetComparisonExpression().withName("ResourceId")
                    .withOperator(BudgetOperatorType.IN)
                    .withValues(Arrays.asList(
                        "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/MYDEVTESTRG/providers/Microsoft.Compute/virtualMachines/MSVM2",
                        "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/MYDEVTESTRG/providers/Microsoft.Compute/virtualMachines/platformcloudplatformGeneric1"))),
                new BudgetFilterProperties().withTags(new BudgetComparisonExpression().withName("category")
                    .withOperator(BudgetOperatorType.IN).withValues(Arrays.asList("Dev", "Prod"))),
                new BudgetFilterProperties().withTags(new BudgetComparisonExpression().withName("department")
                    .withOperator(BudgetOperatorType.IN).withValues(Arrays.asList("engineering", "sales"))))))
            .withNotifications(mapOf("Actual_GreaterThan_80_Percent", new Notification().withEnabled(true)
                .withOperator(BudgetNotificationOperatorType.GREATER_THAN).withThreshold(80.0)
                .withContactEmails(Arrays.asList("johndoe@contoso.com", "janesmith@contoso.com"))
                .withContactRoles(Arrays.asList("Contributor", "Reader"))
                .withContactGroups(Arrays.asList(
                    "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/MYDEVTESTRG/providers/microsoft.insights/actionGroups/SampleActionGroup"))
                .withThresholdType(ThresholdType.ACTUAL).withLocale(CultureCode.EN_US)))
            .create();
    }

    // Use "Map.of" if available
    @SuppressWarnings("unchecked")
    private static <T> Map<String, T> mapOf(Object... inputs) {
        Map<String, T> map = new HashMap<>();
        for (int i = 0; i < inputs.length; i += 2) {
            String key = (String) inputs[i];
            T value = (T) inputs[i + 1];
            map.put(key, value);
        }
        return map;
    }
}
