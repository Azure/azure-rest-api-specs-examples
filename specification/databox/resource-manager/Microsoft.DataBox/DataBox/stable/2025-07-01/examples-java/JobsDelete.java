
/**
 * Samples for Jobs Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2025-07-01/JobsDelete.json
     */
    /**
     * Sample code: JobsDelete.
     * 
     * @param manager Entry point to DataBoxManager.
     */
    public static void jobsDelete(com.azure.resourcemanager.databox.DataBoxManager manager) {
        manager.jobs().delete("YourResourceGroupName", "TestJobName1", com.azure.core.util.Context.NONE);
    }
}
