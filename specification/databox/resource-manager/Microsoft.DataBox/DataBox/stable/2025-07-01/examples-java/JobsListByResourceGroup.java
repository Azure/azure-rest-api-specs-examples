
/**
 * Samples for Jobs ListByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2025-07-01/JobsListByResourceGroup.json
     */
    /**
     * Sample code: JobsListByResourceGroup.
     * 
     * @param manager Entry point to DataBoxManager.
     */
    public static void jobsListByResourceGroup(com.azure.resourcemanager.databox.DataBoxManager manager) {
        manager.jobs().listByResourceGroup("YourResourceGroupName", null, com.azure.core.util.Context.NONE);
    }
}
