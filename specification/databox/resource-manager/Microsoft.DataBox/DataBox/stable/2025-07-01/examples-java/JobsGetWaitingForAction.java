
/**
 * Samples for Jobs GetByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2025-07-01/JobsGetWaitingForAction.json
     */
    /**
     * Sample code: JobsGetWaitingForAction.
     * 
     * @param manager Entry point to DataBoxManager.
     */
    public static void jobsGetWaitingForAction(com.azure.resourcemanager.databox.DataBoxManager manager) {
        manager.jobs().getByResourceGroupWithResponse("YourResourceGroupName", "TestJobName1", "details",
            com.azure.core.util.Context.NONE);
    }
}
