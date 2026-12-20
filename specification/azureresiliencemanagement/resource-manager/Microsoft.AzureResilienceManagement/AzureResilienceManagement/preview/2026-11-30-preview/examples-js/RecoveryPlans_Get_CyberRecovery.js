const { AzureResilienceManagementClient } = require("@azure/arm-resiliencemanagement");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to get a RecoveryPlan
 *
 * @summary get a RecoveryPlan
 * x-ms-original-file: 2026-11-30-preview/RecoveryPlans_Get_CyberRecovery.json
 */
async function recoveryPlansGetCyberRecovery() {
  const credential = new DefaultAzureCredential();
  const client = new AzureResilienceManagementClient(credential);
  const result = await client.recoveryPlans.get("contoso-service-group", "cyber-plan");
  console.log(result);
}
