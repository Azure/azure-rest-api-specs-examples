
import com.azure.resourcemanager.sphere.models.ImageProperties;

/**
 * Samples for Images CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2024-04-01/PutImage.json
     */
    /**
     * Sample code: Image_CreateOrUpdate.
     * 
     * @param manager Entry point to AzureSphereManager.
     */
    public static void imageCreateOrUpdate(com.azure.resourcemanager.sphere.AzureSphereManager manager) {
        manager.images().define("00000000-0000-0000-0000-000000000000")
            .withExistingCatalog("MyResourceGroup1", "MyCatalog1")
            .withProperties(new ImageProperties().withImage("bXliYXNlNjRzdHJpbmc=")).create();
    }
}
