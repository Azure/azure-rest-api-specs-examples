
import com.azure.resourcemanager.datatransfer.models.Pipeline;

/**
 * Samples for Pipelines Update.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-29-preview/patchPipeline.json
     */
    /**
     * Sample code: Updates the pipeline resource.
     * 
     * @param manager Entry point to DataTransferManager.
     */
    public static void updatesThePipelineResource(com.azure.resourcemanager.datatransfer.DataTransferManager manager) {
        Pipeline resource = manager.pipelines()
            .getByResourceGroupWithResponse("testRG", "testPipeline", com.azure.core.util.Context.NONE).getValue();
        resource.update().apply();
    }
}
