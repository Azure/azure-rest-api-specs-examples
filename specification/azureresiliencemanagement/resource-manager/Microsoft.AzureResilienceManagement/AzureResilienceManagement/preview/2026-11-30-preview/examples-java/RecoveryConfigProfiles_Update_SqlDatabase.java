
import com.azure.resourcemanager.resiliencemanagement.fluent.models.RecoveryConfigProfileInner;
import com.azure.resourcemanager.resiliencemanagement.models.BackupType;
import com.azure.resourcemanager.resiliencemanagement.models.RecoveryConfigProfileProperties;
import com.azure.resourcemanager.resiliencemanagement.models.RecoveryPointHealthStatus;
import com.azure.resourcemanager.resiliencemanagement.models.RecoveryPointPolicy;
import com.azure.resourcemanager.resiliencemanagement.models.RecoveryPointPolicyType;
import com.azure.resourcemanager.resiliencemanagement.models.WorkloadConfig;
import java.time.Duration;
import java.util.Arrays;

/**
 * Samples for RecoveryConfigProfiles Update.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-30-preview/RecoveryConfigProfiles_Update_SqlDatabase.json
     */
    /**
     * Sample code: RecoveryConfigProfiles_Update_SqlDatabase.
     * 
     * @param manager Entry point to ResilienceManagementManager.
     */
    public static void recoveryConfigProfilesUpdateSqlDatabase(
        com.azure.resourcemanager.resiliencemanagement.ResilienceManagementManager manager) {
        manager.recoveryConfigProfiles().update("contoso-service-group", "cyber-plan", "sql-database-default",
            new RecoveryConfigProfileInner()
                .withProperties(new RecoveryConfigProfileProperties().withWorkloadConfig(new WorkloadConfig())
                    .withRecoveryPointPolicy(new RecoveryPointPolicy().withType(RecoveryPointPolicyType.RANDOM)
                        .withLookbackDuration(Duration.parse("P10D"))
                        .withBackupType(Arrays.asList(BackupType.STREAMING, BackupType.SNAPSHOT))
                        .withRecoveryPointHealthStatus(RecoveryPointHealthStatus.HEALTHY_ONLY))),
            com.azure.core.util.Context.NONE);
    }
}
