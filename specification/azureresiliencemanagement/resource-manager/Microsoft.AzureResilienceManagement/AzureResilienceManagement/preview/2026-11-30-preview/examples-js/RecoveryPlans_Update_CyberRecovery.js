const { AzureResilienceManagementClient } = require("@azure/arm-resiliencemanagement");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to update a RecoveryPlan
 *
 * @summary update a RecoveryPlan
 * x-ms-original-file: 2026-11-30-preview/RecoveryPlans_Update_CyberRecovery.json
 */
async function recoveryPlansUpdateCyberRecovery() {
  const credential = new DefaultAzureCredential();
  const client = new AzureResilienceManagementClient(credential);
  const result = await client.recoveryPlans.update("contoso-service-group", "cyber-plan", {
    properties: { planDescription: "Updated cyber plan" },
  });
  console.log(result);
}
