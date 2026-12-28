package awsobservabilityadmin

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnOrganizationCentralizationRule`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnOrganizationCentralizationRuleProps := &CfnOrganizationCentralizationRuleProps{
//   	Rule: &CentralizationRuleProperty{
//   		Destination: &CentralizationRuleDestinationProperty{
//   			Region: jsii.String("region"),
//
//   			// the properties below are optional
//   			Account: jsii.String("account"),
//   			DestinationLogsConfiguration: &DestinationLogsConfigurationProperty{
//   				BackupConfiguration: &LogsBackupConfigurationProperty{
//   					Region: jsii.String("region"),
//
//   					// the properties below are optional
//   					KmsKeyArn: jsii.String("kmsKeyArn"),
//   				},
//   				LogGroupDeletionProtection: jsii.String("logGroupDeletionProtection"),
//   				LogGroupNameConfiguration: &LogGroupNameConfigurationProperty{
//   					LogGroupNamePattern: jsii.String("logGroupNamePattern"),
//   				},
//   				LogsEncryptionConfiguration: &LogsEncryptionConfigurationProperty{
//   					EncryptionStrategy: jsii.String("encryptionStrategy"),
//
//   					// the properties below are optional
//   					EncryptionConflictResolutionStrategy: jsii.String("encryptionConflictResolutionStrategy"),
//   					EncryptionScope: jsii.String("encryptionScope"),
//   					KmsKeyArn: jsii.String("kmsKeyArn"),
//   				},
//   				TagPropagationConfiguration: &TagPropagationConfigurationProperty{
//   					DestinationRoleArn: jsii.String("destinationRoleArn"),
//
//   					// the properties below are optional
//   					TagConflictResolutionStrategy: jsii.String("tagConflictResolutionStrategy"),
//   				},
//   			},
//   			DestinationMetricsConfiguration: &DestinationMetricsConfigurationProperty{
//   				BackupConfiguration: &MetricsBackupConfigurationProperty{
//   					Region: jsii.String("region"),
//   				},
//   			},
//   			DestinationProfilesConfiguration: &DestinationProfilesConfigurationProperty{
//   				BackupConfiguration: &ProfilesBackupConfigurationProperty{
//   					Region: jsii.String("region"),
//   				},
//   			},
//   		},
//   		Source: &CentralizationRuleSourceProperty{
//   			Regions: &[]*string{
//   				jsii.String("regions"),
//   			},
//
//   			// the properties below are optional
//   			Scope: jsii.String("scope"),
//   			SourceLogsConfiguration: &SourceLogsConfigurationProperty{
//   				EncryptedLogGroupStrategy: jsii.String("encryptedLogGroupStrategy"),
//
//   				// the properties below are optional
//   				CentralizeWithDataProtection: jsii.String("centralizeWithDataProtection"),
//   				DataSourceSelectionCriteria: jsii.String("dataSourceSelectionCriteria"),
//   				LogGroupSelectionCriteria: jsii.String("logGroupSelectionCriteria"),
//   			},
//   			SourceMetricsConfiguration: &SourceMetricsConfigurationProperty{
//   				MetricsSelectionCriteria: jsii.String("metricsSelectionCriteria"),
//   			},
//   			SourceProfilesConfiguration: &SourceProfilesConfigurationProperty{
//   				ProfilesSelectionCriteria: jsii.String("profilesSelectionCriteria"),
//   			},
//   		},
//   	},
//   	RuleName: jsii.String("ruleName"),
//
//   	// the properties below are optional
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-observabilityadmin-organizationcentralizationrule.html
//
type CfnOrganizationCentralizationRuleProps struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-observabilityadmin-organizationcentralizationrule.html#cfn-observabilityadmin-organizationcentralizationrule-rule
	//
	Rule interface{} `field:"required" json:"rule" yaml:"rule"`
	// The name of the organization centralization rule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-observabilityadmin-organizationcentralizationrule.html#cfn-observabilityadmin-organizationcentralizationrule-rulename
	//
	RuleName *string `field:"required" json:"ruleName" yaml:"ruleName"`
	// A key-value pair to filter resources based on tags associated with the resource.
	//
	// For more information about tags, see [What are tags?](https://docs.aws.amazon.com/whitepapers/latest/tagging-best-practices/what-are-tags.html)
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-observabilityadmin-organizationcentralizationrule.html#cfn-observabilityadmin-organizationcentralizationrule-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

