
import com.azure.resourcemanager.databox.models.CancellationReason;

/**
 * Samples for Jobs Cancel.
 */
public final class Main {
    /*
     * x-ms-original-file: 2025-07-01/JobsCancelPost.json
     */
    /**
     * Sample code: JobsCancelPost.
     * 
     * @param manager Entry point to DataBoxManager.
     */
    public static void jobsCancelPost(com.azure.resourcemanager.databox.DataBoxManager manager) {
        manager.jobs().cancelWithResponse("YourResourceGroupName", "TestJobName1",
            new CancellationReason().withReason("CancelTest"), com.azure.core.util.Context.NONE);
    }
}
