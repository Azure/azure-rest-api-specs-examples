
import com.azure.resourcemanager.batch.models.Pool;
import com.azure.resourcemanager.batch.models.PoolPatchProperties;
import com.azure.resourcemanager.batch.models.StartTask;

/**
 * Samples for Pool Update.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/PoolUpdate_RemoveStartTask.json
     */
    /**
     * Sample code: UpdatePool - Remove Start Task.
     * 
     * @param manager Entry point to BatchManager.
     */
    public static void updatePoolRemoveStartTask(com.azure.resourcemanager.batch.BatchManager manager) {
        Pool resource = manager.pools()
            .getWithResponse("default-azurebatch-japaneast", "sampleacct", "testpool", com.azure.core.util.Context.NONE)
            .getValue();
        resource.update().withProperties(new PoolPatchProperties().withStartTask(new StartTask())).apply();
    }
}
