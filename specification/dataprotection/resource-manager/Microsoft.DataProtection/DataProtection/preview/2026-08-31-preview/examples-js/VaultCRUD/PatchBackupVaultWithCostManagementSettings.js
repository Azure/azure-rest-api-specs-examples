const { DataProtectionClient } = require("@azure/arm-dataprotection");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to updates a BackupVault resource belonging to a resource group. For example, updating tags for a resource.
 *
 * @summary updates a BackupVault resource belonging to a resource group. For example, updating tags for a resource.
 * x-ms-original-file: 2026-08-31-preview/VaultCRUD/PatchBackupVaultWithCostManagementSettings.json
 */
async function patchBackupVaultWithCostManagementSettings() {
  const credential = new DefaultAzureCredential();
  const subscriptionId = "0b352192-dcac-4cc7-992e-a96190ccc68c";
  const client = new DataProtectionClient(credential, subscriptionId);
  const result = await client.backupVaults.update("SampleResourceGroup", "swaggerExample", {
    properties: { costManagementSettings: { granularityLevel: "ProtectedItemLevel" } },
    tags: { newKey: "newVal" },
  });
  console.log(result);
}
