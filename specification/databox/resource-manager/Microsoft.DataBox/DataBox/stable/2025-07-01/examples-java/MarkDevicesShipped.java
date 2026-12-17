
import com.azure.resourcemanager.databox.models.MarkDevicesShippedRequest;
import com.azure.resourcemanager.databox.models.PackageCarrierInfo;

/**
 * Samples for Jobs MarkDevicesShipped.
 */
public final class Main {
    /*
     * x-ms-original-file: 2025-07-01/MarkDevicesShipped.json
     */
    /**
     * Sample code: MarkDevicesShipped.
     * 
     * @param manager Entry point to DataBoxManager.
     */
    public static void markDevicesShipped(com.azure.resourcemanager.databox.DataBoxManager manager) {
        manager.jobs().markDevicesShippedWithResponse("TestJobName1", "YourResourceGroupName",
            new MarkDevicesShippedRequest().withDeliverToDcPackageDetails(
                new PackageCarrierInfo().withCarrierName("testCarrier").withTrackingId("000000")),
            com.azure.core.util.Context.NONE);
    }
}
