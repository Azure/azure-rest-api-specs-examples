
/**
 * Samples for SolutionDeployments Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-05-01-preview/SolutionDeployments_Delete_MaximumSet_Gen.json
     */
    /**
     * Sample code: SolutionDeployments_Delete_MaximumSet.
     * 
     * @param manager Entry point to WorkloadOrchestrationManager.
     */
    public static void solutionDeploymentsDeleteMaximumSet(
        com.azure.resourcemanager.workloadorchestration.WorkloadOrchestrationManager manager) {
        manager.solutionDeployments().delete("rgconfigurationmanager", "abcdef", com.azure.core.util.Context.NONE);
    }
}
