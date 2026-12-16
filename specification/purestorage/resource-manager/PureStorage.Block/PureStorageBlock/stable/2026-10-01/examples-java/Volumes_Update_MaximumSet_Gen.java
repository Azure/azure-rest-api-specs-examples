
import com.azure.resourcemanager.purestorageblock.models.Volume;
import com.azure.resourcemanager.purestorageblock.models.VolumeUpdateProperties;

/**
 * Samples for Volumes Update.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/Volumes_Update_MaximumSet_Gen.json
     */
    /**
     * Sample code: Volumes_Update.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void volumesUpdate(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        Volume resource = manager.volumes().getWithResponse("rgpurestorage", "storagepool-01", "volumegroup-01",
            "volume-01", com.azure.core.util.Context.NONE).getValue();
        resource.update().withProperties(new VolumeUpdateProperties().withProvisionedSize(21474836480L)).apply();
    }
}
