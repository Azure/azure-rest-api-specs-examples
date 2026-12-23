
/**
 * Samples for SolutionDeployments ListByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-05-01-preview/SolutionDeployments_ListByResourceGroup_MaximumSet_Gen.json
     */
    /**
     * Sample code: SolutionDeployments_ListByResourceGroup_MaximumSet.
     * 
     * @param manager Entry point to WorkloadOrchestrationManager.
     */
    public static void solutionDeploymentsListByResourceGroupMaximumSet(
        com.azure.resourcemanager.workloadorchestration.WorkloadOrchestrationManager manager) {
        manager.solutionDeployments().listByResourceGroup("rgconfigurationmanager", com.azure.core.util.Context.NONE);
    }
}
