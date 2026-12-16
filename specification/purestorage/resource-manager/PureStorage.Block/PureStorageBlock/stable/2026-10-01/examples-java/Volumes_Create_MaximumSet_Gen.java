
import com.azure.resourcemanager.purestorageblock.models.AzureVolumeProperties;
import com.azure.resourcemanager.purestorageblock.models.VolumeSourceType;

/**
 * Samples for Volumes Create.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/Volumes_Create_MaximumSet_Gen.json
     */
    /**
     * Sample code: Volumes_Create.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void volumesCreate(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.volumes().define("volume-01")
            .withExistingVolumeGroup("rgpurestorage", "storagepool-01", "volumegroup-01")
            .withProperties(new AzureVolumeProperties().withProvisionedSize(10737418240L).withSourceVolumeResourceId(
                "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/rgpurestorage/providers/PureStorage.Block/storagePools/storagepool-01/volumeGroups/volumegroup-01/volumes/source-volume")
                .withSourceType(VolumeSourceType.VOLUME))
            .create();
    }
}
