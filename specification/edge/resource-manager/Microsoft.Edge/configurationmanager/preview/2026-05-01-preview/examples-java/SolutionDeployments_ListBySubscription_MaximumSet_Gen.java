
/**
 * Samples for SolutionDeployments List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-05-01-preview/SolutionDeployments_ListBySubscription_MaximumSet_Gen.json
     */
    /**
     * Sample code: SolutionDeployments_ListBySubscription_MaximumSet.
     * 
     * @param manager Entry point to WorkloadOrchestrationManager.
     */
    public static void solutionDeploymentsListBySubscriptionMaximumSet(
        com.azure.resourcemanager.workloadorchestration.WorkloadOrchestrationManager manager) {
        manager.solutionDeployments().list(com.azure.core.util.Context.NONE);
    }
}
