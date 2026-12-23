
/**
 * Samples for SolutionDeployments GetByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-05-01-preview/SolutionDeployments_Get_MaximumSet_Gen.json
     */
    /**
     * Sample code: SolutionDeployments_Get_MaximumSet.
     * 
     * @param manager Entry point to WorkloadOrchestrationManager.
     */
    public static void solutionDeploymentsGetMaximumSet(
        com.azure.resourcemanager.workloadorchestration.WorkloadOrchestrationManager manager) {
        manager.solutionDeployments().getByResourceGroupWithResponse("rgconfigurationmanager", "nhlqmzheqzagkdztldtqj",
            com.azure.core.util.Context.NONE);
    }
}
