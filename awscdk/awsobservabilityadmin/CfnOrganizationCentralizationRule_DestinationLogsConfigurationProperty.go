package awsobservabilityadmin


// Configuration for centralization destination log groups, including encryption and backup settings.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   destinationLogsConfigurationProperty := &DestinationLogsConfigurationProperty{
//   	BackupConfiguration: &LogsBackupConfigurationProperty{
//   		Region: jsii.String("region"),
//
//   		// the properties below are optional
//   		KmsKeyArn: jsii.String("kmsKeyArn"),
//   	},
//   	LogGroupDeletionProtection: jsii.String("logGroupDeletionProtection"),
//   	LogGroupNameConfiguration: &LogGroupNameConfigurationProperty{
//   		LogGroupNamePattern: jsii.String("logGroupNamePattern"),
//   	},
//   	LogsEncryptionConfiguration: &LogsEncryptionConfigurationProperty{
//   		EncryptionStrategy: jsii.String("encryptionStrategy"),
//
//   		// the properties below are optional
//   		EncryptionConflictResolutionStrategy: jsii.String("encryptionConflictResolutionStrategy"),
//   		EncryptionScope: jsii.String("encryptionScope"),
//   		KmsKeyArn: jsii.String("kmsKeyArn"),
//   	},
//   	TagPropagationConfiguration: &TagPropagationConfigurationProperty{
//   		DestinationRoleArn: jsii.String("destinationRoleArn"),
//
//   		// the properties below are optional
//   		TagConflictResolutionStrategy: jsii.String("tagConflictResolutionStrategy"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-organizationcentralizationrule-destinationlogsconfiguration.html
//
type CfnOrganizationCentralizationRule_DestinationLogsConfigurationProperty struct {
	// Configuration defining the backup region and an optional KMS key for the backup destination.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-organizationcentralizationrule-destinationlogsconfiguration.html#cfn-observabilityadmin-organizationcentralizationrule-destinationlogsconfiguration-backupconfiguration
	//
	BackupConfiguration interface{} `field:"optional" json:"backupConfiguration" yaml:"backupConfiguration"`
	// Specifies whether deletion protection is enabled for new destination log groups created by this centralization rule.
	//
	// Existing destination log groups are not modified, and removing this setting does not disable protection on destination log groups previously created with it enabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-organizationcentralizationrule-destinationlogsconfiguration.html#cfn-observabilityadmin-organizationcentralizationrule-destinationlogsconfiguration-loggroupdeletionprotection
	//
	LogGroupDeletionProtection *string `field:"optional" json:"logGroupDeletionProtection" yaml:"logGroupDeletionProtection"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-organizationcentralizationrule-destinationlogsconfiguration.html#cfn-observabilityadmin-organizationcentralizationrule-destinationlogsconfiguration-loggroupnameconfiguration
	//
	LogGroupNameConfiguration interface{} `field:"optional" json:"logGroupNameConfiguration" yaml:"logGroupNameConfiguration"`
	// The encryption configuration for centralization destination log groups.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-organizationcentralizationrule-destinationlogsconfiguration.html#cfn-observabilityadmin-organizationcentralizationrule-destinationlogsconfiguration-logsencryptionconfiguration
	//
	LogsEncryptionConfiguration interface{} `field:"optional" json:"logsEncryptionConfiguration" yaml:"logsEncryptionConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-organizationcentralizationrule-destinationlogsconfiguration.html#cfn-observabilityadmin-organizationcentralizationrule-destinationlogsconfiguration-tagpropagationconfiguration
	//
	TagPropagationConfiguration interface{} `field:"optional" json:"tagPropagationConfiguration" yaml:"tagPropagationConfiguration"`
}

