
import com.azure.resourcemanager.servicefabricmanagedclusters.models.ReimageAllDisksParameters;
import java.util.Arrays;

/**
 * Samples for NodeTypes ReimageAllDisks.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/ReimageAllDisks_example.json
     */
    /**
     * Sample code: Reimage all disks on a node.
     * 
     * @param manager Entry point to ServiceFabricManagedClustersManager.
     */
    public static void reimageAllDisksOnANode(
        com.azure.resourcemanager.servicefabricmanagedclusters.ServiceFabricManagedClustersManager manager) {
        manager.nodeTypes().reimageAllDisks("resRg", "myCluster", "BE",
            new ReimageAllDisksParameters().withNodes(Arrays.asList("BE_0")).withForce(false),
            com.azure.core.util.Context.NONE);
    }
}
