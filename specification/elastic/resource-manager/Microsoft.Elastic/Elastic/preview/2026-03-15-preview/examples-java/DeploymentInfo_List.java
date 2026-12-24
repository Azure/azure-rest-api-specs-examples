
/**
 * Samples for DeploymentInfo List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-03-15-preview/DeploymentInfo_List.json
     */
    /**
     * Sample code: DeploymentInfo_List.
     * 
     * @param manager Entry point to ElasticManager.
     */
    public static void deploymentInfoList(com.azure.resourcemanager.elastic.ElasticManager manager) {
        manager.deploymentInfoes().listWithResponse("myResourceGroup", "myMonitor", com.azure.core.util.Context.NONE);
    }
}
