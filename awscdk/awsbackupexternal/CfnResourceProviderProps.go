package awsbackupexternal

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnResourceProvider`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnResourceProviderProps := &CfnResourceProviderProps{
//   	ApplianceArn: jsii.String("applianceArn"),
//   	ProviderConfiguration: &ResourceProviderConfigurationProperty{
//   		MssqlServer: &MssqlServerConfigurationProperty{
//   			Endpoint: jsii.String("endpoint"),
//   		},
//   		NasShare: &NasShareConfigurationProperty{
//   			Protocol: jsii.String("protocol"),
//   			SharePath: jsii.String("sharePath"),
//   		},
//   		OracledbCluster: &OracledbClusterConfigurationProperty{
//   			Endpoint: jsii.String("endpoint"),
//
//   			// the properties below are optional
//   			AlternativeEndpoint: jsii.String("alternativeEndpoint"),
//   		},
//   		OracledbServer: &OracledbServerConfigurationProperty{
//   			Endpoint: jsii.String("endpoint"),
//   		},
//   		ServerHost: &ServerHostConfigurationProperty{
//   			Endpoint: jsii.String("endpoint"),
//   		},
//   		VmwareEsxi: &VmwareEsxiConfigurationProperty{
//   			Endpoint: jsii.String("endpoint"),
//
//   			// the properties below are optional
//   			MaxConcurrentStreamsPerDatastore: jsii.Number(123),
//   			MinFreeDatastoreSpaceForBackupGb: jsii.Number(123),
//   			MinFreeDatastoreSpaceForBackupPercentage: jsii.Number(123),
//   		},
//   		VmwareVcenter: &VmwareVcenterConfigurationProperty{
//   			Endpoint: jsii.String("endpoint"),
//
//   			// the properties below are optional
//   			MaxConcurrentStreamsPerDatastore: jsii.Number(123),
//   			MaxConcurrentVmBackups: jsii.Number(123),
//   			MinFreeDatastoreSpaceForBackupGb: jsii.Number(123),
//   			MinFreeDatastoreSpaceForBackupPercentage: jsii.Number(123),
//   		},
//   	},
//   	ProviderType: jsii.String("providerType"),
//   	TargetConfiguration: &ResourceTargetConfigurationsProperty{
//   		MssqlDatabase: &MssqlDatabaseTargetConfigurationProperty{
//   			FullBackupAfterDays: jsii.Number(123),
//   			IsCopyOnlyFull: jsii.Boolean(false),
//
//   			// the properties below are optional
//   			BackupStreamCount: jsii.Number(123),
//   			FullBackupAfterScheduleExpression: jsii.String("fullBackupAfterScheduleExpression"),
//   			LogBackupFrequencyInMinutes: jsii.Number(123),
//   		},
//   		NasFilesystem: &NasFilesystemTargetConfigurationProperty{
//   			AllowUnencryptedDataTransfer: jsii.Boolean(false),
//   		},
//   		OracledbDatabase: &OracledbDatabaseTargetConfigurationProperty{
//   			FullBackupAfterDays: jsii.Number(123),
//
//   			// the properties below are optional
//   			BackupChannelCount: jsii.Number(123),
//   			BackupNodeHostName: jsii.String("backupNodeHostName"),
//   			FullBackupAfterScheduleExpression: jsii.String("fullBackupAfterScheduleExpression"),
//   			LogBackupFrequencyInMinutes: jsii.Number(123),
//   			LogRetentionOnHostInHours: jsii.Number(123),
//   		},
//   		ServerFilesystem: &ServerFilesystemTargetConfigurationProperty{
//   			BackupConsistency: jsii.String("backupConsistency"),
//   			PostBackupScript: &PostBackupScriptProperty{
//   				ScriptPath: jsii.String("scriptPath"),
//
//   				// the properties below are optional
//   				ScriptParams: jsii.String("scriptParams"),
//   				TimeoutInMinutes: jsii.Number(123),
//   			},
//   			PreBackupScript: &PreBackupScriptProperty{
//   				ContinueBackupOnScriptFailure: jsii.Boolean(false),
//   				ScriptPath: jsii.String("scriptPath"),
//
//   				// the properties below are optional
//   				ScriptParams: jsii.String("scriptParams"),
//   				TimeoutInMinutes: jsii.Number(123),
//   			},
//   		},
//   		VmwareVm: &VmwareVmTargetConfigurationProperty{
//   			BackupConsistency: jsii.String("backupConsistency"),
//   		},
//   	},
//
//   	// the properties below are optional
//   	AutoDeleteNotFoundTargetsAfterDays: jsii.Number(123),
//   	Name: jsii.String("name"),
//   	SecretConfigurationArn: jsii.String("secretConfigurationArn"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	TargetTagKeysToSync: &[]*string{
//   		jsii.String("targetTagKeysToSync"),
//   	},
//   	TargetTagsOnCreate: &[]interface{}{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-resourceprovider.html
//
type CfnResourceProviderProps struct {
	// The ARN of the appliance that connects to this resource provider.
	//
	// Changing this migrates the provider to the new appliance.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-resourceprovider.html#cfn-backupexternal-resourceprovider-appliancearn
	//
	ApplianceArn *string `field:"required" json:"applianceArn" yaml:"applianceArn"`
	// The provider configuration.
	//
	// Exactly one member must be set, matching ProviderType.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-resourceprovider.html#cfn-backupexternal-resourceprovider-providerconfiguration
	//
	ProviderConfiguration interface{} `field:"required" json:"providerConfiguration" yaml:"providerConfiguration"`
	// The type of resource this provider represents.
	//
	// Set at create time and immutable.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-resourceprovider.html#cfn-backupexternal-resourceprovider-providertype
	//
	ProviderType *string `field:"required" json:"providerType" yaml:"providerType"`
	// Per-target-type configuration applied to targets this provider discovers.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-resourceprovider.html#cfn-backupexternal-resourceprovider-targetconfiguration
	//
	TargetConfiguration interface{} `field:"required" json:"targetConfiguration" yaml:"targetConfiguration"`
	// Number of days after which a target no longer found at the resource is automatically deleted.
	//
	// -1 disables automatic deletion.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-resourceprovider.html#cfn-backupexternal-resourceprovider-autodeletenotfoundtargetsafterdays
	//
	AutoDeleteNotFoundTargetsAfterDays *float64 `field:"optional" json:"autoDeleteNotFoundTargetsAfterDays" yaml:"autoDeleteNotFoundTargetsAfterDays"`
	// A human-readable name for the resource provider.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-resourceprovider.html#cfn-backupexternal-resourceprovider-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The ARN of the secret holding credentials used to connect to the resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-resourceprovider.html#cfn-backupexternal-resourceprovider-secretconfigurationarn
	//
	SecretConfigurationArn *string `field:"optional" json:"secretConfigurationArn" yaml:"secretConfigurationArn"`
	// The tags to associate with the resource provider.
	//
	// Applied at create time and reconciled on update.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-resourceprovider.html#cfn-backupexternal-resourceprovider-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// Native resource tag keys to sync onto the discovered resource targets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-resourceprovider.html#cfn-backupexternal-resourceprovider-targettagkeystosync
	//
	TargetTagKeysToSync *[]*string `field:"optional" json:"targetTagKeysToSync" yaml:"targetTagKeysToSync"`
	// Tags applied to each resource target at the time the target is created.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-resourceprovider.html#cfn-backupexternal-resourceprovider-targettagsoncreate
	//
	TargetTagsOnCreate interface{} `field:"optional" json:"targetTagsOnCreate" yaml:"targetTagsOnCreate"`
}

