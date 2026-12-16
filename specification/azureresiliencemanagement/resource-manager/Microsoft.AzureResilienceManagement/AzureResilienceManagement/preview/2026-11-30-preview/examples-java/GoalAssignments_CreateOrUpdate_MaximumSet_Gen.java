
import com.azure.resourcemanager.resiliencemanagement.fluent.models.GoalAssignmentInner;
import com.azure.resourcemanager.resiliencemanagement.models.GoalAssignmentProperties;
import com.azure.resourcemanager.resiliencemanagement.models.IsoDuration;
import com.azure.resourcemanager.resiliencemanagement.models.RegionalObjectives;
import com.azure.resourcemanager.resiliencemanagement.models.ServiceLevelResource;
import java.util.Arrays;

/**
 * Samples for GoalAssignments CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-30-preview/GoalAssignments_CreateOrUpdate_MaximumSet_Gen.json
     */
    /**
     * Sample code: GoalAssignments_CreateOrUpdate_MaximumSet.
     * 
     * @param manager Entry point to ResilienceManagementManager.
     */
    public static void goalAssignmentsCreateOrUpdateMaximumSet(
        com.azure.resourcemanager.resiliencemanagement.ResilienceManagementManager manager) {
        manager.goalAssignments().createOrUpdate("sg1", "ga1",
            new GoalAssignmentInner().withProperties(new GoalAssignmentProperties().withRequireZonalResiliency(true)
                .withRequireRegionalResiliency(true)
                .withRegionalObjectives(new RegionalObjectives().withTargetRecoveryPointObjective(IsoDuration.PT15M)
                    .withTargetRecoveryTimeObjective(IsoDuration.PT1H))
                .withServiceLevelResources(Arrays.asList(new ServiceLevelResource().withServiceLevelIndicatorResourceId(
                    "/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/MyResourceGroup/providers/Microsoft.Compute/virtualMachines/MyVirtualMachine")))),
            com.azure.core.util.Context.NONE);
    }
}
