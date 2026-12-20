const { ComputeRecommenderManagementClient } = require("@azure/arm-computerecommender");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to generates placement scores for Spot VM skus.
 *
 * @summary generates placement scores for Spot VM skus.
 * x-ms-original-file: 2026-12-05/GenerateSpotPlacementScoresWithSpotPlusPriority.json
 */
async function returnsSpotPlusVMPlacementScoresForGivenConfigurations() {
  const credential = new DefaultAzureCredential();
  const subscriptionId = "00000000-0000-0000-0000-000000000000";
  const client = new ComputeRecommenderManagementClient(credential, subscriptionId);
  const result = await client.spotPlacementScores.post("eastus", {
    availabilityZones: true,
    desiredCount: 1,
    desiredLocations: ["eastus", "eastus2"],
    desiredSizes: [{ sku: "Standard_D2_v2" }],
    priority: "SpotPlus",
  });
  console.log(result);
}
