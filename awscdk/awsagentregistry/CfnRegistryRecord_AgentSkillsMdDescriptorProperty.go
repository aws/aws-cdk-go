package awsagentregistry


// Markdown-format descriptor containing an agent skills document.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   agentSkillsMdDescriptorProperty := &AgentSkillsMdDescriptorProperty{
//   	Data: jsii.String("data"),
//   	DataSchemaVersion: jsii.String("dataSchemaVersion"),
//   	Source: &SkillMdSourceProperty{
//   		FromUrl: &SkillMdSourceFromUrlProperty{
//   			Url: jsii.String("url"),
//
//   			// the properties below are optional
//   			CredentialProviderConfigurations: &[]interface{}{
//   				&SkillSourceCredentialProviderConfigurationProperty{
//   					CredentialProvider: &SkillSourceCredentialProviderUnionProperty{
//   						IamCredentialProvider: &RegistryRecordIamCredentialProviderProperty{
//   							Region: jsii.String("region"),
//   							RoleArn: jsii.String("roleArn"),
//   							Service: jsii.String("service"),
//   						},
//   					},
//   					CredentialProviderType: jsii.String("credentialProviderType"),
//   				},
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-agentskillsmddescriptor.html
//
type CfnRegistryRecord_AgentSkillsMdDescriptorProperty struct {
	// Descriptor payload data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-agentskillsmddescriptor.html#cfn-agentregistry-registryrecord-agentskillsmddescriptor-data
	//
	Data *string `field:"optional" json:"data" yaml:"data"`
	// Version of the descriptor type schema.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-agentskillsmddescriptor.html#cfn-agentregistry-registryrecord-agentskillsmddescriptor-dataschemaversion
	//
	DataSchemaVersion *string `field:"optional" json:"dataSchemaVersion" yaml:"dataSchemaVersion"`
	// The source that the registry synchronizes agent skills content from: a SKILL.md document in SkillMd.Source, or a skill package in SkillPackage.Source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-agentskillsmddescriptor.html#cfn-agentregistry-registryrecord-agentskillsmddescriptor-source
	//
	Source interface{} `field:"optional" json:"source" yaml:"source"`
}

