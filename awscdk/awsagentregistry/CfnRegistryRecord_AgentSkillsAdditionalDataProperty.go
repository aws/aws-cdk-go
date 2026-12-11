package awsagentregistry


// Additional data associated with an agent skills definition descriptor.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   agentSkillsAdditionalDataProperty := &AgentSkillsAdditionalDataProperty{
//   	SkillMd: &AgentSkillsMdDescriptorProperty{
//   		Data: jsii.String("data"),
//   		DataSchemaVersion: jsii.String("dataSchemaVersion"),
//   		Source: &SkillMdSourceProperty{
//   			FromUrl: &SkillMdSourceFromUrlProperty{
//   				Url: jsii.String("url"),
//
//   				// the properties below are optional
//   				CredentialProviderConfigurations: &[]interface{}{
//   					&SkillSourceCredentialProviderConfigurationProperty{
//   						CredentialProvider: &SkillSourceCredentialProviderUnionProperty{
//   							IamCredentialProvider: &RegistryRecordIamCredentialProviderProperty{
//   								Region: jsii.String("region"),
//   								RoleArn: jsii.String("roleArn"),
//   								Service: jsii.String("service"),
//   							},
//   						},
//   						CredentialProviderType: jsii.String("credentialProviderType"),
//   					},
//   				},
//   			},
//   		},
//   	},
//   	SkillPackage: &AgentSkillsPackageDescriptorProperty{
//   		Source: &SkillMdSourceProperty{
//   			FromUrl: &SkillMdSourceFromUrlProperty{
//   				Url: jsii.String("url"),
//
//   				// the properties below are optional
//   				CredentialProviderConfigurations: &[]interface{}{
//   					&SkillSourceCredentialProviderConfigurationProperty{
//   						CredentialProvider: &SkillSourceCredentialProviderUnionProperty{
//   							IamCredentialProvider: &RegistryRecordIamCredentialProviderProperty{
//   								Region: jsii.String("region"),
//   								RoleArn: jsii.String("roleArn"),
//   								Service: jsii.String("service"),
//   							},
//   						},
//   						CredentialProviderType: jsii.String("credentialProviderType"),
//   					},
//   				},
//   			},
//   		},
//   	},
//   	SourceConfiguration: &AgentSkillsSourceConfigurationProperty{
//   		S3: &S3SourceConfigurationProperty{
//   			BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-agentskillsadditionaldata.html
//
type CfnRegistryRecord_AgentSkillsAdditionalDataProperty struct {
	// Markdown-format descriptor containing an agent skills document.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-agentskillsadditionaldata.html#cfn-agentregistry-registryrecord-agentskillsadditionaldata-skillmd
	//
	SkillMd interface{} `field:"optional" json:"skillMd" yaml:"skillMd"`
	// The skill package descriptor.
	//
	// It names the source that the registry synchronizes a skill package (a ZIP archive that follows the Agent Skills specification) from. The registry validates the package, stores it, and sets SkillMd Data from the package's SKILL.md.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-agentskillsadditionaldata.html#cfn-agentregistry-registryrecord-agentskillsadditionaldata-skillpackage
	//
	SkillPackage interface{} `field:"optional" json:"skillPackage" yaml:"skillPackage"`
	// The provider-specific settings of a skill source.
	//
	// Specify the member that matches the source's provider, such as S3 for an Amazon S3 source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-agentskillsadditionaldata.html#cfn-agentregistry-registryrecord-agentskillsadditionaldata-sourceconfiguration
	//
	SourceConfiguration interface{} `field:"optional" json:"sourceConfiguration" yaml:"sourceConfiguration"`
}

