
import com.azure.core.util.BinaryData;
import com.azure.resourcemanager.advisor.models.PredictionRequest;
import com.azure.resourcemanager.advisor.models.PredictionType;
import java.nio.charset.StandardCharsets;

/**
 * Samples for ResourceProvider Predict.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/Predict.json
     */
    /**
     * Sample code: Predict.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void predict(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.resourceProviders().predictWithResponse(new PredictionRequest()
            .withPredictionType(PredictionType.PREDICTIVE_RIGHTSIZING)
            .withExtendedProperties(BinaryData.fromBytes(
                "{region=CentralUS, deploymentType=Linux_IaaS_Software_Store, sku=Standard_Dv4, type=iaas, numberOfInstances=10}"
                    .getBytes(StandardCharsets.UTF_8))),
            com.azure.core.util.Context.NONE);
    }
}
