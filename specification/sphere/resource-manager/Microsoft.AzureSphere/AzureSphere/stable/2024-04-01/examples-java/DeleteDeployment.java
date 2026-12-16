
/**
 * Samples for Deployments Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2024-04-01/DeleteDeployment.json
     */
    /**
     * Sample code: Deployments_Delete.
     * 
     * @param manager Entry point to AzureSphereManager.
     */
    public static void deploymentsDelete(com.azure.resourcemanager.sphere.AzureSphereManager manager) {
        manager.deployments().delete("MyResourceGroup1", "MyCatalog1", "MyProductName1", "DeviceGroupName1",
            "MyDeploymentName1", com.azure.core.util.Context.NONE);
    }
}
