package awsagentregistry


// The skill package descriptor.
//
// It names the source that the registry synchronizes a skill package (a ZIP archive that follows the Agent Skills specification) from. The registry validates the package, stores it, and sets SkillMd Data from the package's SKILL.md.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   agentSkillsPackageDescriptorProperty := &AgentSkillsPackageDescriptorProperty{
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-agentskillspackagedescriptor.html
//
type CfnRegistryRecord_AgentSkillsPackageDescriptorProperty struct {
	// The source that the registry synchronizes agent skills content from: a SKILL.md document in SkillMd.Source, or a skill package in SkillPackage.Source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-agentskillspackagedescriptor.html#cfn-agentregistry-registryrecord-agentskillspackagedescriptor-source
	//
	Source interface{} `field:"optional" json:"source" yaml:"source"`
}

