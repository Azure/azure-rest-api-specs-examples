
import com.azure.resourcemanager.resiliencemanagement.fluent.models.RecoveryPlanInner;
import com.azure.resourcemanager.resiliencemanagement.models.CyberResiliencyPlanProperties;
import com.azure.resourcemanager.resiliencemanagement.models.RecoveryPlanProperties;
import com.azure.resourcemanager.resiliencemanagement.models.TargetEnvironment;
import java.util.Arrays;
import java.util.HashMap;
import java.util.Map;

/**
 * Samples for RecoveryPlans Update.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-30-preview/RecoveryPlans_Update_CyberRecovery.json
     */
    /**
     * Sample code: RecoveryPlans_Update_CyberRecovery.
     * 
     * @param manager Entry point to ResilienceManagementManager.
     */
    public static void recoveryPlansUpdateCyberRecovery(
        com.azure.resourcemanager.resiliencemanagement.ResilienceManagementManager manager) {
        manager.recoveryPlans().update("contoso-service-group", "cyber-plan",
            new RecoveryPlanInner().withProperties(
                new RecoveryPlanProperties().withPlanDescription("Updated cyber plan").withResiliencyPlanProperties(
                    new CyberResiliencyPlanProperties().withTargetEnvironment(new TargetEnvironment()
                        .withTargetSubscriptionIds(Arrays.asList("12345678-1234-1234-1234-123456789012"))
                        .withTargetLocations(Arrays.asList("eastus2"))))),
            com.azure.core.util.Context.NONE);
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
