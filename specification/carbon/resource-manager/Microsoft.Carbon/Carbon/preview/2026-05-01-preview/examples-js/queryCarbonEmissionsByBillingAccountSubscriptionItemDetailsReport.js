const { CarbonOptimizationManagementClient } = require("@azure/arm-carbonoptimization");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to aPI for Carbon Emissions Reports scoped to a billing account.
 *
 * @summary aPI for Carbon Emissions Reports scoped to a billing account.
 * x-ms-original-file: 2026-05-01-preview/queryCarbonEmissionsByBillingAccountSubscriptionItemDetailsReport.json
 */
async function queryCarbonEmissionByBillingAccountSubscriptionItemDetailsReport() {
  const credential = new DefaultAzureCredential();
  const client = new CarbonOptimizationManagementClient(credential);
  const result = await client.carbonService.queryCarbonEmissionReportsByBillingAccount(
    "providers/Microsoft.Billing/billingAccounts/12345678",
    {
      reportType: "ItemDetailsReport",
      carbonScopeList: ["Scope1", "Scope3"],
      dateRange: { start: new Date("2024-05-01"), end: new Date("2024-05-01") },
      categoryType: "Subscription",
      orderBy: "LatestMonthEmissions",
      sortDirection: "Desc",
      pageSize: 100,
    },
  );
  console.log(result);
}
